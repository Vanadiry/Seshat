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
	if atomic.LoadInt32(&srv.albumCalls) != calls+1 {
		t.Fatal("fill 每次都应请求 p1 以发现上游新增")
	}
	if b, _ := os.ReadFile(largePath); string(b) != "MARK" {
		t.Fatalf("已有图片不应被 fill 覆盖: %q", b)
	}
}

func TestSyncAlbumsOverwriteKeepsLocalAndAppendsRemote(t *testing.T) {
	srv := newAlbumServer(t)
	srv.photos = []map[string]any{
		{"id": 1, "title": "旧", "images": map[string]string{"large": srv.srv.URL + "/img/one.jpg", "grid": srv.srv.URL + "/img/one.jpg"}},
		{"id": 2, "title": "旧2", "images": map[string]string{"large": srv.srv.URL + "/img/two.jpg", "grid": srv.srv.URL + "/img/two.jpg"}},
	}
	dd := t.TempDir()
	SyncAlbums([]int{183280}, photos.KindCharacter, srv.client(), dd, nil, AlbumOverwrite, 1, 4, 4)

	oldOne := photos.ImagePath(dd, photos.KindCharacter, 183280, 1, photos.SizeLarge)
	if err := os.WriteFile(oldOne, []byte("OLD"), 0o644); err != nil {
		t.Fatal(err)
	}
	srv.photos = []map[string]any{
		{"id": 3, "title": "新", "images": map[string]string{"large": srv.srv.URL + "/img/three.jpg", "grid": srv.srv.URL + "/img/three.jpg"}},
	}
	SyncAlbums([]int{183280}, photos.KindCharacter, srv.client(), dd, nil, AlbumOverwrite, 1, 4, 4)
	if b, err := os.ReadFile(oldOne); err != nil || string(b) != "OLD" {
		t.Fatalf("本地独有旧图片应保留原文件: %v %q", err, b)
	}
	if _, err := os.Stat(photos.ImagePath(dd, photos.KindCharacter, 183280, 2, photos.SizeGrid)); err != nil {
		t.Fatal("本地独有旧图片 2 应保留")
	}
	newPath := photos.ImagePath(dd, photos.KindCharacter, 183280, 3, photos.SizeGrid)
	if b, err := os.ReadFile(newPath); err != nil || !strings.Contains(string(b), "IMG") {
		t.Fatalf("新图片未下载: %v %q", err, b)
	}
	raw, err := store.Get(dd, store.Key("characters", 183280, "photos.json"))
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{`"旧"`, `"旧2"`, `"新"`, `"total":3`} {
		if !strings.Contains(string(raw), want) {
			t.Fatalf("合并 JSON 缺少 %s: %s", want, raw)
		}
	}

	before := append([]byte(nil), raw...)
	calls := atomic.LoadInt32(&srv.albumCalls)
	srv.photos = nil
	SyncAlbums([]int{183280}, photos.KindCharacter, srv.client(), dd, nil, AlbumOverwrite, 1, 4, 4)
	if atomic.LoadInt32(&srv.albumCalls) != calls+1 {
		t.Fatal("空相册仍应发起一次上游请求")
	}
	after, err := store.Get(dd, store.Key("characters", 183280, "photos.json"))
	if err != nil || string(after) != string(before) {
		t.Fatalf("空相册不应改写本地 JSON: %v %s", err, after)
	}
	if _, err := os.Stat(photos.ImagePath(dd, photos.KindCharacter, 183280, 3, photos.SizeGrid)); err != nil {
		t.Fatal("空相册不应删除本地图片")
	}
}

func TestSyncAlbumsFillFindsNewAndKeepsDeleted(t *testing.T) {
	srv := newAlbumServer(t)
	srv.photos = []map[string]any{
		{"id": 1, "title": "一", "images": map[string]string{"large": srv.srv.URL + "/img/one.jpg", "grid": srv.srv.URL + "/img/one.jpg"}},
	}
	dd := t.TempDir()
	SyncAlbums([]int{183280}, photos.KindCharacter, srv.client(), dd, nil, AlbumFill, 1, 2, 2)
	oneLarge := photos.ImagePath(dd, photos.KindCharacter, 183280, 1, photos.SizeLarge)
	if err := os.WriteFile(oneLarge, []byte("MARK"), 0o644); err != nil {
		t.Fatal(err)
	}

	srv.photos = []map[string]any{
		{"id": 1, "title": "一", "images": map[string]string{"large": srv.srv.URL + "/img/one.jpg", "grid": srv.srv.URL + "/img/one.jpg"}},
		{"id": 2, "title": "二", "images": map[string]string{"large": srv.srv.URL + "/img/two.jpg", "grid": srv.srv.URL + "/img/two.jpg"}},
	}
	SyncAlbums([]int{183280}, photos.KindCharacter, srv.client(), dd, nil, AlbumFill, 1, 2, 2)
	if b, err := os.ReadFile(oneLarge); err != nil || string(b) != "MARK" {
		t.Fatalf("fill 不应覆盖已有图片: %v %q", err, b)
	}
	if _, err := os.Stat(photos.ImagePath(dd, photos.KindCharacter, 183280, 2, photos.SizeLarge)); err != nil {
		t.Fatalf("fill 应下载上游新增图片: %v", err)
	}
	raw, _ := store.Get(dd, store.Key("characters", 183280, "photos.json"))
	if !strings.Contains(string(raw), `"二"`) || !strings.Contains(string(raw), `"total":2`) {
		t.Fatalf("fill 应合并新增条目并重算 total: %s", raw)
	}

	// 上游删除照片 1：本地 JSON 与图片保留，不回删
	srv.photos = []map[string]any{
		{"id": 2, "title": "二", "images": map[string]string{"large": srv.srv.URL + "/img/two.jpg", "grid": srv.srv.URL + "/img/two.jpg"}},
	}
	SyncAlbums([]int{183280}, photos.KindCharacter, srv.client(), dd, nil, AlbumFill, 1, 2, 2)
	raw, _ = store.Get(dd, store.Key("characters", 183280, "photos.json"))
	if !strings.Contains(string(raw), `"一"`) || !strings.Contains(string(raw), `"total":2`) {
		t.Fatalf("上游删除后本地条目应保留: %s", raw)
	}
	if _, err := os.Stat(oneLarge); err != nil {
		t.Fatalf("上游删除后本地图片应保留: %v", err)
	}
	_ = os.Remove(photos.ImagePath(dd, photos.KindCharacter, 183280, 1, photos.SizeGrid))
	SyncAlbums([]int{183280}, photos.KindCharacter, srv.client(), dd, nil, AlbumFill, 1, 2, 2)
	if _, err := os.Stat(photos.ImagePath(dd, photos.KindCharacter, 183280, 1, photos.SizeGrid)); !os.IsNotExist(err) {
		t.Fatal("fill 不应为上游已删除照片补缺失尺寸")
	}
}

func TestMergeAlbumJSON(t *testing.T) {
	local := []byte(`{"total":2,"data":[{"id":1,"title":"本地一","extra":"keep"},{"id":2,"title":"旧二"}]}`)
	remote := []byte(`{"total":2,"data":[{"id":2,"title":"新二"},{"id":3,"title":"新三"}]}`)
	merged, changed, err := mergeAlbumJSON(local, remote)
	if err != nil || !changed {
		t.Fatalf("合并失败: %v changed=%v", err, changed)
	}
	var doc struct {
		Total int               `json:"total"`
		Data  []json.RawMessage `json:"data"`
	}
	if err := json.Unmarshal(merged, &doc); err != nil {
		t.Fatal(err)
	}
	if doc.Total != 3 || len(doc.Data) != 3 {
		t.Fatalf("合并后 total/data 不对: %s", merged)
	}
	if !strings.Contains(string(merged), `"extra":"keep"`) || !strings.Contains(string(merged), `"新二"`) || !strings.Contains(string(merged), `"新三"`) {
		t.Fatalf("合并内容不对: %s", merged)
	}
	if _, changed, err := mergeAlbumJSON(merged, remote); err != nil || changed {
		t.Fatalf("相同数据不应视为变化: %v changed=%v", err, changed)
	}

	for _, bad := range [][]byte{[]byte(`{bad`), []byte(`{"total":0,"data":[]}`), nil} {
		out, changed, err := mergeAlbumJSON(bad, remote)
		if err != nil || !changed || !strings.Contains(string(out), `"新二"`) || strings.Contains(string(out), `"本地一"`) {
			t.Fatalf("无效本地 JSON 应直接用上游: %v %v %s", err, changed, out)
		}
	}

	dup := []byte(`{"total":2,"data":[{"id":5,"title":"先"},{"id":5,"title":"后"}]}`)
	out, _, err := mergeAlbumJSON(nil, dup)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(out), `"先"`) || !strings.Contains(string(out), `"后"`) || !strings.Contains(string(out), `"total":1`) {
		t.Fatalf("重复 ID 应后者覆盖前者: %s", out)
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
