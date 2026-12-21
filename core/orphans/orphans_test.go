package orphans

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/vanadiry/seshat/core/photos"
	"github.com/vanadiry/seshat/core/store"
)

func writeFile(t *testing.T, path, body string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

func writeJSON(t *testing.T, dataDir, key, body string) {
	t.Helper()
	if err := store.Put(dataDir, key, []byte(body)); err != nil {
		t.Fatal(err)
	}
}

func TestBuildPlanTrackerErrors(t *testing.T) {
	dataDir := t.TempDir()

	trackerDir := t.TempDir()
	if _, err := BuildPlan(trackerDir, dataDir); err == nil {
		t.Fatal("空 Tracker 目录应报错")
	}

	trackerDir = t.TempDir()
	writeFile(t, filepath.Join(trackerDir, "bad.json"), `{"subjects":[1]}`)
	writeFile(t, filepath.Join(trackerDir, "bad2.json"), `{bad`)
	if _, err := BuildPlan(trackerDir, dataDir); err == nil {
		t.Fatal("损坏 Tracker JSON 应报错")
	}

	trackerDir = t.TempDir()
	writeFile(t, filepath.Join(trackerDir, "bad.toml"), `ids = [1`)
	if _, err := BuildPlan(trackerDir, dataDir); err == nil {
		t.Fatal("损坏 Tracker TOML 应报错")
	}
}

func TestBuildPlanCorruptDataJSONAndMissingRefs(t *testing.T) {
	trackerDir := t.TempDir()
	writeFile(t, filepath.Join(trackerDir, "_seshat.json"), `{"name":"seshat","subjects":[1]}`)

	dataDir := t.TempDir()
	writeJSON(t, dataDir, store.Key("subjects", 1, "info.json"), `{"id":1}`)
	writeJSON(t, dataDir, store.Key("subjects", 1, "characters.json"), `[]`)
	writeJSON(t, dataDir, store.Key("subjects", 1, "persons.json"), `[]`)
	writeJSON(t, dataDir, store.Key("characters", 5, "info.json"), `{bad`)
	if _, err := BuildPlan(trackerDir, dataDir); err == nil {
		t.Fatal("损坏的数据 JSON 应报错")
	}

	// 修复 JSON，但删除保留 subject 的关系文件
	writeJSON(t, dataDir, store.Key("characters", 5, "info.json"), `{"id":5}`)
	if err := os.Remove(filepath.Join(store.Dir(dataDir), store.Key("subjects", 1, "characters.json"))); err != nil {
		t.Fatal(err)
	}
	if _, err := BuildPlan(trackerDir, dataDir); err == nil {
		t.Fatal("保留 subject 缺少关系文件应报错")
	}
}

func TestBuildPlanAndExecute(t *testing.T) {
	trackerDir := t.TempDir()
	writeFile(t, filepath.Join(trackerDir, "_seshat.json"), `{"name":"seshat","subjects":[1]}`)
	dataDir := t.TempDir()

	// 保留 subject 1，孤立 subject 2
	writeJSON(t, dataDir, store.Key("subjects", 1, "info.json"), `{"id":1}`)
	writeJSON(t, dataDir, store.Key("subjects", 1, "characters.json"), `[{"id":10,"actors":[{"id":20}]},{"id":11,"actors":[]}]`)
	writeJSON(t, dataDir, store.Key("subjects", 1, "persons.json"), `[{"id":21}]`)
	writeJSON(t, dataDir, store.Key("subjects", 2, "info.json"), `{"id":2}`)
	writeJSON(t, dataDir, store.Key("subjects", 2, "characters.json"), `[{"id":30,"actors":[{"id":31}]}]`)
	writeJSON(t, dataDir, store.Key("subjects", 2, "persons.json"), `[]`)

	// 角色/人物 API
	writeJSON(t, dataDir, store.Key("characters", 10, "info.json"), `{"id":10}`)
	writeJSON(t, dataDir, store.Key("characters", 10, "photos.json"), `{"total":1,"data":[{"id":1}]}`)
	writeJSON(t, dataDir, store.Key("characters", 11, "info.json"), `{"id":11}`)
	writeJSON(t, dataDir, store.Key("characters", 11, "photos.json"), `{"total":1,"data":[{"id":2}]}`)
	writeJSON(t, dataDir, store.Key("characters", 30, "info.json"), `{"id":30}`)
	writeJSON(t, dataDir, store.Key("persons", 20, "info.json"), `{"id":20}`)
	writeJSON(t, dataDir, store.Key("persons", 20, "photos.json"), `{"total":1,"data":[{"id":3}]}`)
	writeJSON(t, dataDir, store.Key("persons", 21, "info.json"), `{"id":21}`)
	writeJSON(t, dataDir, store.Key("persons", 31, "info.json"), `{"id":31}`)

	// 相册图片
	for _, size := range photos.Sizes {
		writeFile(t, photos.ImagePath(dataDir, photos.KindCharacter, 10, 1, size), "jpg")
		writeFile(t, photos.ImagePath(dataDir, photos.KindCharacter, 30, 2, size), "jpg")
		writeFile(t, photos.ImagePath(dataDir, photos.KindPerson, 20, 3, size), "jpg")
		writeFile(t, photos.ImagePath(dataDir, photos.KindPerson, 21, 4, size), "jpg")
		writeFile(t, photos.ImagePath(dataDir, photos.KindPerson, 31, 5, size), "jpg")
	}

	// 肖像图片
	writeFile(t, filepath.Join(dataDir, "images", "subjects_large", "1", "1.jpg"), "x")
	writeFile(t, filepath.Join(dataDir, "images", "subjects_large", "1", "2.jpg"), "x")
	writeFile(t, filepath.Join(dataDir, "images", "characters_grid", "0", "10.jpg"), "x")
	writeFile(t, filepath.Join(dataDir, "images", "characters_grid", "1", "11.jpg"), "x")
	writeFile(t, filepath.Join(dataDir, "images", "characters_grid", "0", "30.jpg"), "x")
	writeFile(t, filepath.Join(dataDir, "images", "persons_large", "0", "20.jpg"), "x")
	writeFile(t, filepath.Join(dataDir, "images", "persons_large", "1", "21.jpg"), "x")
	writeFile(t, filepath.Join(dataDir, "images", "persons_large", "1", "31.jpg"), "x")

	// 空目录与临时文件
	emptyDir := filepath.Join(dataDir, "images", "persons_small", "9")
	if err := os.MkdirAll(emptyDir, 0o755); err != nil {
		t.Fatal(err)
	}
	tmpPath := filepath.Join(store.Dir(dataDir), store.Key("subjects", 1, ".tmp-leftover"))
	writeFile(t, tmpPath, "tmp")

	plan, err := BuildPlan(trackerDir, dataDir)
	if err != nil {
		t.Fatal(err)
	}
	if plan.Stats.Subjects != 1 || plan.Stats.SubjectImages != 1 {
		t.Fatalf("subject stats = %+v", plan.Stats)
	}
	if plan.Stats.Characters != 1 || plan.Stats.CharacterImages != 1 || plan.Stats.CharacterPhotos != 2 {
		t.Fatalf("character stats = %+v", plan.Stats)
	}
	if plan.Stats.Persons != 1 || plan.Stats.PersonImages != 1 || plan.Stats.PersonPhotos != 2 {
		t.Fatalf("person stats = %+v", plan.Stats)
	}
	if plan.Stats.AlbumJSON != 1 || plan.Stats.EmptyDirs == 0 || plan.Stats.TempFiles != 1 {
		t.Fatalf("其他 stats = %+v", plan.Stats)
	}
	// preview 不应修改文件
	if _, err := os.Stat(filepath.Join(dataDir, "api", "subjects", "2", "2")); err != nil {
		t.Fatalf("preview 不应删除文件: %v", err)
	}

	progress := 0
	stats, err := plan.Execute(nil, func(done, total int) {
		if total > 0 && done == total {
			progress = done
		}
	})
	if err != nil {
		t.Fatal(err)
	}
	if stats != plan.Stats || progress != plan.TotalOps() {
		t.Fatalf("执行结果异常 stats=%+v planned=%+v progress=%d total=%d", stats, plan.Stats, progress, plan.TotalOps())
	}

	// 断言删除
	removed := []string{
		filepath.Join(store.Dir(dataDir), store.Key("subjects", 2, "info.json")),
		filepath.Join(dataDir, "images", "subjects_large", "1", "2.jpg"),
		filepath.Join(store.Dir(dataDir), store.Key("characters", 30, "info.json")),
		filepath.Join(dataDir, "images", "characters_grid", "0", "30.jpg"),
		filepath.Join(dataDir, "photos", "character", "0", "30"),
		filepath.Join(store.Dir(dataDir), store.Key("characters", 11, "photos.json")),
		filepath.Join(store.Dir(dataDir), store.Key("persons", 31, "info.json")),
		filepath.Join(dataDir, "images", "persons_large", "1", "31.jpg"),
		filepath.Join(dataDir, "photos", "person", "1", "31"),
		emptyDir,
		tmpPath,
	}
	for _, p := range removed {
		if _, err := os.Stat(p); !os.IsNotExist(err) {
			t.Errorf("应已删除 %s: %v", p, err)
		}
	}
	// 断言保留
	kept := []string{
		filepath.Join(store.Dir(dataDir), store.Key("subjects", 1, "info.json")),
		filepath.Join(dataDir, "images", "subjects_large", "1", "1.jpg"),
		filepath.Join(store.Dir(dataDir), store.Key("characters", 10, "photos.json")),
		filepath.Join(dataDir, "photos", "character", "0", "10", "1_large.jpg"),
		filepath.Join(store.Dir(dataDir), store.Key("characters", 11, "info.json")),
		filepath.Join(store.Dir(dataDir), store.Key("persons", 20, "photos.json")),
		photos.ImagePath(dataDir, photos.KindPerson, 20, 3, photos.SizeGrid),
		photos.ImagePath(dataDir, photos.KindPerson, 21, 4, photos.SizeLarge),
	}
	for _, p := range kept {
		if _, err := os.Stat(p); err != nil {
			t.Errorf("应保留 %s: %v", p, err)
		}
	}
}
