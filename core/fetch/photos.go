package fetch

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"sync/atomic"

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

type albumImageTask struct {
	Kind     string
	EntityID int
	PhotoID  int
	Size     string
	URL      string
}

type albumJob struct {
	task albumImageTask
	done func()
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

	ctx := contextFor(p)
	var reportMu sync.Mutex
	done := 0
	reportDone := func() {
		if p == nil {
			return
		}
		reportMu.Lock()
		done++
		p.SendPhaseProgress(done, len(ids), "")
		reportMu.Unlock()
	}

	taskCh := make(chan albumJob)
	imgWorkers := maxInt(1, concurrencyImage)
	var imgWG sync.WaitGroup
	for i := 0; i < imgWorkers; i++ {
		imgWG.Add(1)
		go func() {
			defer imgWG.Done()
			for job := range taskCh {
				if ctx.Err() != nil {
					return
				}
				func() {
					defer func() {
						if r := recover(); r != nil {
							log.Error("goroutine panic", "panic", r)
						}
					}()
					if err := downloadAlbumImage(bg, dd, job.task); err != nil {
						if !isCanceled(err) {
							log.Warn("album image download failed", "kind", job.task.Kind, "id", job.task.EntityID, "photo", job.task.PhotoID, "size", job.task.Size, "err", err)
							if p != nil {
								p.SetError(locales.Get("events.albumImageFailed", map[string]any{
									"kind": job.task.Kind, "id": job.task.EntityID, "size": job.task.Size, "detail": err,
								}))
							}
						}
					}
				}()
				job.done()
			}
		}()
	}

	metaJobs := make(chan int)
	metaWorkers := maxInt(1, concurrencyInfo)
	var metaWG sync.WaitGroup
	for i := 0; i < metaWorkers; i++ {
		metaWG.Add(1)
		go func() {
			defer metaWG.Done()
			for id := range metaJobs {
				if ctx.Err() != nil {
					return
				}
				func() {
					defer func() {
						if r := recover(); r != nil {
							log.Error("goroutine panic", "panic", r)
						}
					}()
					tasks, err := prepareAlbumEntity(id, kind, bg, dd, mode)
					if err != nil {
						if !isCanceled(err) {
							log.Warn("album fetch failed", "kind", kind, "id", id, "err", err)
							if p != nil {
								p.SetError(locales.Get("events.albumFailed", map[string]any{"kind": kind, "id": id, "detail": err}))
							}
						}
						reportDone()
						return
					}
					if len(tasks) == 0 {
						reportDone()
						return
					}
					remaining := int32(len(tasks))
					for _, task := range tasks {
						if ctx.Err() != nil {
							return
						}
						job := albumJob{
							task: task,
							done: func() {
								if atomic.AddInt32(&remaining, -1) == 0 {
									reportDone()
								}
							},
						}
						select {
						case taskCh <- job:
						case <-ctx.Done():
							return
						}
					}
				}()
			}
		}()
	}

	for _, id := range ids {
		if ctx.Err() != nil {
			break
		}
		select {
		case metaJobs <- id:
		case <-ctx.Done():
		}
	}
	close(metaJobs)
	metaWG.Wait()
	close(taskCh)
	imgWG.Wait()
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

func parseAlbumItems(raw []byte) ([]json.RawMessage, bool) {
	var doc struct {
		Data []json.RawMessage `json:"data"`
	}
	if err := json.Unmarshal(raw, &doc); err != nil {
		return nil, false
	}
	if doc.Data == nil {
		return nil, false
	}
	return doc.Data, true
}

// mergeAlbumJSON 按 id 合并本地与上游相册 JSON，保留本地独有条目和原始字段
func mergeAlbumJSON(localRaw, remoteRaw []byte) ([]byte, bool, error) {
	remoteItems, ok := parseAlbumItems(remoteRaw)
	if !ok || len(remoteItems) == 0 {
		return nil, false, fmt.Errorf("invalid remote album json")
	}
	merged := make([]json.RawMessage, 0, len(remoteItems))
	index := map[int]int{}
	add := func(raw json.RawMessage) {
		var item struct {
			ID int `json:"id"`
		}
		if json.Unmarshal(raw, &item) != nil || item.ID <= 0 {
			return
		}
		if idx, exists := index[item.ID]; exists {
			merged[idx] = raw
			return
		}
		index[item.ID] = len(merged)
		merged = append(merged, raw)
	}
	localValid := false
	if len(localRaw) > 0 {
		if localItems, ok := parseAlbumItems(localRaw); ok && len(localItems) > 0 {
			localValid = true
			for _, raw := range localItems {
				add(raw)
			}
		}
	}
	for _, raw := range remoteItems {
		add(raw)
	}
	if len(merged) == 0 {
		return nil, false, fmt.Errorf("invalid remote album entries")
	}
	out, err := json.Marshal(struct {
		Total int               `json:"total"`
		Data  []json.RawMessage `json:"data"`
	}{Total: len(merged), Data: merged})
	if err != nil {
		return nil, false, err
	}
	changed := true
	if localValid {
		changed = !bytes.Equal(bytes.TrimSpace(localRaw), out)
	}
	return out, changed, nil
}

func prepareAlbumEntity(id int, kind string, bg *bangumi.Client, dd, mode string) ([]albumImageTask, error) {
	metaKey := store.Key(photos.Domain(kind), id, "photos.json")
	remoteRaw, remote, err := fetchAlbumRemote(bg, kind, id)
	if err != nil {
		return nil, err
	}
	if len(remote) == 0 {
		return nil, nil
	}
	localRaw, err := store.Get(dd, metaKey)
	if err != nil {
		localRaw = nil
	}
	merged, changed, err := mergeAlbumJSON(localRaw, remoteRaw)
	if err != nil {
		return nil, err
	}
	if mode == AlbumOverwrite || changed {
		if err := store.Put(dd, metaKey, merged); err != nil {
			return nil, err
		}
	}
	localImages := photos.ScanEntity(dd, kind, id)
	var tasks []albumImageTask
	for _, rp := range remote {
		sizes := localImages[rp.ID]
		for _, size := range photos.Sizes {
			url := rp.Images[size]
			if url == "" {
				continue
			}
			if mode == AlbumFill {
				if (size == photos.SizeLarge && sizes.Large) || (size == photos.SizeGrid && sizes.Grid) {
					continue
				}
			}
			tasks = append(tasks, albumImageTask{
				Kind: kind, EntityID: id, PhotoID: rp.ID, Size: size, URL: url,
			})
		}
	}
	return tasks, nil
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
	if len(remote) == 0 {
		return nil, nil, nil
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
