package fetch

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sync"

	"github.com/vanadiry/seshat/core/bangumi"
	"github.com/vanadiry/seshat/core/log"
	"github.com/vanadiry/seshat/core/photos"
	"github.com/vanadiry/seshat/core/store"
	"github.com/vanadiry/seshat/locales"
)

const (
	AlbumNone      = "none"
	AlbumFill      = "fill"
	AlbumOverwrite = "overwrite"
)

type remotePhoto struct {
	ID     int
	Images map[string]string
}

type albumPlan struct {
	tasks []albumImageTask
	prune bool
	keep  map[int]bool
}

type albumImageTask struct {
	Kind     string
	EntityID int
	PhotoID  int
	Size     string
	URL      string
}

type nextAlbumPage struct {
	Data  []json.RawMessage `json:"data"`
	Total int               `json:"total"`
}

// CollectCharacterIDs 从选中条目的 characters.json 收集角色 ID
func CollectCharacterIDs(dd string, subjectIDs []int) []int {
	seen := map[int]bool{}
	var ids []int
	for _, sid := range subjectIDs {
		data, err := store.Get(dd, store.Key("subjects", sid, "characters.json"))
		if err != nil {
			continue
		}
		var chars []struct {
			ID int `json:"id"`
		}
		if json.Unmarshal(data, &chars) != nil {
			continue
		}
		for _, c := range chars {
			if c.ID > 0 && !seen[c.ID] {
				seen[c.ID] = true
				ids = append(ids, c.ID)
			}
		}
	}
	return ids
}

// CollectPersonIDs 从选中条目的 persons.json 和 characters.json 的 actors 收集人物 ID
func CollectPersonIDs(dd string, subjectIDs []int) []int {
	seen := map[int]bool{}
	var ids []int
	add := func(id int) {
		if id > 0 && !seen[id] {
			seen[id] = true
			ids = append(ids, id)
		}
	}
	for _, sid := range subjectIDs {
		if data, err := store.Get(dd, store.Key("subjects", sid, "persons.json")); err == nil {
			var persons []struct {
				ID int `json:"id"`
			}
			if json.Unmarshal(data, &persons) == nil {
				for _, p := range persons {
					add(p.ID)
				}
			}
		}
		if data, err := store.Get(dd, store.Key("subjects", sid, "characters.json")); err == nil {
			var chars []struct {
				Actors []struct {
					ID int `json:"id"`
				} `json:"actors"`
			}
			if json.Unmarshal(data, &chars) == nil {
				for _, c := range chars {
					for _, a := range c.Actors {
						add(a.ID)
					}
				}
			}
		}
	}
	return ids
}

// SyncAlbums 按指定模式同步角色/人物相册元数据和图片
func SyncAlbums(ids []int, kind string, bg *bangumi.Client, dd string, p Progress, mode string, phaseBase, concurrencyInfo, concurrencyImage int) {
	if mode == "" || mode == AlbumNone || len(ids) == 0 {
		return
	}
	if bg == nil {
		return
	}
	if p != nil {
		p.BeginPhase(phaseBase)
		p.SendPhaseProgress(0, len(ids), "")
	}

	plans := make([]albumPlan, len(ids))
	sem := make(chan struct{}, maxInt(1, concurrencyInfo))
	var wg sync.WaitGroup
	var mu sync.Mutex
	var done int
	ctx := contextFor(p)
	for i, id := range ids {
		if ctx.Err() != nil {
			break
		}
		wg.Add(1)
		go func(idx, id int) {
			defer func() {
				if r := recover(); r != nil {
					log.Error("goroutine panic", "panic", r)
				}
			}()
			defer wg.Done()
			select {
			case sem <- struct{}{}:
			case <-ctx.Done():
				return
			}
			defer func() { <-sem }()
			if ctx.Err() != nil {
				return
			}
			plan, err := prepareAlbum(id, kind, bg, dd, mode)
			if err != nil {
				if !isCanceled(err) {
					log.Warn("album fetch failed", "kind", kind, "id", id, "err", err)
					if p != nil {
						p.SetError(locales.Get("events.albumFailed", map[string]any{"kind": kind, "id": id, "detail": err}))
					}
				}
			} else {
				plans[idx] = plan
			}
			if p != nil {
				mu.Lock()
				done++
				p.SendPhaseProgress(done, len(ids), "")
				mu.Unlock()
			}
		}(i, id)
	}
	wg.Wait()
	if taskCanceled(p) {
		return
	}

	var tasks []albumImageTask
	for _, plan := range plans {
		tasks = append(tasks, plan.tasks...)
	}
	if p != nil {
		p.BeginPhase(phaseBase + 1)
		p.SendPhaseProgress(0, len(tasks), "")
	}
	if len(tasks) > 0 {
		imgSem := make(chan struct{}, maxInt(1, concurrencyImage))
		var imgWg sync.WaitGroup
		var imgMu sync.Mutex
		var imgDone int
		for _, task := range tasks {
			if ctx.Err() != nil {
				break
			}
			imgWg.Add(1)
			go func(task albumImageTask) {
				defer func() {
					if r := recover(); r != nil {
						log.Error("goroutine panic", "panic", r)
					}
				}()
				defer imgWg.Done()
				select {
				case imgSem <- struct{}{}:
				case <-ctx.Done():
					return
				}
				defer func() { <-imgSem }()
				if ctx.Err() != nil {
					return
				}
				if err := downloadAlbumImage(bg, dd, task); err != nil {
					if !isCanceled(err) {
						log.Warn("album image download failed", "kind", task.Kind, "id", task.EntityID, "photo", task.PhotoID, "size", task.Size, "err", err)
						if p != nil {
							p.SetError(locales.Get("events.albumImageFailed", map[string]any{
								"kind": task.Kind, "id": task.EntityID, "size": task.Size, "detail": err,
							}))
						}
					}
				}
				if p != nil {
					imgMu.Lock()
					imgDone++
					p.SendPhaseProgress(imgDone, len(tasks), "")
					imgMu.Unlock()
				}
			}(task)
		}
		imgWg.Wait()
	}
	if taskCanceled(p) {
		return
	}
	for i, plan := range plans {
		if !plan.prune {
			continue
		}
		if err := photos.PruneEntity(dd, kind, ids[i], plan.keep); err != nil {
			log.Warn("album prune failed", "kind", kind, "id", ids[i], "err", err)
		}
	}
}

func contextFor(p Progress) context.Context {
	if p != nil {
		return p.Context()
	}
	return context.Background()
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}

func prepareAlbum(id int, kind string, bg *bangumi.Client, dd, mode string) (albumPlan, error) {
	metaKey := store.Key(photos.Domain(kind), id, "photos.json")
	raw, err := store.Get(dd, metaKey)
	hasJSON := err == nil
	var metas []photos.Meta
	validJSON := false
	if hasJSON {
		metas, validJSON = photos.ParseMetadata(raw)
		if validJSON && len(metas) == 0 {
			validJSON = false
		}
	}
	localImages := photos.ScanEntity(dd, kind, id)

	needRemote := mode == AlbumOverwrite || !validJSON
	if !needRemote {
		for _, meta := range metas {
			sizes := localImages[meta.ID]
			if !sizes.Large || !sizes.Grid {
				needRemote = true
				break
			}
		}
		if len(metas) == 0 && len(localImages) > 0 {
			needRemote = true
		}
	}
	if mode == AlbumFill && !needRemote {
		return albumPlan{}, nil
	}

	var remoteBytes []byte
	var remote []remotePhoto
	if needRemote {
		remoteBytes, remote, err = fetchAlbumRemote(bg, kind, id)
		if err != nil {
			return albumPlan{}, err
		}
	}

	if mode == AlbumOverwrite {
		if len(remote) == 0 {
			if err := os.Remove(filepath.Join(store.Dir(dd), metaKey)); err != nil && !os.IsNotExist(err) {
				return albumPlan{}, err
			}
			return albumPlan{prune: true, keep: map[int]bool{}}, nil
		}
		if err := store.Put(dd, metaKey, remoteBytes); err != nil {
			return albumPlan{}, err
		}
		keep := make(map[int]bool, len(remote))
		var tasks []albumImageTask
		for _, rp := range remote {
			keep[rp.ID] = true
			for _, size := range photos.Sizes {
				url := rp.Images[size]
				if url == "" {
					continue
				}
				tasks = append(tasks, albumImageTask{
					Kind: kind, EntityID: id, PhotoID: rp.ID, Size: size, URL: url,
				})
			}
		}
		return albumPlan{tasks: tasks, prune: true, keep: keep}, nil
	}

	// AlbumFill
	if !needRemote {
		return albumPlan{}, nil
	}
	if len(remote) == 0 {
		return albumPlan{}, nil
	}
	remoteByID := make(map[int]remotePhoto, len(remote))
	for _, rp := range remote {
		remoteByID[rp.ID] = rp
	}
	var targetIDs []int
	if !validJSON {
		if err := store.Put(dd, metaKey, remoteBytes); err != nil {
			return albumPlan{}, err
		}
		for _, rp := range remote {
			targetIDs = append(targetIDs, rp.ID)
		}
	} else {
		for _, meta := range metas {
			if _, ok := remoteByID[meta.ID]; ok {
				targetIDs = append(targetIDs, meta.ID)
			}
		}
	}
	var tasks []albumImageTask
	for _, pid := range targetIDs {
		sizes := localImages[pid]
		rp := remoteByID[pid]
		for _, size := range photos.Sizes {
			if (size == photos.SizeLarge && sizes.Large) || (size == photos.SizeGrid && sizes.Grid) {
				continue
			}
			url := rp.Images[size]
			if url == "" {
				continue
			}
			tasks = append(tasks, albumImageTask{
				Kind: kind, EntityID: id, PhotoID: pid, Size: size, URL: url,
			})
		}
	}
	return albumPlan{tasks: tasks}, nil
}

func fetchAlbumRemote(bg *bangumi.Client, kind string, id int) ([]byte, []remotePhoto, error) {
	path := fmt.Sprintf("p1/%s/%d/photos", photos.Domain(kind), id)
	var raws []json.RawMessage
	offset := 0
	total := 0
	for {
		data, err := bg.GetRawPaged(path, offset, 100)
		if err != nil {
			return nil, nil, err
		}
		var page nextAlbumPage
		if err := json.Unmarshal(data, &page); err != nil {
			return nil, nil, err
		}
		if offset == 0 {
			total = page.Total
		}
		if len(page.Data) == 0 {
			break
		}
		raws = append(raws, page.Data...)
		offset += len(page.Data)
		if total > 0 && offset >= total {
			break
		}
		if total <= 0 && len(page.Data) < 100 {
			break
		}
	}
	if len(raws) == 0 {
		return nil, nil, nil
	}
	out, err := json.Marshal(struct {
		Total int               `json:"total"`
		Data  []json.RawMessage `json:"data"`
	}{Total: len(raws), Data: raws})
	if err != nil {
		return nil, nil, err
	}
	remote := make([]remotePhoto, 0, len(raws))
	for _, raw := range raws {
		var item struct {
			ID     int               `json:"id"`
			Images map[string]string `json:"images"`
		}
		if json.Unmarshal(raw, &item) != nil || item.ID <= 0 {
			continue
		}
		remote = append(remote, remotePhoto{ID: item.ID, Images: item.Images})
	}
	return out, remote, nil
}

func downloadAlbumImage(bg *bangumi.Client, dd string, task albumImageTask) error {
	data, err := bg.GetImageURL(task.URL)
	if err != nil {
		return err
	}
	path := photos.ImagePath(dd, task.Kind, task.EntityID, task.PhotoID, task.Size)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	if err := store.WriteAtomic(path, data, 0o644); err != nil {
		return err
	}
	return nil
}
