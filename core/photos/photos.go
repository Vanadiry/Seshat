// Package photos 管理角色/人物相册图片的目录路径、扫描和元数据解析
package photos

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

const (
	KindCharacter = "character"
	KindPerson    = "person"

	SizeLarge = "large"
	SizeGrid  = "grid"
)

var Sizes = []string{SizeLarge, SizeGrid}

// ImageSizes 表示一张相册图片在本地存在的尺寸
type ImageSizes struct {
	Large bool `json:"large"`
	Grid  bool `json:"grid"`
}

func (s ImageSizes) Any() bool { return s.Large || s.Grid }

// Meta 是从相册 JSON 中提取的展示元数据
type Meta struct {
	ID      int    `json:"id"`
	Title   string `json:"title"`
	Comment string `json:"comment"`
	Spoiler bool   `json:"spoiler"`
}

// Domain 返回 p1 路径和 API 目录使用的复数名称
func Domain(kind string) string {
	switch kind {
	case KindCharacter:
		return "characters"
	case KindPerson:
		return "persons"
	default:
		return ""
	}
}

// KindDir 返回某类相册图片根目录，例如 data/photos/character
func KindDir(dataDir, kind string) string {
	return filepath.Join(dataDir, "photos", kind)
}

// EntityDir 返回某个角色/人物相册图片目录
func EntityDir(dataDir, kind string, id int) string {
	return filepath.Join(dataDir, "photos", kind, strconv.Itoa(id%10), strconv.Itoa(id))
}

// FileName 返回相册图片文件名
func FileName(photoID int, size string) string {
	return fmt.Sprintf("%d_%s.jpg", photoID, size)
}

// ImagePath 返回相册图片绝对路径
func ImagePath(dataDir, kind string, id, photoID int, size string) string {
	return filepath.Join(EntityDir(dataDir, kind, id), FileName(photoID, size))
}

// RelPath 返回相册图片相对 data 目录的斜杠路径
func RelPath(kind string, id, photoID int, size string) string {
	return filepath.ToSlash(filepath.Join(
		"photos",
		kind,
		strconv.Itoa(id%10),
		strconv.Itoa(id),
		FileName(photoID, size),
	))
}

// ParseFileName 解析 {photoID}_{large|grid}.jpg，不合法文件名返回 false
func ParseFileName(name string) (int, string, bool) {
	if !strings.HasSuffix(name, ".jpg") {
		return 0, "", false
	}
	base := strings.TrimSuffix(name, ".jpg")
	idx := strings.LastIndexByte(base, '_')
	if idx <= 0 {
		return 0, "", false
	}
	size := base[idx+1:]
	if size != SizeLarge && size != SizeGrid {
		return 0, "", false
	}
	idText := base[:idx]
	for _, c := range idText {
		if c < '0' || c > '9' {
			return 0, "", false
		}
	}
	id, err := strconv.Atoi(idText)
	if err != nil || id <= 0 {
		return 0, "", false
	}
	return id, size, true
}

// ParseEntityDir 校验分桶目录名和实体 ID 一致
func ParseEntityDir(bucket, idText string) (int, bool) {
	b, err := strconv.Atoi(bucket)
	if err != nil || b < 0 || b > 9 {
		return 0, false
	}
	id, err := strconv.Atoi(idText)
	if err != nil || id <= 0 || id%10 != b {
		return 0, false
	}
	return id, true
}

func scanDir(dir string) map[int]ImageSizes {
	out := map[int]ImageSizes{}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return out
	}
	for _, entry := range entries {
		if !entry.Type().IsRegular() {
			continue
		}
		photoID, size, ok := ParseFileName(entry.Name())
		if !ok {
			continue
		}
		sizes := out[photoID]
		switch size {
		case SizeLarge:
			sizes.Large = true
		case SizeGrid:
			sizes.Grid = true
		}
		out[photoID] = sizes
	}
	return out
}

// ScanEntity 扫描某个角色/人物目录下存在的相册图片
func ScanEntity(dataDir, kind string, id int) map[int]ImageSizes {
	if id <= 0 || Domain(kind) == "" {
		return map[int]ImageSizes{}
	}
	return scanDir(EntityDir(dataDir, kind, id))
}

// SortedIDs 返回升序排列的 photoID
func SortedIDs(images map[int]ImageSizes) []int {
	ids := make([]int, 0, len(images))
	for id := range images {
		ids = append(ids, id)
	}
	sort.Ints(ids)
	return ids
}

// RebuildPresenceIndex 扫描图片目录生成「是否有相册图片」的布尔索引
func RebuildPresenceIndex(dataDir, kind string) map[int]bool {
	out := map[int]bool{}
	root := KindDir(dataDir, kind)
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
			id, ok := ParseEntityDir(bucket.Name(), entity.Name())
			if !ok {
				continue
			}
			if len(scanDir(filepath.Join(root, bucket.Name(), entity.Name()))) > 0 {
				out[id] = true
			}
		}
	}
	return out
}

// PruneEntity 删除目录中不在 keep 集合内的相册图片文件
func PruneEntity(dataDir, kind string, id int, keep map[int]bool) error {
	dir := EntityDir(dataDir, kind, id)
	entries, err := os.ReadDir(dir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	for _, entry := range entries {
		if !entry.Type().IsRegular() {
			continue
		}
		photoID, _, ok := ParseFileName(entry.Name())
		if !ok || keep[photoID] {
			continue
		}
		if err := os.Remove(filepath.Join(dir, entry.Name())); err != nil && !os.IsNotExist(err) {
			return err
		}
	}
	remaining, err := os.ReadDir(dir)
	if err == nil && len(remaining) == 0 {
		_ = os.Remove(dir)
	}
	return nil
}

// ParseMetadata 解析已保存的原始相册 JSON，缺失或损坏返回 ok=false
func ParseMetadata(data []byte) ([]Meta, bool) {
	var raw struct {
		Data []struct {
			ID      int    `json:"id"`
			Title   string `json:"title"`
			Comment string `json:"comment"`
			Spoiler bool   `json:"spoiler"`
		} `json:"data"`
	}
	if err := json.Unmarshal(data, &raw); err != nil {
		return nil, false
	}
	if raw.Data == nil {
		return nil, false
	}
	out := make([]Meta, 0, len(raw.Data))
	for _, p := range raw.Data {
		if p.ID <= 0 {
			continue
		}
		out = append(out, Meta{
			ID:      p.ID,
			Title:   p.Title,
			Comment: p.Comment,
			Spoiler: p.Spoiler,
		})
	}
	return out, true
}
