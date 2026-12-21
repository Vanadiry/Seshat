// Package orphans 扫描并清理本地不再被 Tracker / subject 引用的数据
package orphans

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	"github.com/pelletier/go-toml/v2"

	"github.com/vanadiry/seshat/core/photos"
	"github.com/vanadiry/seshat/core/store"
	"github.com/vanadiry/seshat/locales"
)

type Stats struct {
	Subjects        int `json:"subjects"`
	SubjectImages   int `json:"subject_images"`
	Characters      int `json:"characters"`
	CharacterImages int `json:"character_images"`
	CharacterPhotos int `json:"character_photos"`
	Persons         int `json:"persons"`
	PersonImages    int `json:"person_images"`
	PersonPhotos    int `json:"person_photos"`
	AlbumJSON       int `json:"album_json"`
	EmptyDirs       int `json:"empty_dirs"`
	TempFiles       int `json:"temp_files"`
}

type Plan struct {
	trackerDir  string
	dataDir     string
	Stats       Stats
	removeDirs  []string
	removeFiles []string
	tempFiles   []string
	emptyDirs   []string
}

func validTrackerName(name string) bool {
	if name == "" {
		return false
	}
	for _, c := range name {
		if (c < 'a' || c > 'z') && (c < 'A' || c > 'Z') && (c < '0' || c > '9') && c != '-' && c != '_' {
			return false
		}
	}
	return true
}

// BuildPlan 扫描 Tracker 与本地数据，校验所有源 JSON 后返回清理计划
func BuildPlan(trackerDir, dataDir string) (*Plan, error) {
	return BuildPlanContext(context.Background(), trackerDir, dataDir)
}

// BuildPlanContext 与 BuildPlan 相同，但支持通过 context 取消扫描
func BuildPlanContext(ctx context.Context, trackerDir, dataDir string) (*Plan, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	roots, err := loadTrackerRoots(trackerDir)
	if err != nil {
		return nil, err
	}
	if err := validateJSONUnder(ctx, store.Dir(dataDir)); err != nil {
		return nil, err
	}

	plan := &Plan{trackerDir: trackerDir, dataDir: dataDir}
	apiDir := store.Dir(dataDir)

	// subject 目录：不在 tracker 中的整个删除；保留的 subject 提取引用关系
	subjects := scanEntityDirs(filepath.Join(apiDir, "subjects"))
	keepCharacters := map[int]bool{}
	keepPersons := map[int]bool{}
	for _, id := range sortedIDs(subjects) {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		dir := subjects[id]
		if !roots[id] {
			plan.removeDirs = append(plan.removeDirs, dir)
			plan.Stats.Subjects++
			continue
		}
		if err := collectSubjectRefs(dir, id, keepCharacters, keepPersons); err != nil {
			return nil, err
		}
	}

	// 角色/人物 API 目录
	characters := scanEntityDirs(filepath.Join(apiDir, "characters"))
	for _, id := range sortedIDs(characters) {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		if !keepCharacters[id] {
			plan.removeDirs = append(plan.removeDirs, characters[id])
			plan.Stats.Characters++
		}
	}
	persons := scanEntityDirs(filepath.Join(apiDir, "persons"))
	for _, id := range sortedIDs(persons) {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		if !keepPersons[id] {
			plan.removeDirs = append(plan.removeDirs, persons[id])
			plan.Stats.Persons++
		}
	}

	// 肖像图片
	imageKinds := []struct {
		kind  string
		keep  map[int]bool
		count *int
	}{
		{"subjects", roots, &plan.Stats.SubjectImages},
		{"characters", keepCharacters, &plan.Stats.CharacterImages},
		{"persons", keepPersons, &plan.Stats.PersonImages},
	}
	for _, item := range imageKinds {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		for _, dir := range imageDirs(dataDir, item.kind) {
			plan.collectOrphanPortraitImages(dir, item.keep, item.count)
		}
	}

	// 相册图片目录：孤立实体的整个目录删除
	for _, item := range []struct {
		kind  string
		keep  map[int]bool
		count *int
	}{
		{photos.KindCharacter, keepCharacters, &plan.Stats.CharacterPhotos},
		{photos.KindPerson, keepPersons, &plan.Stats.PersonPhotos},
	} {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		root := photos.KindDir(dataDir, item.kind)
		for id, dir := range scanEntityDirs(root) {
			if !item.keep[id] {
				*item.count += countPhotoFiles(dir)
				plan.removeDirs = append(plan.removeDirs, dir)
			}
		}
	}

	// 保留实体：没有图片的 photos.json 删除
	plan.collectEmptyAlbumJSON(dataDir, photos.KindCharacter, characters, keepCharacters)
	plan.collectEmptyAlbumJSON(dataDir, photos.KindPerson, persons, keepPersons)

	// 临时文件
	plan.collectTempFiles(dataDir)

	// 清理后预计为空的目录
	plan.collectEmptyDirs()

	sort.Strings(plan.removeFiles)
	sort.Strings(plan.removeDirs)
	sort.Strings(plan.tempFiles)
	return plan, nil
}

func loadTrackerRoots(trackerDir string) (map[int]bool, error) {
	entries, err := os.ReadDir(trackerDir)
	if err != nil {
		return nil, fmt.Errorf("%s", locales.Get("errors.orphansTrackerReadFailed", map[string]any{"detail": err}))
	}
	var files []string
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		name := entry.Name()
		ext := filepath.Ext(name)
		if ext != ".json" && ext != ".toml" {
			continue
		}
		if !validTrackerName(strings.TrimSuffix(name, ext)) {
			continue
		}
		files = append(files, filepath.Join(trackerDir, name))
	}
	if len(files) == 0 {
		return nil, fmt.Errorf("%s", locales.Get("errors.orphansTrackerEmpty", nil))
	}
	sort.Strings(files)
	roots := map[int]bool{}
	for _, path := range files {
		ids, err := parseTrackerFile(path)
		if err != nil {
			return nil, fmt.Errorf("%s", locales.Get("errors.orphansTrackerParseFailed", map[string]any{
				"name": path, "detail": err,
			}))
		}
		for _, id := range ids {
			if id > 0 {
				roots[id] = true
			}
		}
	}
	return roots, nil
}

func parseTrackerFile(path string) ([]int, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	if strings.HasSuffix(path, ".toml") {
		var raw struct {
			Name string `toml:"name"`
			IDs  []int  `toml:"ids"`
		}
		if err := toml.Unmarshal(store.TrimBOM(data), &raw); err != nil {
			return nil, err
		}
		return raw.IDs, nil
	}
	var raw map[string]json.RawMessage
	if err := json.Unmarshal(data, &raw); err != nil {
		return nil, err
	}
	if raw == nil {
		return nil, fmt.Errorf("invalid tracker object")
	}
	subjects, ok := raw["subjects"]
	if !ok || len(subjects) == 0 || string(subjects) == "null" {
		return nil, nil
	}
	var ints []int
	if json.Unmarshal(subjects, &ints) == nil {
		return ints, nil
	}
	var objs []struct {
		SubjectID int `json:"subject_id"`
		ID        int `json:"id"`
	}
	if json.Unmarshal(subjects, &objs) == nil {
		ids := make([]int, 0, len(objs))
		for _, item := range objs {
			if item.SubjectID > 0 {
				ids = append(ids, item.SubjectID)
			} else if item.ID > 0 {
				ids = append(ids, item.ID)
			}
		}
		return ids, nil
	}
	var m map[string]int
	if json.Unmarshal(subjects, &m) == nil {
		ids := make([]int, 0, len(m))
		for key := range m {
			if id, err := strconv.Atoi(key); err == nil && id > 0 {
				ids = append(ids, id)
			}
		}
		return ids, nil
	}
	return nil, fmt.Errorf("invalid subjects field")
}

func validateJSONUnder(ctx context.Context, root string) error {
	info, err := os.Stat(root)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return fmt.Errorf("%s", locales.Get("errors.orphansTrackerReadFailed", map[string]any{"detail": err}))
	}
	if !info.IsDir() {
		return nil
	}
	return filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if ctxErr := ctx.Err(); ctxErr != nil {
			return ctxErr
		}
		if d.IsDir() || !strings.HasSuffix(strings.ToLower(d.Name()), ".json") {
			return nil
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return fmt.Errorf("%s", locales.Get("errors.orphansJSONInvalid", map[string]any{"path": path}))
		}
		if !json.Valid(data) {
			return fmt.Errorf("%s", locales.Get("errors.orphansJSONInvalid", map[string]any{"path": path}))
		}
		return nil
	})
}

func scanEntityDirs(root string) map[int]string {
	out := map[int]string{}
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
			id, err := strconv.Atoi(entity.Name())
			if err != nil || id <= 0 {
				continue
			}
			out[id] = filepath.Join(root, bucket.Name(), entity.Name())
		}
	}
	return out
}

func sortedIDs(m map[int]string) []int {
	ids := make([]int, 0, len(m))
	for id := range m {
		ids = append(ids, id)
	}
	sort.Ints(ids)
	return ids
}

func collectSubjectRefs(dir string, id int, keepCharacters, keepPersons map[int]bool) error {
	charPath := filepath.Join(dir, "characters.json")
	data, err := os.ReadFile(charPath)
	if err != nil {
		return fmt.Errorf("%s", locales.Get("errors.orphansSubjectReferenceFailed", map[string]any{"id": id, "detail": err}))
	}
	var chars []struct {
		ID     int `json:"id"`
		Actors []struct {
			ID int `json:"id"`
		} `json:"actors"`
	}
	if err := json.Unmarshal(data, &chars); err != nil {
		return fmt.Errorf("%s", locales.Get("errors.orphansSubjectReferenceFailed", map[string]any{"id": id, "detail": err}))
	}
	for _, c := range chars {
		if c.ID > 0 {
			keepCharacters[c.ID] = true
		}
		for _, actor := range c.Actors {
			if actor.ID > 0 {
				keepPersons[actor.ID] = true
			}
		}
	}
	personPath := filepath.Join(dir, "persons.json")
	data, err = os.ReadFile(personPath)
	if err != nil {
		return fmt.Errorf("%s", locales.Get("errors.orphansSubjectReferenceFailed", map[string]any{"id": id, "detail": err}))
	}
	var persons []struct {
		ID int `json:"id"`
	}
	if err := json.Unmarshal(data, &persons); err != nil {
		return fmt.Errorf("%s", locales.Get("errors.orphansSubjectReferenceFailed", map[string]any{"id": id, "detail": err}))
	}
	for _, p := range persons {
		if p.ID > 0 {
			keepPersons[p.ID] = true
		}
	}
	return nil
}

func imageDirs(dataDir, kind string) []string {
	var dirs []string
	for _, size := range []string{"large", "grid", "small"} {
		dirs = append(dirs, filepath.Join(dataDir, "images", kind+"_"+size))
	}
	return dirs
}

func parsePortraitID(name string) (int, bool) {
	if !strings.HasSuffix(name, ".jpg") {
		return 0, false
	}
	base := strings.TrimSuffix(name, ".jpg")
	if base == "" {
		return 0, false
	}
	for _, c := range base {
		if c < '0' || c > '9' {
			return 0, false
		}
	}
	id, err := strconv.Atoi(base)
	if err != nil || id <= 0 {
		return 0, false
	}
	return id, true
}

func (p *Plan) collectOrphanPortraitImages(dir string, keep map[int]bool, count *int) {
	buckets, err := os.ReadDir(dir)
	if err != nil {
		return
	}
	for _, bucket := range buckets {
		if !bucket.IsDir() {
			continue
		}
		files, err := os.ReadDir(filepath.Join(dir, bucket.Name()))
		if err != nil {
			continue
		}
		for _, file := range files {
			if !file.Type().IsRegular() {
				continue
			}
			id, ok := parsePortraitID(file.Name())
			if !ok {
				continue
			}
			if keep[id] && bucket.Name() == strconv.Itoa(id%10) {
				continue
			}
			p.removeFiles = append(p.removeFiles, filepath.Join(dir, bucket.Name(), file.Name()))
			*count++
		}
	}
}

func countPhotoFiles(dir string) int {
	count := 0
	_ = filepath.WalkDir(dir, func(path string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() || !d.Type().IsRegular() {
			return nil
		}
		if _, _, ok := photos.ParseFileName(d.Name()); ok {
			count++
		}
		return nil
	})
	return count
}

func (p *Plan) collectEmptyAlbumJSON(dataDir, kind string, existing map[int]string, keep map[int]bool) {
	for id, apiDir := range existing {
		if !keep[id] {
			continue
		}
		metaPath := filepath.Join(apiDir, "photos.json")
		info, err := os.Stat(metaPath)
		if err != nil || !info.Mode().IsRegular() {
			continue
		}
		if len(photos.ScanEntity(dataDir, kind, id)) == 0 {
			p.removeFiles = append(p.removeFiles, metaPath)
			p.Stats.AlbumJSON++
		}
	}
}

func (p *Plan) collectTempFiles(dataDir string) {
	for _, name := range []string{"api", "images", "photos", "index"} {
		root := filepath.Join(dataDir, name)
		_ = filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
			if err != nil || d.IsDir() || !d.Type().IsRegular() {
				return nil
			}
			if strings.HasPrefix(d.Name(), ".tmp-") {
				p.tempFiles = append(p.tempFiles, path)
				p.Stats.TempFiles++
			}
			return nil
		})
	}
}

func (p *Plan) collectEmptyDirs() {
	removedDirs := map[string]bool{}
	for _, dir := range p.removeDirs {
		removedDirs[filepath.Clean(dir)] = true
	}
	removedFiles := map[string]bool{}
	for _, path := range p.removeFiles {
		removedFiles[filepath.Clean(path)] = true
	}
	for _, path := range p.tempFiles {
		removedFiles[filepath.Clean(path)] = true
	}
	var dirs []string
	var walk func(dir string, isRoot bool) bool
	walk = func(dir string, isRoot bool) bool {
		entries, err := os.ReadDir(dir)
		if err != nil {
			return false
		}
		empty := true
		for _, entry := range entries {
			path := filepath.Clean(filepath.Join(dir, entry.Name()))
			if removedDirs[path] {
				continue
			}
			if entry.IsDir() {
				if walk(path, false) {
					continue
				}
				empty = false
				continue
			}
			if removedFiles[path] {
				continue
			}
			empty = false
		}
		if empty && !isRoot {
			dirs = append(dirs, dir)
			return true
		}
		return empty
	}
	for _, name := range []string{"api", "images", "photos"} {
		root := filepath.Join(p.dataDir, name)
		if info, err := os.Stat(root); err == nil && info.IsDir() {
			walk(root, true)
		}
	}
	sort.Slice(dirs, func(i, j int) bool {
		if len(dirs[i]) != len(dirs[j]) {
			return len(dirs[i]) > len(dirs[j])
		}
		return dirs[i] > dirs[j]
	})
	p.emptyDirs = dirs
	p.Stats.EmptyDirs = len(dirs)
}

// TotalOps 返回清理阶段预计执行的文件/目录操作数
func (p *Plan) TotalOps() int {
	return len(p.removeFiles) + len(p.removeDirs) + len(p.tempFiles) + len(p.emptyDirs)
}

// Execute 执行清理计划；progress 回调的 done/total 表示清理阶段的完成度
func (p *Plan) Execute(canceled func() bool, progress func(done, total int)) (Stats, error) {
	ops := make([]func() error, 0, p.TotalOps())
	for _, path := range p.removeFiles {
		path := path
		ops = append(ops, func() error { return removeIfExists(path, false) })
	}
	for _, path := range p.removeDirs {
		path := path
		ops = append(ops, func() error { return removeIfExists(path, true) })
	}
	for _, path := range p.tempFiles {
		path := path
		ops = append(ops, func() error { return removeIfExists(path, false) })
	}
	for _, path := range p.emptyDirs {
		path := path
		ops = append(ops, func() error { return removeIfExists(path, true) })
	}
	total := len(ops)
	if progress != nil {
		progress(0, total)
	}
	var firstErr error
	for i, op := range ops {
		if canceled != nil && canceled() {
			break
		}
		if err := op(); err != nil && firstErr == nil {
			firstErr = err
		}
		if progress != nil {
			progress(i+1, total)
		}
	}
	return p.Stats, firstErr
}

func removeIfExists(path string, dir bool) error {
	if dir {
		if err := os.RemoveAll(path); err != nil && !os.IsNotExist(err) {
			return err
		}
		return nil
	}
	if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
		return err
	}
	return nil
}
