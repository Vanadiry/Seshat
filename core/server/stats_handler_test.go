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

func writeStatsTestFile(t *testing.T, path, body string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestStatsReportBuildAndPatch(t *testing.T) {
	home := t.TempDir()
	t.Setenv("SESHAT_HOME", home)
	cfg := &config.Config{}
	dd := cfg.DataDir()

	writeTrackerTestFile(t, cfg.TrackerDir(), "user.toml", "name = \"user\"\nids = [1, 2, 3]\n")
	writeStatsTestFile(t, store.Dir(dd)+"/"+store.Key("subjects", 51, "info.json"), `{"id":51}`)
	writeStatsTestFile(t, store.Dir(dd)+"/"+store.Key("subjects", 51, "characters.json"), `[{"id":4}]`)
	writeStatsTestFile(t, store.Dir(dd)+"/"+store.Key("characters", 4, "info.json"), `{"id":4}`)
	writeStatsTestFile(t, store.Dir(dd)+"/"+store.Key("characters", 4, "photos.json"), `{"total":1,"data":[{"id":9}]}`)
	writeStatsTestFile(t, filepath.Join(dd, "images", "subjects_large", "1", "51.jpg"), "x")
	writeStatsTestFile(t, filepath.Join(dd, "images", "subjects_grid", "1", "51.jpg"), "x")
	writeStatsTestFile(t, photos.ImagePath(dd, photos.KindCharacter, 4, 9, photos.SizeLarge), "x")

	eloDir := filepath.Join(config.Dir(), "user", "elo")
	writeStatsTestFile(t, filepath.Join(eloDir, "elo_data.json"), `{"n":2,"s":{"1":{"r":1500,"c":1,"t":0},"2":{"r":1500,"c":1,"t":0}}}`)
	writeStatsTestFile(t, filepath.Join(eloDir, "history.json"), `[{"winner":1,"loser":2,"time":"t1"},{"winner":1,"loser":2,"time":"t2"}]`)

	buildStatsReport(dd)
	raw, err := os.ReadFile(statsReportPath(dd))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(raw), `"collections"`) {
		t.Fatalf("统计报告不应包含 collections: %s", raw)
	}
	var report statsReport
	if err := json.Unmarshal(raw, &report); err != nil {
		t.Fatal(err)
	}
	if report.Version != 1 || report.GeneratedAt == "" {
		t.Fatalf("版本/时间不对: %+v", report)
	}
	if report.Subjects.Count != 1 || report.Subjects.Relations != 1 || report.Subjects.Images.Files != 2 {
		t.Fatalf("subjects 统计不对: %+v", report.Subjects)
	}
	if report.Characters.Albums == nil || report.Characters.Albums.Count != 1 || report.Characters.Albums.Photos.IDs != 1 {
		t.Fatalf("characters 相册统计不对: %+v", report.Characters.Albums)
	}
	if len(report.Trackers) != 1 || report.Trackers[0].Name != "user" || report.Trackers[0].Count != 3 || report.TrackerTotal != 3 {
		t.Fatalf("Tracker 统计不对: %+v %d", report.Trackers, report.TrackerTotal)
	}
	if report.EloScores != 2 || report.EloComparisons != 2 {
		t.Fatalf("ELO 统计不对: %d %d", report.EloScores, report.EloComparisons)
	}
	if report.Images.Total != 2 || report.Images.UniqueSubj != 1 || report.Images.Subjects != 2 ||
		report.DataEntries.Subjects != 1 || report.DataEntries.Characters != 1 {
		t.Fatalf("兼容字段不对: images=%+v entries=%+v", report.Images, report.DataEntries)
	}

	h := handleStats(dd)
	w := httptest.NewRecorder()
	h(w, httptest.NewRequest(http.MethodGet, "/api/v0/stats", nil))
	if w.Code != http.StatusOK {
		t.Fatalf("stats 状态码 = %d", w.Code)
	}
	var got statsReport
	if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if got.TrackerTotal != 3 || got.Subjects.Count != 1 {
		t.Fatalf("stats 返回不对: %+v", got)
	}

	writeTrackerTestFile(t, cfg.TrackerDir(), "other.toml", "name = \"other\"\nids = [4]\n")
	updateStatsTrackers(dd)
	raw, _ = os.ReadFile(statsReportPath(dd))
	if err := json.Unmarshal(raw, &report); err != nil {
		t.Fatal(err)
	}
	if len(report.Trackers) != 2 || report.TrackerTotal != 4 {
		t.Fatalf("Tracker 更新后不对: %+v %d", report.Trackers, report.TrackerTotal)
	}

	writeStatsTestFile(t, filepath.Join(eloDir, "elo_data.json"), `{"n":1,"s":{"1":{"r":1500,"c":1,"t":0}}}`)
	writeStatsTestFile(t, filepath.Join(eloDir, "history.json"), `[{"winner":1,"loser":2,"time":"t1"}]`)
	updateStatsELO(dd)
	raw, _ = os.ReadFile(statsReportPath(dd))
	if err := json.Unmarshal(raw, &report); err != nil {
		t.Fatal(err)
	}
	if report.EloScores != 1 || report.EloComparisons != 1 {
		t.Fatalf("ELO 更新后不对: %d %d", report.EloScores, report.EloComparisons)
	}
}

func TestStatsHandlerBuildsMissingReport(t *testing.T) {
	home := t.TempDir()
	t.Setenv("SESHAT_HOME", home)
	dd := t.TempDir()
	writeStatsTestFile(t, store.Dir(dd)+"/"+store.Key("subjects", 1, "info.json"), `{"id":1}`)
	w := httptest.NewRecorder()
	handleStats(dd)(w, httptest.NewRequest(http.MethodGet, "/api/v0/stats", nil))
	if w.Code != http.StatusOK || !strings.Contains(w.Body.String(), `"subjects"`) {
		t.Fatalf("缺失报告时应自动构建: %d %s", w.Code, w.Body.String())
	}
	if _, err := os.Stat(statsReportPath(dd)); err != nil {
		t.Fatalf("应写回 stats.json: %v", err)
	}
}

func TestBuildIndexesGeneratesStatsReport(t *testing.T) {
	home := t.TempDir()
	t.Setenv("SESHAT_HOME", home)
	dd := t.TempDir()
	writeStatsTestFile(t, store.Dir(dd)+"/"+store.Key("subjects", 2, "info.json"), `{"id":2}`)
	writeStatsTestFile(t, filepath.Join(dd, "images", "subjects_large", "2", "2.jpg"), "x")

	buildIndexes(dd, nil)
	raw, err := os.ReadFile(statsReportPath(dd))
	if err != nil {
		t.Fatalf("重建索引应生成 stats.json: %v", err)
	}
	var report statsReport
	if err := json.Unmarshal(raw, &report); err != nil {
		t.Fatal(err)
	}
	if report.Subjects.Count != 1 || report.Images.Total != 1 || report.DataEntries.Subjects != 1 {
		t.Fatalf("重建索引后统计不对: %+v", report)
	}
}
