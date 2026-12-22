package index

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/vanadiry/seshat/core/photos"
	"github.com/vanadiry/seshat/core/store"
)

const StatsVersion = 1

type StatsBySize struct {
	Large int `json:"large"`
	Grid  int `json:"grid"`
	Small int `json:"small"`
}

type StatsImages struct {
	IDs    int         `json:"ids"`
	Files  int         `json:"files"`
	BySize StatsBySize `json:"by_size"`
}

type StatsAlbums struct {
	Count  int         `json:"count"`
	Photos StatsImages `json:"photos"`
}

type StatsDomain struct {
	Count     int          `json:"count"`
	Relations int          `json:"relations"`
	Images    StatsImages  `json:"images"`
	Albums    *StatsAlbums `json:"albums,omitempty"`
}

type ContentStats struct {
	Version     int         `json:"version"`
	GeneratedAt string      `json:"generated_at"`
	Subjects    StatsDomain `json:"subjects"`
	Characters  StatsDomain `json:"characters"`
	Persons     StatsDomain `json:"persons"`
}

// BuildContentStats 扫描 data/api、data/images、data/photos 生成本地内容统计
func BuildContentStats(dd string) ContentStats {
	subjCount, subjRel := scanDomainStats(dd, "subjects")
	charCount, charRel := scanDomainStats(dd, "characters")
	persCount, persRel := scanDomainStats(dd, "persons")

	charAlbums := scanAlbumStats(dd, photos.KindCharacter)
	persAlbums := scanAlbumStats(dd, photos.KindPerson)

	return ContentStats{
		Version:     StatsVersion,
		GeneratedAt: time.Now().Format(time.RFC3339),
		Subjects: StatsDomain{
			Count:     subjCount,
			Relations: subjRel,
			Images:    scanImageStats(dd, "subject"),
		},
		Characters: StatsDomain{
			Count:     charCount,
			Relations: charRel,
			Images:    scanImageStats(dd, "character"),
			Albums:    &charAlbums,
		},
		Persons: StatsDomain{
			Count:     persCount,
			Relations: persRel,
			Images:    scanImageStats(dd, "person"),
			Albums:    &persAlbums,
		},
	}
}

func scanDomainStats(dd, domain string) (count, relations int) {
	base := filepath.Join(store.Dir(dd), domain)
	buckets, err := os.ReadDir(base)
	if err != nil {
		return 0, 0
	}
	for _, bucket := range buckets {
		if !bucket.IsDir() {
			continue
		}
		ids, err := os.ReadDir(filepath.Join(base, bucket.Name()))
		if err != nil {
			continue
		}
		for _, idEntry := range ids {
			if !idEntry.IsDir() {
				continue
			}
			if _, ok := photos.ParseEntityDir(bucket.Name(), idEntry.Name()); !ok {
				continue
			}
			dir := filepath.Join(base, bucket.Name(), idEntry.Name())
			files, err := os.ReadDir(dir)
			if err != nil {
				continue
			}
			hasInfo := false
			for _, f := range files {
				if f.IsDir() || filepath.Ext(f.Name()) != ".json" {
					continue
				}
				path := filepath.Join(dir, f.Name())
				if f.Name() == "info.json" {
					if data, err := os.ReadFile(path); err == nil {
						var info struct {
							ID int `json:"id"`
						}
						if json.Unmarshal(data, &info) == nil && info.ID > 0 {
							hasInfo = true
						}
					}
					continue
				}
				if domain != "subjects" && f.Name() == "photos.json" {
					continue
				}
				relations += countJSONRecords(path)
			}
			if hasInfo {
				count++
			}
		}
	}
	return count, relations
}

func countJSONRecords(path string) int {
	data, err := os.ReadFile(path)
	if err != nil {
		return 0
	}
	var arr []json.RawMessage
	if json.Unmarshal(data, &arr) == nil {
		return len(arr)
	}
	var v any
	if json.Unmarshal(data, &v) != nil || v == nil {
		return 0
	}
	return 1
}

func scanImageStats(dd, kind string) StatsImages {
	type sizes struct {
		large, grid, small bool
	}
	seen := map[int]*sizes{}
	for _, size := range []string{"large", "grid", "small"} {
		dir := filepath.Join(dd, "images", kind+"s_"+size)
		buckets, err := os.ReadDir(dir)
		if err != nil {
			continue
		}
		for _, bucket := range buckets {
			if !bucket.IsDir() {
				continue
			}
			files, err := os.ReadDir(filepath.Join(dir, bucket.Name()))
			if err != nil {
				continue
			}
			for _, f := range files {
				if !f.Type().IsRegular() || filepath.Ext(f.Name()) != ".jpg" {
					continue
				}
				id, err := strconv.Atoi(strings.TrimSuffix(f.Name(), ".jpg"))
				if err != nil || id <= 0 {
					continue
				}
				flags := seen[id]
				if flags == nil {
					flags = &sizes{}
					seen[id] = flags
				}
				switch size {
				case "large":
					flags.large = true
				case "grid":
					flags.grid = true
				case "small":
					flags.small = true
				}
			}
		}
	}
	var out StatsImages
	for _, flags := range seen {
		if !flags.large && !flags.grid && !flags.small {
			continue
		}
		out.IDs++
		if flags.large {
			out.BySize.Large++
			out.Files++
		}
		if flags.grid {
			out.BySize.Grid++
			out.Files++
		}
		if flags.small {
			out.BySize.Small++
			out.Files++
		}
	}
	return out
}

func scanAlbumStats(dd, kind string) StatsAlbums {
	var out StatsAlbums
	root := photos.KindDir(dd, kind)
	buckets, err := os.ReadDir(root)
	if err != nil {
		return out
	}
	for _, bucket := range buckets {
		if !bucket.IsDir() {
			continue
		}
		entities, err := os.ReadDir(filepath.Join(root, bucket.Name()))
		if err != nil {
			continue
		}
		for _, entity := range entities {
			if !entity.IsDir() {
				continue
			}
			if _, ok := photos.ParseEntityDir(bucket.Name(), entity.Name()); !ok {
				continue
			}
			dir := filepath.Join(root, bucket.Name(), entity.Name())
			files, err := os.ReadDir(dir)
			if err != nil {
				continue
			}
			photoIDs := map[int]bool{}
			for _, f := range files {
				if !f.Type().IsRegular() {
					continue
				}
				photoID, size, ok := photos.ParseFileName(f.Name())
				if !ok {
					continue
				}
				photoIDs[photoID] = true
				out.Photos.Files++
				switch size {
				case photos.SizeLarge:
					out.Photos.BySize.Large++
				case photos.SizeGrid:
					out.Photos.BySize.Grid++
				}
			}
			if len(photoIDs) > 0 {
				out.Count++
				out.Photos.IDs += len(photoIDs)
			}
		}
	}
	return out
}
