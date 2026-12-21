package server

import (
	"net/http"

	"github.com/vanadiry/seshat/core/config"
	"github.com/vanadiry/seshat/core/events"
	"github.com/vanadiry/seshat/core/log"
	"github.com/vanadiry/seshat/core/orphans"
	"github.com/vanadiry/seshat/locales"
)

func handleOrphansPreview(cfg *config.Config) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if taskLocked() {
			writeError(w, r, http.StatusConflict, locales.Get("errors.taskRunning", nil))
			return
		}
		plan, err := orphans.BuildPlan(cfg.TrackerDir(), cfg.DataDir())
		if err != nil {
			writeError(w, r, http.StatusBadRequest, err.Error())
			return
		}
		writeJSON(w, plan.Stats)
	}
}

func handleOrphansClean(cfg *config.Config) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if taskLocked() {
			writeError(w, r, http.StatusConflict, locales.Get("errors.taskRunning", nil))
			return
		}
		if !bundleMu.TryLock() {
			writeError(w, r, http.StatusConflict, locales.Get("errors.bundleBusy", nil))
			return
		}
		plan, err := orphans.BuildPlan(cfg.TrackerDir(), cfg.DataDir())
		if err != nil {
			bundleMu.Unlock()
			writeError(w, r, http.StatusBadRequest, err.Error())
			return
		}
		p := newProgress(100, "orphans_clean", locales.Get("progress.cleanOrphans", nil))
		p.SetPlan(orphanCleanPhasePlan())
		go func() {
			defer bundleMu.Unlock()
			defer p.Finish()
			defer func() {
				if r := recover(); r != nil {
					log.Error("goroutine panic", "panic", r)
					events.Bus.Error(locales.Get("events.taskPanic", map[string]any{"detail": r}))
				}
			}()
			p.BeginPhase(1)
			if _, err := plan.Execute(func() bool { return taskCanceled(p) }, func(done, total int) {
				p.SendPhaseProgress(done, total, "")
			}); err != nil {
				log.Error("orphans cleanup failed", "err", err)
				p.SetError(err.Error())
			}
			if taskCanceled(p) {
				// 即使中止，也尽量让已删除部分后的索引保持一致
				buildIndexes(cfg.DataDir(), nil)
				return
			}
			p.BeginPhase(p.Phases)
			buildIndexes(cfg.DataDir(), p)
		}()
		writeJSON(w, map[string]any{"status": "cleaning", "task_id": p.ID})
	}
}

func orphanCleanPhasePlan() []phaseSpec {
	specs := splitPhaseRanges(0, 95, locales.Get("progress.cleanOrphans", nil))
	return append(specs, phaseSpec{Name: locales.Get("progress.rebuildIndex", nil), Start: 95, End: 100})
}
