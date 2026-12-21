package server

import (
	"net/http"
	"os"
	"strconv"

	"github.com/vanadiry/seshat/core/index"
	"github.com/vanadiry/seshat/core/photos"
	"github.com/vanadiry/seshat/core/store"
	"github.com/vanadiry/seshat/locales"
)

type localPhoto struct {
	ID      int               `json:"id"`
	MainID  int               `json:"mainID"`
	Title   string            `json:"title"`
	Comment string            `json:"comment"`
	Spoiler bool              `json:"spoiler"`
	Images  map[string]string `json:"images"`
}

type localPhotoAlbum struct {
	Total int          `json:"total"`
	Data  []localPhoto `json:"data"`
}

// handlePhotoAlbum 返回由本地图片和可选 JSON 元数据拼装的相册列表
func handlePhotoAlbum(dd, kind string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, ok := parsePhotoPathID(r, "id")
		if !ok {
			writeNotFound(w, r, locales.Get("errors.itemIDInvalid", nil))
			return
		}
		album, ok := buildPhotoAlbum(dd, kind, id, r)
		if !ok {
			writeNotFound(w, r, locales.Get("errors.dataNotFound", nil))
			return
		}
		writeJSON(w, album)
	}
}

// handlePhotoDetail 返回拼装后的单张相册照片
func handlePhotoDetail(dd, kind string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, ok := parsePhotoPathID(r, "id")
		if !ok {
			writeNotFound(w, r, locales.Get("errors.itemIDInvalid", nil))
			return
		}
		photoID, ok := parsePhotoPathID(r, "photoID")
		if !ok {
			writeNotFound(w, r, locales.Get("errors.itemIDInvalid", nil))
			return
		}
		album, ok := buildPhotoAlbum(dd, kind, id, r)
		if !ok {
			writeNotFound(w, r, locales.Get("errors.dataNotFound", nil))
			return
		}
		for _, item := range album.Data {
			if item.ID == photoID {
				writeJSON(w, item)
				return
			}
		}
		writeNotFound(w, r, locales.Get("errors.dataNotFound", nil))
	}
}

// handlePhotoImage 提供本地相册图片，large / grid 互相回退
func handlePhotoImage(dd, kind string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, ok := parsePhotoPathID(r, "id")
		if !ok {
			writeNotFound(w, r, locales.Get("errors.imageNotFound", nil))
			return
		}
		photoID, ok := parsePhotoPathID(r, "photoID")
		if !ok {
			writeNotFound(w, r, locales.Get("errors.imageNotFound", nil))
			return
		}
		size := r.URL.Query().Get("type")
		if size == "" {
			size = photos.SizeGrid
		}
		for _, candidate := range photoImageSizeOrder(size) {
			path := photos.ImagePath(dd, kind, id, photoID, candidate)
			info, err := os.Stat(path)
			if err != nil || !info.Mode().IsRegular() {
				continue
			}
			w.Header().Set("Cache-Control", "no-store")
			http.ServeFile(w, r, path)
			return
		}
		writeNotFound(w, r, locales.Get("errors.imageNotFound", nil))
	}
}

func parsePhotoPathID(r *http.Request, name string) (int, bool) {
	raw := r.PathValue(name)
	for _, c := range raw {
		if c < '0' || c > '9' {
			return 0, false
		}
	}
	id, err := strconv.Atoi(raw)
	if err != nil || id <= 0 {
		return 0, false
	}
	return id, true
}

func buildPhotoAlbum(dd, kind string, id int, r *http.Request) (localPhotoAlbum, bool) {
	if !index.LoadAlbumIndex(dd, kind)[id] {
		return localPhotoAlbum{}, false
	}
	images := photos.ScanEntity(dd, kind, id)
	if len(images) == 0 {
		return localPhotoAlbum{}, false
	}

	metaByID := map[int]photos.Meta{}
	var order []int
	if data, err := store.Get(dd, store.Key(photos.Domain(kind), id, "photos.json")); err == nil {
		if metas, ok := photos.ParseMetadata(data); ok {
			for _, meta := range metas {
				if _, exists := metaByID[meta.ID]; !exists {
					order = append(order, meta.ID)
				}
				metaByID[meta.ID] = meta
			}
		}
	}

	base := requestBaseURL(r)
	seen := map[int]bool{}
	items := make([]localPhoto, 0, len(images))
	add := func(photoID int) {
		sizes := images[photoID]
		if !sizes.Any() || seen[photoID] {
			return
		}
		seen[photoID] = true
		meta := metaByID[photoID]
		item := localPhoto{
			ID:      photoID,
			MainID:  id,
			Title:   meta.Title,
			Comment: meta.Comment,
			Spoiler: meta.Spoiler,
			Images:  buildPhotoImageURLs(base, kind, id, photoID),
		}
		items = append(items, item)
	}

	for _, photoID := range order {
		if _, exists := images[photoID]; exists {
			add(photoID)
		}
	}
	for _, photoID := range photos.SortedIDs(images) {
		if !seen[photoID] {
			add(photoID)
		}
	}
	if len(items) == 0 {
		return localPhotoAlbum{}, false
	}
	return localPhotoAlbum{Total: len(items), Data: items}, true
}

// photoImageSizeOrder 按现有实体图片的回退规则筛选出相册实际支持的尺寸
func photoImageSizeOrder(requested string) []string {
	var order []string
	for _, candidate := range imageSizeOrder(requested) {
		if candidate == photos.SizeLarge || candidate == photos.SizeGrid {
			order = append(order, candidate)
		}
	}
	return order
}

func buildPhotoImageURLs(base, kind string, id, photoID int) map[string]string {
	prefix := base + "/api/p1/" + photos.Domain(kind) + "/" + strconv.Itoa(id) + "/photos/" + strconv.Itoa(photoID) + "/image?type="
	out := make(map[string]string, 5)
	for _, key := range []string{"large", "common", "medium", "small", "grid"} {
		out[key] = prefix + key
	}
	return out
}
