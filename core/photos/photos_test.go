package photos

import (
	"os"
	"path/filepath"
	"testing"
)

func writePhoto(t *testing.T, dataDir, kind string, id, photoID int, size string) {
	t.Helper()
	path := ImagePath(dataDir, kind, id, photoID, size)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestParseFileName(t *testing.T) {
	cases := []struct {
		name string
		id   int
		size string
		ok   bool
	}{
		{"26552_large.jpg", 26552, SizeLarge, true},
		{"26552_grid.jpg", 26552, SizeGrid, true},
		{"0_large.jpg", 0, "", false},
		{"abc_large.jpg", 0, "", false},
		{"26552_small.jpg", 0, "", false},
		{"26552_large.png", 0, "", false},
	}
	for _, c := range cases {
		id, size, ok := ParseFileName(c.name)
		if id != c.id || size != c.size || ok != c.ok {
			t.Errorf("ParseFileName(%q) = (%d,%q,%v)，期望 (%d,%q,%v)", c.name, id, size, ok, c.id, c.size, c.ok)
		}
	}
}

func TestScanAndPresenceIndex(t *testing.T) {
	dd := t.TempDir()
	writePhoto(t, dd, KindCharacter, 183280, 26552, SizeLarge)
	writePhoto(t, dd, KindCharacter, 183280, 26552, SizeGrid)
	writePhoto(t, dd, KindCharacter, 183280, 26358, SizeGrid)
	writePhoto(t, dd, KindCharacter, 319, 8762, SizeLarge)
	writePhoto(t, dd, KindPerson, 22, 33, SizeLarge)

	// 不合法文件应被忽略
	bad := filepath.Join(EntityDir(dd, KindCharacter, 183280), "bad.txt")
	if err := os.WriteFile(bad, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}

	images := ScanEntity(dd, KindCharacter, 183280)
	if len(images) != 2 || !images[26552].Large || !images[26552].Grid || images[26358].Large || !images[26358].Grid {
		t.Fatalf("images = %+v", images)
	}

	idx := RebuildPresenceIndex(dd, KindCharacter)
	if !idx[183280] || !idx[319] || idx[22] || len(idx) != 2 {
		t.Fatalf("character presence = %+v", idx)
	}
	pidx := RebuildPresenceIndex(dd, KindPerson)
	if !pidx[22] || len(pidx) != 1 {
		t.Fatalf("person presence = %+v", pidx)
	}
}

func TestPruneEntity(t *testing.T) {
	dd := t.TempDir()
	writePhoto(t, dd, KindCharacter, 183280, 1, SizeLarge)
	writePhoto(t, dd, KindCharacter, 183280, 2, SizeGrid)

	if err := PruneEntity(dd, KindCharacter, 183280, map[int]bool{1: true}); err != nil {
		t.Fatal(err)
	}
	images := ScanEntity(dd, KindCharacter, 183280)
	if len(images) != 1 || !images[1].Large {
		t.Fatalf("清理后 images = %+v", images)
	}
	if err := PruneEntity(dd, KindCharacter, 183280, map[int]bool{}); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(EntityDir(dd, KindCharacter, 183280)); !os.IsNotExist(err) {
		t.Fatalf("空目录应被移除: %v", err)
	}
}

func TestParseMetadata(t *testing.T) {
	metas, ok := ParseMetadata([]byte(`{"total":1,"data":[{"id":26552,"title":"标题","comment":"https://example.com","spoiler":true,"user":{"id":1}}]}`))
	if !ok || len(metas) != 1 || metas[0].ID != 26552 || metas[0].Title != "标题" || metas[0].Comment != "https://example.com" || !metas[0].Spoiler {
		t.Fatalf("metas=%+v ok=%v", metas, ok)
	}
	if _, ok := ParseMetadata([]byte(`not json`)); ok {
		t.Fatal("损坏 JSON 应返回 false")
	}
	if _, ok := ParseMetadata([]byte(`{}`)); ok {
		t.Fatal("缺少 data 应返回 false")
	}
}
