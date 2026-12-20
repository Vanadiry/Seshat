package server

import (
	"net/http"
	"path/filepath"

	"github.com/vanadiry/seshat/core/bangumi"
	"github.com/vanadiry/seshat/core/config"
	"github.com/vanadiry/seshat/core/events"
	"github.com/vanadiry/seshat/core/fetch"
	"github.com/vanadiry/seshat/core/index"
	"github.com/vanadiry/seshat/core/log"
	"github.com/vanadiry/seshat/core/store"
	"github.com/vanadiry/seshat/locales"
)

func handleFetchAll(cfg *config.Config, bg *bangumi.Client, dd, imgDir string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		serveFetchRequest(w, r, cfg, bg, dd, imgDir, fetchRequest{
			Source: fetchSourceTrackerAll,
			JSON:   fetchJSONOverwrite,
			Images: fetchImagesFill,
		})
	}
}

func handleFetchDeep(cfg *config.Config, bg *bangumi.Client, dd, imgDir string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if cfg.Upstream.BaseURL == "" {
			writeError(w, r, 400, "base_url not configured")
			return
		}
		var req struct {
			ConfirmClean bool `json:"confirm_clean"`
		}
		limitBody(w, r)
		if !decodeJSON(w, r, &req) {
			return
		}
		if !req.ConfirmClean {
			writeError(w, r, http.StatusBadRequest, locales.Get("errors.rebuildConfirm", nil))
			return
		}
		if taskLocked() {
			writeError(w, r, 409, locales.Get("errors.taskRunning", nil))
			return
		}
		p := newProgress(100, "rebuild_all", locales.Get("progress.rebuildAll", nil))
		go func() {
			defer p.Finish()
			defer func() {
				if r := recover(); r != nil {
					log.Error("goroutine panic", "panic", r)
					events.Bus.Error(locales.Get("events.taskPanic", map[string]any{"detail": r}))
				}
			}()
			forceRefresh(cfg, bg.WithContext(p.Context()), dd, imgDir, p)
		}()
		writeJSON(w, map[string]any{"status": "deep refresh", "task_id": p.ID})
	}
}

func handleFetchTracker(cfg *config.Config, bg *bangumi.Client, dd, imgDir string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Names []string `json:"names"`
		}
		limitBody(w, r)
		if !decodeJSON(w, r, &req) {
			return
		}
		serveFetchRequest(w, r, cfg, bg, dd, imgDir, fetchRequest{
			Source: fetchSourceTrackerNames,
			Names:  req.Names,
			JSON:   fetchJSONOverwrite,
			Images: fetchImagesFill,
		})
	}
}

func handleFetchUser(cfg *config.Config, bg *bangumi.Client, dd, imgDir string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if cfg.Upstream.BaseURL == "" {
			writeError(w, r, 400, "base_url not configured")
			return
		}
		pref, _ := config.LoadPreferences()
		if pref == nil {
			pref = &config.DefaultPreferences
		}
		uname := pref.Username
		if uname == "" {
			writeError(w, r, 400, "username not configured")
			return
		}
		if taskLocked() {
			writeError(w, r, 409, locales.Get("errors.taskRunning", nil))
			return
		}
		p := newProgress(100, "fetch_user", locales.Get("progress.fetchUserData", nil))
		p.SetPlan(splitPhaseRanges(0, 100, locales.Get("progress.fetchUserInfo", nil), locales.Get("progress.fetchUserAvatar", nil), locales.Get("progress.fetchUserCollections", nil)))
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
			p.SendPhaseStep(0, 1, "")
			if err := fetch.UserInfo(uname, taskBg, dd); err != nil {
				if isCanceled(err) {
					return
				}
				log.Warn("user info fetch failed", "user", uname, "err", err)
				p.SetError(locales.Get("progress.fetchUserInfoFailed", nil))
				p.SendPhaseStep(1, 1, locales.Get("progress.failed", nil))
			} else {
				p.SendPhaseStep(1, 1, "")
			}
			if taskCanceled(p) {
				return
			}

			p.BeginPhase(2)
			p.SendPhaseStep(0, 1, "")
			if err := fetch.UserAvatar(uname, taskBg, dd); err != nil {
				if isCanceled(err) {
					return
				}
				log.Warn("user avatar fetch failed", "user", uname, "err", err)
				p.SetError(locales.Get("progress.fetchUserAvatarFailed", nil))
				p.SendPhaseStep(1, 1, locales.Get("progress.failed", nil))
			} else {
				p.SendPhaseStep(1, 1, "")
			}
			if taskCanceled(p) {
				return
			}

			p.BeginPhase(3)
			p.SendPhaseStep(0, 1, "")
			if err := fetch.UserCollections(uname, taskBg, dd); err != nil {
				if isCanceled(err) {
					return
				}
				log.Warn("user collections fetch failed", "user", uname, "err", err)
				p.SetError(locales.Get("progress.fetchCollectionsFailed", nil))
				p.SendPhaseStep(1, 1, locales.Get("progress.failed", nil))
			} else {
				p.SendPhaseStep(1, 1, "")
			}
		}()
		writeJSON(w, map[string]any{"status": "fetching", "username": uname, "task_id": p.ID})
	}
}

func handleFetchSubject(cfg *config.Config, bg *bangumi.Client, dd, imgDir string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			ID  int   `json:"id"`
			IDs []int `json:"ids"`
		}
		limitBody(w, r)
		if !decodeJSON(w, r, &req) {
			return
		}
		ids := req.IDs
		if req.ID != 0 {
			ids = []int{req.ID}
		}
		serveFetchRequest(w, r, cfg, bg, dd, imgDir, fetchRequest{
			Source: fetchSourceIDs,
			IDs:    ids,
			JSON:   fetchJSONOverwrite,
			Images: fetchImagesFill,
		})
	}
}

func handleFetchUpdate(cfg *config.Config, bg *bangumi.Client, dd, imgDir string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		serveFetchRequest(w, r, cfg, bg, dd, imgDir, fetchRequest{
			Source: fetchSourceTrackerNew,
			JSON:   fetchJSONFill,
			Images: fetchImagesFill,
		})
	}
}

func handleFetchIndex(dd string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if taskLocked() {
			writeError(w, r, 409, locales.Get("errors.taskRunning", nil))
			return
		}
		p := newProgress(100, "rebuild_index", locales.Get("progress.rebuildIndex", nil))
		p.SetPlan([]phaseSpec{
			{Name: locales.Get("events.scanSubjects", nil), Start: 0, End: 40},
			{Name: locales.Get("events.scanCharacters", nil), Start: 40, End: 55},
			{Name: locales.Get("events.scanPersons", nil), Start: 55, End: 70},
			{Name: locales.Get("progress.saveTagsNames", nil), Start: 70, End: 80},
			{Name: locales.Get("events.rebuildImageIndex", nil), Start: 80, End: 100},
		})
		go func() {
			defer p.Finish()
			defer func() {
				if r := recover(); r != nil {
					log.Error("goroutine panic", "panic", r)
					events.Bus.Error(locales.Get("events.taskPanic", map[string]any{"detail": r}))
				}
			}()
			buildIndexesPhased(dd, p)
		}()
		writeJSON(w, map[string]any{"status": "rebuilding", "task_id": p.ID})
	}
}

func handleFetchGap(cfg *config.Config, bg *bangumi.Client, dd, imgDir string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		serveFetchRequest(w, r, cfg, bg, dd, imgDir, fetchRequest{
			Source: fetchSourceLocal,
			JSON:   fetchJSONFill,
			Images: fetchImagesFill,
		})
	}
}

func handleFetchMeta(cfg *config.Config, bg *bangumi.Client, dd string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		serveFetchRequest(w, r, cfg, bg, dd, filepath.Join(dd, "images"), fetchRequest{
			Source: fetchSourceTrackerAll,
			JSON:   fetchJSONOverwrite,
			Images: fetchImagesNone,
		})
	}
}

func collectAllSubjectIDs(dd string) []int {
	list, _ := index.LoadCached[[]store.SubjectSummary](store.IndexFile(dd, "subjects.json"))
	ids := make([]int, len(list))
	for i, e := range list {
		ids[i] = e.ID
	}
	return ids
}
