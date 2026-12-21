package server

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/vanadiry/seshat/core/config"
	"github.com/vanadiry/seshat/core/index"
	"github.com/vanadiry/seshat/core/photos"
	"github.com/vanadiry/seshat/core/store"
)

func TestBundlePhotosRoundTrip(t *testing.T) {
	homeA := t.TempDir()
	t.Setenv("SESHAT_HOME", homeA)
	cfgA := &config.Config{}
	ddA := cfgA.DataDir()
	if err := store.Put(ddA, store.Key("subjects", 51, "info.json"), []byte(`{"id":51}`)); err != nil {
		t.Fatal(err)
	}
	if err := store.Put(ddA, store.Key("subjects", 51, "characters.json"), []byte(`[{"id":183280,"actors":[]}]`)); err != nil {
		t.Fatal(err)
	}
	if err := store.Put(ddA, store.Key("subjects", 51, "persons.json"), []byte(`[]`)); err != nil {
		t.Fatal(err)
	}
	if err := store.Put(ddA, store.Key("characters", 183280, "info.json"), []byte(`{"id":183280}`)); err != nil {
		t.Fatal(err)
	}
	if err := store.Put(ddA, store.Key("characters", 183280, "photos.json"), []byte(`{"total":1,"data":[{"id":26552,"title":"标题","comment":"source"}]}`)); err != nil {
		t.Fatal(err)
	}
	for _, size := range photos.Sizes {
		path := photos.ImagePath(ddA, photos.KindCharacter, 183280, 26552, size)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte("photo-"+size), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	w := httptest.NewRecorder()
	handleBundleExport(cfgA)(w, httptest.NewRequest(http.MethodPost, "/api/v0/bundle/export",
		strings.NewReader(`{"source":"ids","ids":[51]}`)))
	if w.Code != http.StatusOK {
		t.Fatalf("导出状态码 = %d, body=%s", w.Code, w.Body.String())
	}
	entries := readBundleTar(t, mustBundlePath(t, w.Body.Bytes()))
	for _, name := range []string{
		"api/characters/0/183280/photos.json",
		"photos/character/0/183280/26552_large.jpg",
		"photos/character/0/183280/26552_grid.jpg",
	} {
		if _, ok := entries[name]; !ok {
			t.Fatalf("tar 缺少 %s", name)
		}
	}

	homeB := t.TempDir()
	t.Setenv("SESHAT_HOME", homeB)
	cfgB := &config.Config{}
	ddB := cfgB.DataDir()
	tarPath := mustBundlePath(t, w.Body.Bytes())
	f, err := os.Open(tarPath)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	stat, err := f.Stat()
	if err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest(http.MethodPost, "/api/v0/bundle/import", f)
	req.ContentLength = stat.Size()
	iw := httptest.NewRecorder()
	handleBundleImport(cfgB)(iw, req)
	if iw.Code != http.StatusOK {
		t.Fatalf("导入状态码 = %d, body=%s", iw.Code, iw.Body.String())
	}
	var resp struct {
		TaskID string `json:"task_id"`
	}
	if err := json.Unmarshal(iw.Body.Bytes(), &resp); err != nil {
		t.Fatal(err)
	}
	waitBundleTask(t, resp.TaskID)

	for _, size := range photos.Sizes {
		path := photos.ImagePath(ddB, photos.KindCharacter, 183280, 26552, size)
		if b, err := os.ReadFile(path); err != nil || string(b) != "photo-"+size {
			t.Fatalf("导入图片 %s 不对: %q %v", size, b, err)
		}
	}
	if !index.LoadAlbumIndex(ddB, photos.KindCharacter)[183280] {
		t.Fatal("导入后应重建相册布尔索引")
	}
	aw := servePhoto(t, ddB, photos.KindCharacter, "/api/p1/characters/183280/photos")
	if aw.Code != http.StatusOK || !strings.Contains(aw.Body.String(), `"title":"标题"`) {
		t.Fatalf("导入后相册 API = %d %s", aw.Code, aw.Body.String())
	}
}
