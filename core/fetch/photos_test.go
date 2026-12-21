package fetch

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/vanadiry/seshat/core/bangumi"
	"github.com/vanadiry/seshat/core/photos"
	"github.com/vanadiry/seshat/core/store"
)

type albumServer struct {
	srv        *httptest.Server
	albumCalls int32
	photos     []map[string]any
}

func newAlbumServer(t *testing.T) *albumServer {
	t.Helper()
	a := &albumServer{}
	a.srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/img/one.jpg" || r.URL.Path == "/img/two.jpg" || r.URL.Path == "/img/three.jpg" {
			w.Write([]byte("IMG:" + r.URL.Path))
			return
		}
		if strings.HasPrefix(r.URL.Path, "/p1/characters/183280/photos") {
			atomic.AddInt32(&a.albumCalls, 1)
			// 按 offset 模拟分页，每页只返回 1 条
			offset := 0
			fmt.Sscanf(r.URL.Query().Get("offset"), "%d", &offset)
			var data []map[string]any
			if offset < len(a.photos) {
				data = a.photos[offset : offset+1]
			}
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(map[string]any{"data": data, "total": len(a.photos)})
			return
		}
		http.NotFound(w, r)
	}))
	t.Cleanup(a.srv.Close)
	return a
}

func (a *albumServer) client() *bangumi.Client {
	return bangumi.NewClient("test", a.srv.URL, nil, nil)
}

func TestSyncAlbumsFillAndPagination(t *testing.T) {
	srv := newAlbumServer(t)
	srv.photos = []map[string]any{
		{"id": 1, "title": "一", "comment": "https://src/1", "spoiler": false, "user": map[string]any{"id": 9}, "images": map[string]string{"large": srv.srv.URL + "/img/one.jpg", "grid": srv.srv.URL + "/img/one.jpg"}},
		{"id": 2, "title": "二", "comment": "", "spoiler": true, "images": map[string]string{"large": srv.srv.URL + "/img/two.jpg", "grid": srv.srv.URL + "/img/two.jpg"}},
	}
	dd := t.TempDir()
	SyncAlbums([]int{183280}, photos.KindCharacter, srv.client(), dd, nil, AlbumFill, 1, 2, 2)

	raw, err := store.Get(dd, store.Key("characters", 183280, "photos.json"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(raw), `"user"`) || !strings.Contains(string(raw), "https://src/1") {
		t.Fatalf("应保存原始 JSON: %s", raw)
	}
	if atomic.LoadInt32(&srv.albumCalls) != 2 {
		t.Fatalf("应分页请求 2 次，实际 %d", srv.albumCalls)
	}
	for _, id := range []int{1, 2} {
		for _, size := range photos.Sizes {
			path := photos.ImagePath(dd, photos.KindCharacter, 183280, id, size)
			if _, err := os.Stat(path); err != nil {
				t.Fatalf("缺少图片 %d_%s: %v", id, size, err)
			}
		}
	}
}

func TestSyncAlbumsFillRepairAndSkipComplete(t *testing.T) {
	srv := newAlbumServer(t)
	srv.photos = []map[string]any{
		{"id": 1, "title": "一", "comment": "src", "images": map[string]string{"large": srv.srv.URL + "/img/one.jpg", "grid": srv.srv.URL + "/img/one.jpg"}},
	}
	dd := t.TempDir()
	SyncAlbums([]int{183280}, photos.KindCharacter, srv.client(), dd, nil, AlbumFill, 1, 1, 1)
	metaPath := store.Key("characters", 183280, "photos.json")
	before, _ := store.Get(dd, metaPath)
	largePath := photos.ImagePath(dd, photos.KindCharacter, 183280, 1, photos.SizeLarge)
	gridPath := photos.ImagePath(dd, photos.KindCharacter, 183280, 1, photos.SizeGrid)
	if err := os.WriteFile(largePath, []byte("MARK"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(gridPath); err != nil {
		t.Fatal(err)
	}

	SyncAlbums([]int{183280}, photos.KindCharacter, srv.client(), dd, nil, AlbumFill, 1, 1, 1)
	if atomic.LoadInt32(&srv.albumCalls) != 2 {
		t.Fatalf("缺图补缺应重新请求 p1，实际请求 %d 次", srv.albumCalls)
	}
	if b, _ := os.ReadFile(largePath); string(b) != "MARK" {
		t.Fatalf("已有图片不应重下: %q", b)
	}
	if b, _ := os.ReadFile(gridPath); !strings.Contains(string(b), "IMG") && len(b) == 0 {
		t.Fatalf("缺失图片应下载")
	}
	after, _ := store.Get(dd, metaPath)
	if string(before) != string(after) {
		t.Fatal("fill 不应覆盖已有 JSON")
	}

	calls := atomic.LoadInt32(&srv.albumCalls)
	SyncAlbums([]int{183280}, photos.KindCharacter, srv.client(), dd, nil, AlbumFill, 1, 1, 1)
	if atomic.LoadInt32(&srv.albumCalls) != calls {
		t.Fatal("本地完整时 fill 不应请求 p1")
	}
}

func TestSyncAlbumsOverwriteAndCleanup(t *testing.T) {
	srv := newAlbumServer(t)
	srv.photos = []map[string]any{
		{"id": 1, "title": "旧", "images": map[string]string{"large": srv.srv.URL + "/img/one.jpg", "grid": srv.srv.URL + "/img/one.jpg"}},
		{"id": 2, "title": "旧2", "images": map[string]string{"large": srv.srv.URL + "/img/two.jpg", "grid": srv.srv.URL + "/img/two.jpg"}},
	}
	dd := t.TempDir()
	SyncAlbums([]int{183280}, photos.KindCharacter, srv.client(), dd, nil, AlbumOverwrite, 1, 4, 4)

	// 修改本地已有文件，随后上游变为只有 3
	oldOne := photos.ImagePath(dd, photos.KindCharacter, 183280, 1, photos.SizeLarge)
	if err := os.WriteFile(oldOne, []byte("OLD"), 0o644); err != nil {
		t.Fatal(err)
	}
	srv.photos = []map[string]any{
		{"id": 3, "title": "新", "images": map[string]string{"large": srv.srv.URL + "/img/three.jpg", "grid": srv.srv.URL + "/img/three.jpg"}},
	}
	SyncAlbums([]int{183280}, photos.KindCharacter, srv.client(), dd, nil, AlbumOverwrite, 1, 4, 4)
	if _, err := os.Stat(photos.ImagePath(dd, photos.KindCharacter, 183280, 1, photos.SizeLarge)); !os.IsNotExist(err) {
		t.Fatal("旧图片应被清理")
	}
	if _, err := os.Stat(photos.ImagePath(dd, photos.KindCharacter, 183280, 2, photos.SizeGrid)); !os.IsNotExist(err) {
		t.Fatal("旧图片 2 应被清理")
	}
	newPath := photos.ImagePath(dd, photos.KindCharacter, 183280, 3, photos.SizeGrid)
	if b, err := os.ReadFile(newPath); err != nil || !strings.Contains(string(b), "IMG") {
		t.Fatalf("新图片未下载: %v %q", err, b)
	}
	if raw, _ := store.Get(dd, store.Key("characters", 183280, "photos.json")); !strings.Contains(string(raw), `"新"`) {
		t.Fatalf("JSON 未覆盖: %s", raw)
	}

	// 空相册覆盖：删除 JSON 和图片
	srv.photos = nil
	SyncAlbums([]int{183280}, photos.KindCharacter, srv.client(), dd, nil, AlbumOverwrite, 1, 4, 4)
	if _, err := store.Get(dd, store.Key("characters", 183280, "photos.json")); err == nil {
		t.Fatal("空相册覆盖后 JSON 应被删除")
	}
	if _, err := os.Stat(photos.EntityDir(dd, photos.KindCharacter, 183280)); !os.IsNotExist(err) {
		t.Fatal("空相册覆盖后图片目录应被删除")
	}
}

func TestCollectCharacterIDs(t *testing.T) {
	dd := t.TempDir()
	put := func(sid int, body string) {
		if err := store.Put(dd, store.Key("subjects", sid, "characters.json"), []byte(body)); err != nil {
			t.Fatal(err)
		}
	}
	put(1, `[{"id":5},{"id":3}]`)
	put(2, `[{"id":3},{"id":8}]`)
	got := CollectCharacterIDs(dd, []int{1, 2, 99})
	if len(got) != 3 || got[0] != 5 || got[1] != 3 || got[2] != 8 {
		t.Fatalf("ids = %v", got)
	}
}

func TestCollectPersonIDs(t *testing.T) {
	dd := t.TempDir()
	put := func(sid int, name, body string) {
		if err := store.Put(dd, store.Key("subjects", sid, name), []byte(body)); err != nil {
			t.Fatal(err)
		}
	}
	put(1, "persons.json", `[{"id":100}]`)
	put(1, "characters.json", `[{"id":5,"actors":[{"id":101},{"id":100}]}]`)
	put(2, "persons.json", `[{"id":100},{"id":102}]`)
	got := CollectPersonIDs(dd, []int{1, 2, 99})
	if len(got) != 3 || got[0] != 100 || got[1] != 101 || got[2] != 102 {
		t.Fatalf("ids = %v", got)
	}
}
