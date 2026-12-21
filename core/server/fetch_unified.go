package server

import (
	"fmt"
	"net/http"
	"strings"

	"github.com/vanadiry/seshat/core/bangumi"
	"github.com/vanadiry/seshat/core/config"
	"github.com/vanadiry/seshat/core/events"
	"github.com/vanadiry/seshat/core/fetch"
	"github.com/vanadiry/seshat/core/index"
	"github.com/vanadiry/seshat/core/log"
	"github.com/vanadiry/seshat/core/photos"
	"github.com/vanadiry/seshat/core/store"
	"github.com/vanadiry/seshat/locales"
)

const (
	fetchSourceTrackerNew   = "tracker_new"
	fetchSourceTrackerAll   = "tracker_all"
	fetchSourceTrackerNames = "tracker_names"
	fetchSourceIDs          = "ids"
	fetchSourceLocal        = "local"

	fetchJSONFill      = "fill"
	fetchJSONOverwrite = "overwrite"

	fetchImagesNone      = "none"
	fetchImagesFill      = "fill"
	fetchImagesOverwrite = "overwrite"

	fetchAlbumNone      = "none"
	fetchAlbumFill      = "fill"
	fetchAlbumOverwrite = "overwrite"
)

type fetchRequest struct {
	Source         string   `json:"source"`
	Names          []string `json:"names"`
	IDs            []int    `json:"ids"`
	JSON           string   `json:"json"`
	Images         string   `json:"images"`
	CharacterAlbum string   `json:"character_album"`
	PersonAlbum    string   `json:"person_album"`
}

func (r *fetchRequest) validate() error {
	switch r.Source {
	case fetchSourceTrackerNew, fetchSourceTrackerAll, fetchSourceLocal:
	case fetchSourceTrackerNames:
		if len(r.Names) == 0 {
			return fmt.Errorf("%s", locales.Get("errors.namesEmpty", nil))
		}
		for _, name := range r.Names {
			if !validTrackerName(name) {
				return fmt.Errorf("%s", locales.Get("errors.trackerNameInvalid", map[string]any{"name": name}))
			}
		}
	case fetchSourceIDs:
		if len(r.IDs) == 0 {
			return fmt.Errorf("%s", locales.Get("errors.idsRequired", nil))
		}
		for _, id := range r.IDs {
			if id <= 0 {
				return fmt.Errorf("%s", locales.Get("errors.idPositive", nil))
			}
		}
	default:
		return fmt.Errorf("%s", locales.Get("errors.sourceInvalid", nil))
	}
	switch r.JSON {
	case fetchJSONFill, fetchJSONOverwrite:
	default:
		return fmt.Errorf("%s", locales.Get("errors.jsonInvalid", nil))
	}
	switch r.Images {
	case fetchImagesNone, fetchImagesFill, fetchImagesOverwrite:
	default:
		return fmt.Errorf("%s", locales.Get("errors.imagesInvalid", nil))
	}
	switch r.CharacterAlbum {
	case "", fetchAlbumNone, fetchAlbumFill, fetchAlbumOverwrite:
	default:
		return fmt.Errorf("%s", locales.Get("errors.characterAlbumInvalid", nil))
	}
	switch r.PersonAlbum {
	case "", fetchAlbumNone, fetchAlbumFill, fetchAlbumOverwrite:
	default:
		return fmt.Errorf("%s", locales.Get("errors.personAlbumInvalid", nil))
	}
	return nil
}

func trackerIDsByNames(cfg *config.Config, names []string) []int {
	seen := map[int]bool{}
	var ids []int
	for _, name := range names {
		for _, sid := range trackerIDsByID(cfg, name) {
			if !seen[sid] {
				seen[sid] = true
				ids = append(ids, sid)
			}
		}
	}
	return ids
}

func resolveFetchIDs(cfg *config.Config, dd string, req fetchRequest) ([]int, error) {
	switch req.Source {
	case fetchSourceTrackerNew:
		all := allTrackerIDs(cfg)
		existing := map[int]bool{}
		if list, err := index.LoadCached[[]store.SubjectSummary](store.IndexFile(dd, "subjects.json")); err == nil {
			for _, s := range list {
				existing[s.ID] = true
			}
		}
		ids := make([]int, 0, len(all))
		for _, sid := range all {
			if !existing[sid] || fetch.SubjectCoreIncomplete(dd, sid) {
				ids = append(ids, sid)
			}
		}
		return ids, nil
	case fetchSourceTrackerAll:
		return allTrackerIDs(cfg), nil
	case fetchSourceTrackerNames:
		if missing := missingTrackerNames(cfg, req.Names); len(missing) > 0 {
			return nil, fmt.Errorf("%s", locales.Get("errors.trackerNotFound", map[string]any{"names": strings.Join(missing, locales.Get("common.listSeparator", nil))}))
		}
		ids := trackerIDsByNames(cfg, req.Names)
		if len(ids) == 0 {
			return nil, fmt.Errorf("%s", locales.Get("errors.trackerEmpty", nil))
		}
		return ids, nil
	case fetchSourceIDs:
		return req.IDs, nil
	case fetchSourceLocal:
		return collectAllSubjectIDs(dd), nil
	default:
		return nil, fmt.Errorf("%s", locales.Get("errors.sourceInvalid", nil))
	}
}

func handleFetchUnified(cfg *config.Config, bg *bangumi.Client, dd, imgDir string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req fetchRequest
		limitBody(w, r)
		if !decodeJSON(w, r, &req) {
			return
		}
		serveFetchRequest(w, r, cfg, bg, dd, imgDir, req)
	}
}

func serveFetchRequest(w http.ResponseWriter, r *http.Request, cfg *config.Config, bg *bangumi.Client, dd, imgDir string, req fetchRequest) {
	resp, code, err := dispatchFetch(cfg, bg, dd, imgDir, req)
	if err != nil {
		writeError(w, r, code, err.Error())
		return
	}
	writeJSON(w, resp)
}

func fetchPhasePlan(withImages, withCharacterAlbums, withPersonAlbums bool) []phaseSpec {
	names := []string{locales.Get("progress.fetchSubjects", nil)}
	if withImages {
		names = append(names,
			locales.Get("progress.downloadSubjectImages", nil),
			locales.Get("progress.downloadCharacterImages", nil),
			locales.Get("progress.downloadPersonImages", nil),
		)
	}
	if withCharacterAlbums {
		names = append(names,
			locales.Get("progress.fetchCharacterAlbums", nil),
			locales.Get("progress.downloadCharacterAlbums", nil),
		)
	}
	if withPersonAlbums {
		names = append(names,
			locales.Get("progress.fetchPersonAlbums", nil),
			locales.Get("progress.downloadPersonAlbums", nil),
		)
	}
	specs := splitPhaseRanges(0, 95, names...)
	return append(specs, phaseSpec{Name: locales.Get("progress.rebuildIndex", nil), Start: 95, End: 100})
}

func dispatchFetch(cfg *config.Config, bg *bangumi.Client, dd, imgDir string, req fetchRequest) (map[string]any, int, error) {
	if cfg.Upstream.BaseURL == "" {
		return nil, http.StatusBadRequest, fmt.Errorf("%s", locales.Get("errors.baseURLMissing", nil))
	}
	if err := req.validate(); err != nil {
		return nil, http.StatusBadRequest, err
	}
	if (req.CharacterAlbum != "" && req.CharacterAlbum != fetchAlbumNone ||
		req.PersonAlbum != "" && req.PersonAlbum != fetchAlbumNone) && cfg.Upstream.NextBaseURL == "" {
		return nil, http.StatusBadRequest, fmt.Errorf("%s", locales.Get("errors.nextBaseURLMissing", nil))
	}
	ids, err := resolveFetchIDs(cfg, dd, req)
	if err != nil {
		return nil, http.StatusBadRequest, err
	}
	if taskLocked() {
		return nil, http.StatusConflict, fmt.Errorf("%s", locales.Get("errors.taskRunning", nil))
	}
	if len(ids) == 0 {
		return map[string]any{"status": "done", "count": 0}, http.StatusOK, nil
	}

	p := newProgress(100, "fetch", locales.Get("progress.fetchData", nil))
	withCharacterAlbums := req.CharacterAlbum == fetchAlbumFill || req.CharacterAlbum == fetchAlbumOverwrite
	withPersonAlbums := req.PersonAlbum == fetchAlbumFill || req.PersonAlbum == fetchAlbumOverwrite
	p.SetPlan(fetchPhasePlan(req.Images != fetchImagesNone, withCharacterAlbums, withPersonAlbums))
	log.Info("unified fetch", "source", req.Source, "count", len(ids), "json", req.JSON, "images", req.Images)
	go func() {
		defer p.Finish()
		defer func() {
			if r := recover(); r != nil {
				log.Error("goroutine panic", "panic", r)
				events.Bus.Error(locales.Get("events.taskPanic", map[string]any{"detail": r}))
			}
		}()
		taskBg := bg.WithContext(p.Context())
		p.BeginPhase(1)
		if taskCanceled(p) {
			return
		}
		var success []int
		if req.JSON == fetchJSONOverwrite {
			success = fetch.SubjectList(ids, taskBg, dd, imgDir, p, cfg.Server.ConcurrencyInfo)
		} else {
			success = fetch.SubjectListFill(ids, taskBg, dd, imgDir, p, cfg.Server.ConcurrencyInfo)
		}

		if taskCanceled(p) {
			return
		}
		if req.Images != fetchImagesNone {
			if req.Images == fetchImagesOverwrite {
				fetch.DownloadImagesScopedForce(dd, taskBg, p, 2, ids, cfg.Server.ConcurrencyImage)
			} else {
				fetch.DownloadImagesScoped(dd, taskBg, p, 2, ids, cfg.Server.ConcurrencyImage)
			}
		}

		if taskCanceled(p) {
			return
		}
		if withCharacterAlbums || withPersonAlbums {
			albumBase := 2
			if req.Images != fetchImagesNone {
				albumBase += 3
			}
			nextBg := bangumi.NewClient(cfg.Upstream.UserAgent, cfg.Upstream.NextBaseURL, func() string {
				return cfg.Access.Token
			}, cfg.ProxyURL()).WithContext(p.Context())
			if withCharacterAlbums {
				charIDs := fetch.CollectCharacterIDs(dd, ids)
				fetch.SyncAlbums(charIDs, photos.KindCharacter, nextBg, dd, p, req.CharacterAlbum, albumBase, cfg.Server.ConcurrencyInfo, cfg.Server.ConcurrencyImage)
				albumBase += 2
			}
			if withPersonAlbums && !taskCanceled(p) {
				personIDs := fetch.CollectPersonIDs(dd, ids)
				fetch.SyncAlbums(personIDs, photos.KindPerson, nextBg, dd, p, req.PersonAlbum, albumBase, cfg.Server.ConcurrencyInfo, cfg.Server.ConcurrencyImage)
			}
		}

		if taskCanceled(p) {
			return
		}
		p.BeginPhase(p.Phases)
		buildIndexes(dd, p)
		if taskCanceled(p) {
			return
		}
		if req.Source == fetchSourceIDs {
			for _, sid := range success {
				addToSeshatTracker(sid)
			}
		}
	}()
	return map[string]any{"status": "fetching", "count": len(ids), "task_id": p.ID}, http.StatusOK, nil
}
