package server

import (
	"archive/tar"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/vanadiry/seshat/core/config"
	"github.com/vanadiry/seshat/core/log"
	"github.com/vanadiry/seshat/core/photos"
	"github.com/vanadiry/seshat/core/store"
	"github.com/vanadiry/seshat/locales"
)

const bundleFormat = "seshat-bundle"

// bundleMu 串行化数据包导出和导入
var bundleMu sync.Mutex

type bundleExportRequest struct {
	Source      string   `json:"source"`
	IDs         []int    `json:"ids"`
	Trackers    []string `json:"trackers"`
	Description string   `json:"description"`
}

type bundleManifest struct {
	Format      string        `json:"format"`
	Description string        `json:"description,omitempty"`
	ExportedAt  string        `json:"exported_at"`
	Subjects    []int         `json:"subjects"`
	Characters  []int         `json:"characters"`
	Persons     []int         `json:"persons"`
	Images      []bundleImage `json:"images"`
}

type bundleImage struct {
	Kind  string   `json:"kind"`
	ID    int      `json:"id"`
	Sizes []string `json:"sizes"`
}

type bundleMissing struct {
	Kind   string `json:"kind"`
	Entity string `json:"entity,omitempty"`
	ID     int    `json:"id"`
	Size   string `json:"size,omitempty"`
}

type bundleCounts struct {
	Subjects   int `json:"subjects"`
	Characters int `json:"characters"`
	Persons    int `json:"persons"`
	Images     int `json:"images"`
	Photos     int `json:"photos"`
}

type bundleFile struct {
	tarPath string
	fsPath  string
}

type bundleCollector struct {
	ctx        context.Context
	dd         string
	subjects   []int
	characters []int
	persons    []int
	images     []bundleImage
	files      []bundleFile
	missing    []bundleMissing
	seenSub    map[int]bool
	seenChar   map[int]bool
	seenPerson map[int]bool
	seenFile   map[string]bool
}

func handleBundleExport(cfg *config.Config) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if taskLocked() {
			writeError(w, r, http.StatusConflict, locales.Get("errors.taskRunning", nil))
			return
		}
		if !bundleMu.TryLock() {
			writeError(w, r, http.StatusConflict, locales.Get("errors.bundleBusy", nil))
			return
		}
		defer bundleMu.Unlock()
		var req bundleExportRequest
		limitBody(w, r)
		if !decodeJSON(w, r, &req) {
			return
		}
		ids, err := bundleRootIDs(cfg, req)
		if err != nil {
			writeError(w, r, http.StatusBadRequest, err.Error())
			return
		}
		if len(ids) == 0 {
			writeError(w, r, http.StatusBadRequest, locales.Get("errors.noExportEntries", nil))
			return
		}
		result, err := exportBundle(r.Context(), cfg, ids, strings.TrimSpace(req.Description))
		if err != nil {
			if isCanceled(err) || errors.Is(err, context.Canceled) {
				return
			}
			if err == errNoBundleData {
				writeError(w, r, http.StatusBadRequest, locales.Get("errors.noExportLocalEntries", nil))
				return
			}
			log.Error("bundle export", "err", err)
			writeError(w, r, http.StatusInternalServerError, locales.Get("errors.exportFailed", nil))
			return
		}
		writeJSON(w, result)
	}
}

var errNoBundleData = errors.New("no bundle data")

func bundleRootIDs(cfg *config.Config, req bundleExportRequest) ([]int, error) {
	seen := map[int]bool{}
	var ids []int
	switch req.Source {
	case "ids":
		if len(req.IDs) == 0 {
			return nil, errors.New(locales.Get("errors.idsEmpty", nil))
		}
		for _, id := range req.IDs {
			if id <= 0 {
				return nil, errors.New(locales.Get("errors.idPositive", nil))
			}
			if !seen[id] {
				seen[id] = true
				ids = append(ids, id)
			}
		}
	case "trackers":
		if len(req.Trackers) == 0 {
			return nil, errors.New(locales.Get("errors.trackersEmpty", nil))
		}
		for _, name := range req.Trackers {
			if !validTrackerName(name) {
				return nil, fmt.Errorf("%s", locales.Get("errors.trackerNameInvalid", map[string]any{"name": name}))
			}
		}
		if missing := missingTrackerNames(cfg, req.Trackers); len(missing) > 0 {
			return nil, fmt.Errorf("%s", locales.Get("errors.trackerNotFound", map[string]any{"names": strings.Join(missing, locales.Get("common.listSeparator", nil))}))
		}
		for _, id := range trackerIDsByNames(cfg, req.Trackers) {
			if id > 0 && !seen[id] {
				seen[id] = true
				ids = append(ids, id)
			}
		}
	default:
		return nil, errors.New(locales.Get("errors.sourceInvalid", nil))
	}
	sort.Ints(ids)
	return ids, nil
}

func exportBundle(ctx context.Context, cfg *config.Config, rootIDs []int, description string) (map[string]any, error) {
	dd := cfg.DataDir()
	c := &bundleCollector{
		ctx:        ctx,
		dd:         dd,
		seenSub:    map[int]bool{},
		seenChar:   map[int]bool{},
		seenPerson: map[int]bool{},
		seenFile:   map[string]bool{},
		missing:    []bundleMissing{},
		images:     []bundleImage{},
	}

	for _, id := range rootIDs {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		if c.seenSub[id] {
			continue
		}
		c.seenSub[id] = true
		if !c.addEntity("subjects", id, &c.subjects, c.missingEntity("subjects", id)) {
			continue
		}
		c.addImages("subject", "subjects", id)
		c.addCharacters(id)
		c.addPersons(id)
	}
	if len(c.files) == 0 {
		return nil, errNoBundleData
	}

	sort.Ints(c.subjects)
	sort.Ints(c.characters)
	sort.Ints(c.persons)
	sort.Slice(c.images, func(i, j int) bool {
		if c.images[i].Kind != c.images[j].Kind {
			return c.images[i].Kind < c.images[j].Kind
		}
		return c.images[i].ID < c.images[j].ID
	})
	sort.Slice(c.missing, func(i, j int) bool {
		a, b := c.missing[i], c.missing[j]
		if a.Kind != b.Kind {
			return a.Kind < b.Kind
		}
		if a.Entity != b.Entity {
			return a.Entity < b.Entity
		}
		if a.ID != b.ID {
			return a.ID < b.ID
		}
		return a.Size < b.Size
	})
	sort.Slice(c.files, func(i, j int) bool { return c.files[i].tarPath < c.files[j].tarPath })

	manifest := bundleManifest{
		Format:      bundleFormat,
		Description: description,
		ExportedAt:  time.Now().Format(time.RFC3339),
		Subjects:    c.subjects,
		Characters:  c.characters,
		Persons:     c.persons,
		Images:      c.images,
	}
	manifestData, err := json.MarshalIndent(manifest, "", "  ")
	if err != nil {
		return nil, err
	}

	exportsDir := filepath.Join(config.Dir(), "exports")
	if err := os.MkdirAll(exportsDir, 0o755); err != nil {
		return nil, err
	}
	filename := nextBundleFilename(exportsDir)
	finalPath := filepath.Join(exportsDir, filename)
	tmp, err := os.CreateTemp(exportsDir, ".seshat-export-*.tmp")
	if err != nil {
		return nil, err
	}
	tmpName := tmp.Name()
	keep := false
	defer func() {
		tmp.Close()
		if !keep {
			os.Remove(tmpName)
		}
	}()

	tw := tar.NewWriter(tmp)
	if err := writeTarFile(tw, "manifest.json", manifestData, time.Now()); err != nil {
		return nil, err
	}
	for _, f := range c.files {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		if err := writeTarPath(tw, f.tarPath, f.fsPath); err != nil {
			return nil, err
		}
	}
	if err := tw.Close(); err != nil {
		return nil, err
	}
	if err := tmp.Close(); err != nil {
		return nil, err
	}
	if err := os.Rename(tmpName, finalPath); err != nil {
		return nil, err
	}
	keep = true
	stat, err := os.Stat(finalPath)
	if err != nil {
		return nil, err
	}

	imageFiles := 0
	for _, img := range c.images {
		imageFiles += len(img.Sizes)
	}
	photoFiles := 0
	for _, f := range c.files {
		if strings.HasPrefix(f.tarPath, "photos/") {
			photoFiles++
		}
	}
	return map[string]any{
		"status":   "ok",
		"path":     finalPath,
		"filename": filename,
		"size":     stat.Size(),
		"counts": bundleCounts{
			Subjects:   len(c.subjects),
			Characters: len(c.characters),
			Persons:    len(c.persons),
			Images:     imageFiles,
			Photos:     photoFiles,
		},
		"missing": c.missing,
	}, nil
}

func (c *bundleCollector) addEntity(domain string, id int, list *[]int, missing bundleMissing) bool {
	if c.ctx != nil && c.ctx.Err() != nil {
		return false
	}
	dir := filepath.Join(store.Dir(c.dd), domain, fmt.Sprintf("%d", id%10), fmt.Sprintf("%d", id))
	entries, err := os.ReadDir(dir)
	if err != nil || len(entries) == 0 {
		c.missing = append(c.missing, missing)
		return false
	}
	added := false
	_ = filepath.WalkDir(dir, func(path string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() || !d.Type().IsRegular() {
			return nil
		}
		rel, err := filepath.Rel(store.Dir(c.dd), path)
		if err != nil {
			return nil
		}
		tarPath := "api/" + filepath.ToSlash(rel)
		if !c.seenFile[tarPath] {
			c.seenFile[tarPath] = true
			c.files = append(c.files, bundleFile{tarPath: tarPath, fsPath: path})
			added = true
		}
		return nil
	})
	if !added {
		c.missing = append(c.missing, missing)
		return false
	}
	*list = append(*list, id)
	return true
}

func (c *bundleCollector) addCharacters(sid int) {
	dir := filepath.Join(store.Dir(c.dd), "subjects", fmt.Sprintf("%d", sid%10), fmt.Sprintf("%d", sid))
	data, err := os.ReadFile(filepath.Join(dir, "characters.json"))
	if err != nil {
		return
	}
	var chars []struct {
		ID     int `json:"id"`
		Actors []struct {
			ID int `json:"id"`
		} `json:"actors"`
	}
	if json.Unmarshal(data, &chars) != nil {
		return
	}
	for _, ch := range chars {
		if c.ctx != nil && c.ctx.Err() != nil {
			return
		}
		if ch.ID <= 0 || c.seenChar[ch.ID] {
			continue
		}
		c.seenChar[ch.ID] = true
		if !c.addEntity("characters", ch.ID, &c.characters, c.missingEntity("characters", ch.ID)) {
			continue
		}
		c.addImages("character", "characters", ch.ID)
		c.addPhotos(photos.KindCharacter, ch.ID)
		for _, actor := range ch.Actors {
			c.addPerson(actor.ID)
		}
	}
}

func (c *bundleCollector) addPersons(sid int) {
	dir := filepath.Join(store.Dir(c.dd), "subjects", fmt.Sprintf("%d", sid%10), fmt.Sprintf("%d", sid))
	data, err := os.ReadFile(filepath.Join(dir, "persons.json"))
	if err != nil {
		return
	}
	var persons []struct {
		ID int `json:"id"`
	}
	if json.Unmarshal(data, &persons) != nil {
		return
	}
	for _, p := range persons {
		if c.ctx != nil && c.ctx.Err() != nil {
			return
		}
		c.addPerson(p.ID)
	}
}

func (c *bundleCollector) addPerson(id int) {
	if c.ctx != nil && c.ctx.Err() != nil {
		return
	}
	if id <= 0 || c.seenPerson[id] {
		return
	}
	c.seenPerson[id] = true
	if !c.addEntity("persons", id, &c.persons, c.missingEntity("persons", id)) {
		return
	}
	c.addImages("person", "persons", id)
	c.addPhotos(photos.KindPerson, id)
}

func (c *bundleCollector) addPhotos(kind string, id int) {
	images := photos.ScanEntity(c.dd, kind, id)
	for _, photoID := range photos.SortedIDs(images) {
		sizes := images[photoID]
		for _, size := range photos.Sizes {
			if c.ctx != nil && c.ctx.Err() != nil {
				return
			}
			if (size == photos.SizeLarge && !sizes.Large) || (size == photos.SizeGrid && !sizes.Grid) {
				continue
			}
			path := photos.ImagePath(c.dd, kind, id, photoID, size)
			if _, err := os.Stat(path); err != nil {
				continue
			}
			tarPath := photos.RelPath(kind, id, photoID, size)
			if c.seenFile[tarPath] {
				continue
			}
			c.seenFile[tarPath] = true
			c.files = append(c.files, bundleFile{tarPath: tarPath, fsPath: path})
		}
	}
}

func (c *bundleCollector) addImages(kind, entity string, id int) {
	sizes := []string{}
	for _, size := range []string{"large", "grid", "small"} {
		if c.ctx != nil && c.ctx.Err() != nil {
			return
		}
		path := filepath.Join(c.dd, "images", fmt.Sprintf("%ss_%s", kind, size), fmt.Sprintf("%d", id%10), fmt.Sprintf("%d.jpg", id))
		if _, err := os.Stat(path); err != nil {
			c.missing = append(c.missing, bundleMissing{Kind: "images", Entity: entity, ID: id, Size: size})
			continue
		}
		rel, err := filepath.Rel(c.dd, path)
		if err != nil {
			continue
		}
		tarPath := filepath.ToSlash(rel)
		if !c.seenFile[tarPath] {
			c.seenFile[tarPath] = true
			c.files = append(c.files, bundleFile{tarPath: tarPath, fsPath: path})
		}
		sizes = append(sizes, size)
	}
	if len(sizes) > 0 {
		c.images = append(c.images, bundleImage{Kind: entity, ID: id, Sizes: sizes})
	}
}

func (c *bundleCollector) missingEntity(kind string, id int) bundleMissing {
	return bundleMissing{Kind: kind, ID: id}
}

func nextBundleFilename(dir string) string {
	base := "seshat-export-" + time.Now().Format("20060102-150405")
	name := base + ".tar"
	for i := 1; ; i++ {
		if _, err := os.Stat(filepath.Join(dir, name)); os.IsNotExist(err) {
			return name
		}
		name = fmt.Sprintf("%s-%d.tar", base, i)
	}
}

func writeTarFile(tw *tar.Writer, name string, data []byte, modTime time.Time) error {
	h := &tar.Header{Name: name, Mode: 0o644, Size: int64(len(data)), ModTime: modTime}
	if err := tw.WriteHeader(h); err != nil {
		return err
	}
	_, err := tw.Write(data)
	return err
}

func writeTarPath(tw *tar.Writer, tarPath, fsPath string) error {
	f, err := os.Open(fsPath)
	if err != nil {
		return err
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		return err
	}
	h := &tar.Header{Name: tarPath, Mode: 0o644, Size: info.Size(), ModTime: info.ModTime()}
	if err := tw.WriteHeader(h); err != nil {
		return err
	}
	_, err = io.Copy(tw, f)
	return err
}
