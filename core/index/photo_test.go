package index

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/vanadiry/seshat/core/photos"
)

func TestRebuildPhotoIndex(t *testing.T) {
	dd := t.TempDir()
	write := func(kind string, id, pid int, size string) {
		path := photos.ImagePath(dd, kind, id, pid, size)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write(photos.KindCharacter, 183280, 26552, photos.SizeLarge)
	write(photos.KindCharacter, 319, 8762, photos.SizeGrid)
	write(photos.KindPerson, 22, 33, photos.SizeLarge)

	RebuildPhotoIndex(dd)
	chars := LoadAlbumIndex(dd, photos.KindCharacter)
	if !chars[183280] || !chars[319] || len(chars) != 2 {
		t.Fatalf("character albums = %+v", chars)
	}
	persons := LoadAlbumIndex(dd, photos.KindPerson)
	if !persons[22] || len(persons) != 1 {
		t.Fatalf("person albums = %+v", persons)
	}
	if got := readTestIndex[map[int]bool](t, dd, "character_albums.json"); !got[183280] {
		t.Fatalf("索引文件内容 = %+v", got)
	}
}

func TestBuildRebuildsPhotoIndex(t *testing.T) {
	dd := t.TempDir()
	path := photos.ImagePath(dd, photos.KindCharacter, 183280, 26552, photos.SizeLarge)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	Build(dd, nil, nil)
	if !LoadAlbumIndex(dd, photos.KindCharacter)[183280] {
		t.Fatal("Build 应重建相册布尔索引")
	}
}
