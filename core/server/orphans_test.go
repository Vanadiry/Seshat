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
	"github.com/vanadiry/seshat/core/photos"
	"github.com/vanadiry/seshat/core/store"
)

func TestOrphansPreviewAndClean(t *testing.T) {
	home := t.TempDir()
	t.Setenv("SESHAT_HOME", home)
	cfg := &config.Config{}
	dd := cfg.DataDir()
	if err := os.MkdirAll(cfg.TrackerDir(), 0o755); err != nil {
		t.Fatal(err)
	}
	writeBundleFile(t, filepath.Join(cfg.TrackerDir(), "_seshat.json"), `{"name":"seshat","subjects":[1]}`)

	// subject 1 保留并引用角色 10、人物 20；角色 30 孤立
	putData := func() {
		for key, body := range map[string]string{
			store.Key("subjects", 1, "info.json"):       `{"id":1}`,
			store.Key("subjects", 1, "characters.json"): `[{"id":10,"actors":[{"id":20}]}]`,
			store.Key("subjects", 1, "persons.json"):    `[]`,
			store.Key("characters", 10, "info.json"):    `{"id":10}`,
			store.Key("characters", 30, "info.json"):    `{"id":30}`,
			store.Key("characters", 30, "photos.json"):  `{"total":1,"data":[{"id":1}]}`,
			store.Key("persons", 20, "info.json"):       `{"id":20}`,
		} {
			if err := store.Put(dd, key, []byte(body)); err != nil {
				t.Fatal(err)
			}
		}
		writePhotoFile(t, dd, photos.KindCharacter, 30, 1, photos.SizeLarge, "x")
		writeBundleFile(t, filepath.Join(dd, "images", "characters_grid", "0", "30.jpg"), "x")
	}
	putData()

	preview := httptest.NewRecorder()
	handleOrphansPreview(cfg)(preview, httptest.NewRequest(http.MethodPost, "/api/v0/orphans/preview", strings.NewReader(`{}`)))
	if preview.Code != http.StatusOK {
		t.Fatalf("preview 状态码 = %d body=%s", preview.Code, preview.Body.String())
	}
	var stats struct {
		Characters int `json:"characters"`
		AlbumJSON  int `json:"album_json"`
	}
	if err := json.Unmarshal(preview.Body.Bytes(), &stats); err != nil {
		t.Fatal(err)
	}
	if stats.Characters != 1 || stats.AlbumJSON != 0 {
		t.Fatalf("preview stats = %+v", stats)
	}
	if !store.Has(dd, store.Key("characters", 30, "info.json")) {
		t.Fatal("preview 不应删除数据")
	}

	clean := httptest.NewRecorder()
	handleOrphansClean(cfg)(clean, httptest.NewRequest(http.MethodPost, "/api/v0/orphans/clean", strings.NewReader(`{}`)))
	if clean.Code != http.StatusOK {
		t.Fatalf("clean 状态码 = %d body=%s", clean.Code, clean.Body.String())
	}
	var resp struct {
		TaskID string `json:"task_id"`
	}
	if err := json.Unmarshal(clean.Body.Bytes(), &resp); err != nil {
		t.Fatal(err)
	}
	if resp.TaskID == "" {
		t.Fatalf("clean 响应缺少 task_id: %s", clean.Body.String())
	}
	waitBundleTask(t, resp.TaskID)

	if store.Has(dd, store.Key("characters", 30, "info.json")) {
		t.Fatal("孤立角色应被删除")
	}
	if _, err := os.Stat(filepath.Join(dd, "images", "characters_grid", "0", "30.jpg")); !os.IsNotExist(err) {
		t.Fatal("孤立角色图片应被删除")
	}
	if _, err := os.Stat(photos.EntityDir(dd, photos.KindCharacter, 30)); !os.IsNotExist(err) {
		t.Fatal("孤立角色相册应被删除")
	}
	if !store.Has(dd, store.Key("subjects", 1, "info.json")) || !store.Has(dd, store.Key("characters", 10, "info.json")) || !store.Has(dd, store.Key("persons", 20, "info.json")) {
		t.Fatal("被引用的数据不应删除")
	}
	if _, err := os.Stat(store.IndexFile(dd, "characters.json")); err != nil {
		t.Fatalf("清理后应重建索引: %v", err)
	}
}

func TestOrphansRejectsEmptyTracker(t *testing.T) {
	home := t.TempDir()
	t.Setenv("SESHAT_HOME", home)
	cfg := &config.Config{}
	if err := os.MkdirAll(cfg.TrackerDir(), 0o755); err != nil {
		t.Fatal(err)
	}
	w := httptest.NewRecorder()
	handleOrphansPreview(cfg)(w, httptest.NewRequest(http.MethodPost, "/api/v0/orphans/preview", strings.NewReader(`{}`)))
	if w.Code != http.StatusBadRequest {
		t.Fatalf("空 tracker 应返回 400，实际 %d body=%s", w.Code, w.Body.String())
	}
}
