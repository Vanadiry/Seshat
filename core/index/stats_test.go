package index

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/vanadiry/seshat/core/photos"
	"github.com/vanadiry/seshat/core/store"
)

func writeStatsTestData(t *testing.T, dd string) {
	t.Helper()
	put := func(domain string, id int, file, body string) {
		t.Helper()
		if err := store.Put(dd, store.Key(domain, id, file), []byte(body)); err != nil {
			t.Fatal(err)
		}
	}
	put("subjects", 1, "info.json", `{"id":1}`)
	put("subjects", 1, "characters.json", `[{"id":10},{"id":11}]`)
	put("subjects", 1, "persons.json", `[{"id":20}]`)
	put("subjects", 1, "subjects.json", `[{"id":2}]`)
	put("subjects", 1, "episodes.json", `[{"id":1},{"id":2},{"id":3}]`)
	put("subjects", 2, "info.json", `{"id":2}`)

	put("characters", 10, "info.json", `{"id":10}`)
	put("characters", 10, "subjects.json", `[{"id":1},{"id":2}]`)
	put("characters", 10, "persons.json", `[{"id":20}]`)
	put("characters", 10, "photos.json", `{"total":2,"data":[{"id":101},{"id":102}]}`)

	put("persons", 20, "info.json", `{"id":20}`)
	put("persons", 20, "subjects.json", `[{"id":1}]`)
	put("persons", 20, "photos.json", `{"total":1,"data":[{"id":201}]}`)

	writeImage := func(rel string) {
		t.Helper()
		path := filepath.Join(dd, "images", rel)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	writeImage("subjects_large/1/1.jpg")
	writeImage("subjects_grid/1/1.jpg")
	writeImage("subjects_small/1/1.jpg")
	writeImage("subjects_grid/2/2.jpg")
	writeImage("characters_large/0/10.jpg")
	writeImage("persons_grid/0/20.jpg")

	writePhoto := func(kind string, id, photoID int, size string) {
		t.Helper()
		path := photos.ImagePath(dd, kind, id, photoID, size)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	writePhoto(photos.KindCharacter, 10, 101, photos.SizeLarge)
	writePhoto(photos.KindCharacter, 10, 101, photos.SizeGrid)
	writePhoto(photos.KindCharacter, 10, 102, photos.SizeLarge)
	writePhoto(photos.KindPerson, 20, 201, photos.SizeGrid)
}

func TestBuildContentStats(t *testing.T) {
	dd := t.TempDir()
	writeStatsTestData(t, dd)

	c := BuildContentStats(dd)
	if c.Subjects.Count != 2 || c.Subjects.Relations != 7 {
		t.Fatalf("subjects = %+v", c.Subjects)
	}
	if c.Subjects.Images.IDs != 2 || c.Subjects.Images.Files != 4 ||
		c.Subjects.Images.BySize.Large != 1 || c.Subjects.Images.BySize.Grid != 2 || c.Subjects.Images.BySize.Small != 1 {
		t.Fatalf("subject images = %+v", c.Subjects.Images)
	}
	if c.Subjects.Images.BySizeBytes.Large <= 0 || c.Subjects.Images.BySizeBytes.Grid <= 0 || c.Subjects.Images.BySizeBytes.Small <= 0 {
		t.Fatalf("subject image size bytes = %+v", c.Subjects.Images.BySizeBytes)
	}
	if c.Subjects.Albums != nil {
		t.Fatal("subject 不应有相册统计")
	}

	if c.Characters.Count != 1 || c.Characters.Relations != 3 {
		t.Fatalf("characters = %+v", c.Characters)
	}
	if c.Characters.Images.IDs != 1 || c.Characters.Images.Files != 1 || c.Characters.Images.BySize.Large != 1 {
		t.Fatalf("character images = %+v", c.Characters.Images)
	}
	if c.Characters.Albums == nil || c.Characters.Albums.Count != 1 ||
		c.Characters.Albums.Photos.IDs != 2 || c.Characters.Albums.Photos.Files != 3 ||
		c.Characters.Albums.Photos.BySize.Large != 2 || c.Characters.Albums.Photos.BySize.Grid != 1 {
		t.Fatalf("character albums = %+v", c.Characters.Albums)
	}
	if c.Characters.Albums.Photos.BySizeBytes.Large <= 0 || c.Characters.Albums.Photos.BySizeBytes.Grid <= 0 {
		t.Fatalf("character album size bytes = %+v", c.Characters.Albums.Photos.BySizeBytes)
	}

	if c.Persons.Count != 1 || c.Persons.Relations != 1 {
		t.Fatalf("persons = %+v", c.Persons)
	}
	if c.Persons.Images.IDs != 1 || c.Persons.Images.Files != 1 || c.Persons.Images.BySize.Grid != 1 {
		t.Fatalf("person images = %+v", c.Persons.Images)
	}
	if c.Persons.Albums == nil || c.Persons.Albums.Count != 1 ||
		c.Persons.Albums.Photos.IDs != 1 || c.Persons.Albums.Photos.Files != 1 ||
		c.Persons.Albums.Photos.BySize.Grid != 1 {
		t.Fatalf("person albums = %+v", c.Persons.Albums)
	}
	if c.Version != StatsVersion || c.GeneratedAt == "" {
		t.Fatalf("version/time 不对: %+v", c)
	}
	for name, d := range map[string]StatsDomain{
		"subjects": c.Subjects, "characters": c.Characters, "persons": c.Persons,
	} {
		if d.StorageBytes <= 0 || !strings.HasSuffix(d.Storage, " MB") {
			t.Fatalf("%s 空间统计不对: bytes=%d storage=%q", name, d.StorageBytes, d.Storage)
		}
	}

	raw, err := json.Marshal(c)
	if err != nil || len(raw) == 0 {
		t.Fatal(err)
	}
}

func TestBuildContentStatsEmpty(t *testing.T) {
	c := BuildContentStats(t.TempDir())
	if c.Subjects.Count != 0 || c.Characters.Count != 0 || c.Persons.Count != 0 {
		t.Fatalf("空目录统计应为 0: %+v", c)
	}
	if c.Characters.Albums == nil || c.Characters.Albums.Count != 0 {
		t.Fatalf("空角色相册统计不对: %+v", c.Characters.Albums)
	}
}

func TestFormatStorageSize(t *testing.T) {
	cases := []struct {
		bytes int64
		want  string
	}{
		{0, "0 MB"},
		{1_500_000, "1.50 MB"},
		{123_456_789, "123.46 MB"},
		{1_000_000_000, "1.00 GB"},
		{2_340_000_000, "2.34 GB"},
	}
	for _, c := range cases {
		if got := formatStorageSize(c.bytes); got != c.want {
			t.Errorf("formatStorageSize(%d) = %q, want %q", c.bytes, got, c.want)
		}
	}
}
