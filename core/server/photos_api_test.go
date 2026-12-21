package server

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/vanadiry/seshat/core/index"
	"github.com/vanadiry/seshat/core/photos"
	"github.com/vanadiry/seshat/core/store"
)

func writePhotoFile(t *testing.T, dd, kind string, id, photoID int, size, body string) {
	t.Helper()
	path := photos.ImagePath(dd, kind, id, photoID, size)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

func servePhoto(t *testing.T, dd, kind, path string) *httptest.ResponseRecorder {
	t.Helper()
	mux := http.NewServeMux()
	prefix := "/api/p1/" + photos.Domain(kind) + "/{id}/photos"
	mux.HandleFunc("GET "+prefix, handlePhotoAlbum(dd, kind))
	mux.HandleFunc("GET "+prefix+"/{photoID}", handlePhotoDetail(dd, kind))
	mux.HandleFunc("GET "+prefix+"/{photoID}/image", handlePhotoImage(dd, kind))
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, path, nil)
	req.Host = "example.com"
	mux.ServeHTTP(w, req)
	return w
}

func TestPhotoAlbumMerge(t *testing.T) {
	dd := t.TempDir()
	writePhotoFile(t, dd, photos.KindCharacter, 183280, 1, photos.SizeLarge, "large-1")
	writePhotoFile(t, dd, photos.KindCharacter, 183280, 1, photos.SizeGrid, "grid-1")
	writePhotoFile(t, dd, photos.KindCharacter, 183280, 2, photos.SizeGrid, "grid-2")
	writePhotoFile(t, dd, photos.KindCharacter, 183280, 4, photos.SizeLarge, "large-4")
	putJSON(t, dd, store.Key("characters", 183280, "photos.json"), map[string]any{
		"total": 3,
		"data": []map[string]any{
			{"id": 2, "mainID": 183280, "title": "第二张", "comment": "https://src/2", "spoiler": true, "images": map[string]string{"large": "https://upstream/large"}, "user": map[string]any{"id": 1}},
			{"id": 3, "mainID": 183280, "title": "没有图片", "comment": "x"},
			{"id": 1, "mainID": 183280, "title": "第一张", "comment": "", "spoiler": false},
		},
	})
	index.RebuildPhotoIndex(dd)

	w := servePhoto(t, dd, photos.KindCharacter, "/api/p1/characters/183280/photos")
	if w.Code != http.StatusOK {
		t.Fatalf("状态码 = %d body=%s", w.Code, w.Body.String())
	}
	var album localPhotoAlbum
	if err := json.Unmarshal(w.Body.Bytes(), &album); err != nil {
		t.Fatal(err)
	}
	if album.Total != 3 || len(album.Data) != 3 {
		t.Fatalf("相册 = %+v", album)
	}
	if album.Data[0].ID != 2 || album.Data[1].ID != 1 || album.Data[2].ID != 4 {
		t.Fatalf("顺序不对: %+v", album.Data)
	}
	if album.Data[0].Title != "第二张" || album.Data[0].Comment != "https://src/2" || !album.Data[0].Spoiler {
		t.Fatalf("第一项元数据 = %+v", album.Data[0])
	}
	if album.Data[1].Title != "第一张" || album.Data[1].MainID != 183280 {
		t.Fatalf("第二项 = %+v", album.Data[1])
	}
	placeholder := album.Data[2]
	if placeholder.ID != 4 || placeholder.MainID != 183280 || placeholder.Title != "" || placeholder.Comment != "" || placeholder.Spoiler {
		t.Fatalf("占位项 = %+v", placeholder)
	}
	base := "http://example.com/api/p1/characters/183280/photos/"
	if placeholder.Images["large"] != base+"4/image?type=large" || placeholder.Images["grid"] != base+"4/image?type=grid" {
		t.Fatalf("images = %+v", placeholder.Images)
	}
	if strings.Contains(w.Body.String(), `"user"`) || strings.Contains(w.Body.String(), "upstream") {
		t.Fatalf("不应透传上游字段: %s", w.Body.String())
	}
	for _, key := range []string{"large", "common", "medium", "small", "grid"} {
		if _, ok := placeholder.Images[key]; !ok {
			t.Fatalf("images 缺少 %s: %+v", key, placeholder.Images)
		}
	}
}

func TestPhotoAlbumMissingAndCorruptJSON(t *testing.T) {
	dd := t.TempDir()
	writePhotoFile(t, dd, photos.KindCharacter, 183280, 2, photos.SizeLarge, "x")
	writePhotoFile(t, dd, photos.KindCharacter, 183280, 1, photos.SizeGrid, "y")
	index.RebuildPhotoIndex(dd)

	for _, name := range []string{"missing", "corrupt"} {
		if name == "corrupt" {
			if err := store.Put(dd, store.Key("characters", 183280, "photos.json"), []byte("{bad")); err != nil {
				t.Fatal(err)
			}
		}
		w := servePhoto(t, dd, photos.KindCharacter, "/api/p1/characters/183280/photos")
		if w.Code != http.StatusOK {
			t.Fatalf("%s 状态码 = %d body=%s", name, w.Code, w.Body.String())
		}
		var album localPhotoAlbum
		if err := json.Unmarshal(w.Body.Bytes(), &album); err != nil {
			t.Fatal(err)
		}
		if album.Total != 2 || album.Data[0].ID != 1 || album.Data[1].ID != 2 {
			t.Fatalf("%s 相册 = %+v", name, album)
		}
		if album.Data[0].Title != "" || album.Data[0].Comment != "" || album.Data[0].MainID != 183280 {
			t.Fatalf("%s 占位项 = %+v", name, album.Data[0])
		}
	}
}

func TestPhotoAlbumExistenceRules(t *testing.T) {
	dd := t.TempDir()
	putJSON(t, dd, store.Key("characters", 183280, "photos.json"), map[string]any{
		"total": 1,
		"data":  []map[string]any{{"id": 1, "title": "x"}},
	})
	// 索引 false：即使 JSON 存在也 404
	if w := servePhoto(t, dd, photos.KindCharacter, "/api/p1/characters/183280/photos"); w.Code != http.StatusNotFound {
		t.Fatalf("无图片应有 404，实际 %d", w.Code)
	}

	writePhotoFile(t, dd, photos.KindCharacter, 183280, 1, photos.SizeLarge, "x")
	index.RebuildPhotoIndex(dd)
	if w := servePhoto(t, dd, photos.KindCharacter, "/api/p1/characters/183280/photos"); w.Code != http.StatusOK {
		t.Fatalf("有图片应可返回，实际 %d", w.Code)
	}
	// 索引 true 但图片被移除，仍应 404
	if err := os.Remove(photos.ImagePath(dd, photos.KindCharacter, 183280, 1, photos.SizeLarge)); err != nil {
		t.Fatal(err)
	}
	if w := servePhoto(t, dd, photos.KindCharacter, "/api/p1/characters/183280/photos"); w.Code != http.StatusNotFound {
		t.Fatalf("图片已移除应 404，实际 %d", w.Code)
	}
}

func TestPhotoDetailAndImage(t *testing.T) {
	dd := t.TempDir()
	writePhotoFile(t, dd, photos.KindCharacter, 183280, 26552, photos.SizeLarge, "large-body")
	writePhotoFile(t, dd, photos.KindCharacter, 183280, 26358, photos.SizeGrid, "grid-body")
	putJSON(t, dd, store.Key("characters", 183280, "photos.json"), map[string]any{
		"total": 2,
		"data":  []map[string]any{{"id": 26552, "title": "标题"}},
	})
	index.RebuildPhotoIndex(dd)

	w := servePhoto(t, dd, photos.KindCharacter, "/api/p1/characters/183280/photos/26552")
	if w.Code != http.StatusOK || !strings.Contains(w.Body.String(), `"title":"标题"`) {
		t.Fatalf("详情 = %d %s", w.Code, w.Body.String())
	}
	if w := servePhoto(t, dd, photos.KindCharacter, "/api/p1/characters/183280/photos/999"); w.Code != http.StatusNotFound {
		t.Fatalf("不存在 photo 应 404，实际 %d", w.Code)
	}

	// grid 请求在只有 large 时回退到 large
	w = servePhoto(t, dd, photos.KindCharacter, "/api/p1/characters/183280/photos/26552/image?type=grid")
	if w.Code != http.StatusOK || w.Body.String() != "large-body" {
		t.Fatalf("grid 回退 = %d %q", w.Code, w.Body.String())
	}
	// large 请求在只有 grid 时回退到 grid
	w = servePhoto(t, dd, photos.KindCharacter, "/api/p1/characters/183280/photos/26358/image?type=large")
	if w.Code != http.StatusOK || w.Body.String() != "grid-body" {
		t.Fatalf("large 回退 = %d %q", w.Code, w.Body.String())
	}
	// 官方尺寸不存在时按现有回退顺序路由到本地已有尺寸
	for _, c := range []struct {
		photoID int
		size    string
		want    string
	}{
		{26552, "small", "large-body"},
		{26552, "medium", "large-body"},
		{26552, "common", "large-body"},
		{26358, "small", "grid-body"},
	} {
		path := "/api/p1/characters/183280/photos/" + strconv.Itoa(c.photoID) + "/image?type=" + c.size
		w := servePhoto(t, dd, photos.KindCharacter, path)
		if w.Code != http.StatusOK || w.Body.String() != c.want {
			t.Fatalf("%s 回退 = %d %q", path, w.Code, w.Body.String())
		}
	}
	if w := servePhoto(t, dd, photos.KindCharacter, "/api/p1/characters/183280/photos/999/image?type=large"); w.Code != http.StatusNotFound {
		t.Fatalf("不存在图片应 404，实际 %d", w.Code)
	}
}
