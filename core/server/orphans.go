package server

import (
	"context"
	"errors"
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
		plan, err := orphans.BuildPlanContext(r.Context(), cfg.TrackerDir(), cfg.DataDir())
		if err != nil {
			if r.Context().Err() != nil {
				return
			}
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
		p := newProgress(100, "orphans_clean", locales.Get("progress.cleanOrphans", nil))
		p.SetPlan(orphanCleanPhasePlan())
		go func() {
			defer bundleMu.Unlock()
			defer p.Close()
			defer func() {
				if r := recover(); r != nil {
					log.Error("goroutine panic", "panic", r)
					events.Bus.Error(locales.Get("events.taskPanic", map[string]any{"detail": r}))
					p.Send("error", 0, 0, locales.Get("events.taskPanic", map[string]any{"detail": r}))
				}
			}()
			p.BeginPhase(1)
			p.SendPhaseProgress(0, 1, "")
			plan, err := orphans.BuildPlanContext(p.Context(), cfg.TrackerDir(), cfg.DataDir())
			if err != nil {
				if taskCanceled(p) || errors.Is(err, context.Canceled) {
					p.Finish()
					return
				}
				log.Warn("orphans scan failed", "err", err)
				p.Send("error", 0, 0, err.Error())
				return
			}
			p.SendPhaseProgress(1, 1, "")
			if taskCanceled(p) {
				p.Finish()
				return
			}
			p.BeginPhase(2)
			if _, err := plan.Execute(func() bool { return taskCanceled(p) }, func(done, total int) {
				p.SendPhaseProgress(done, total, "")
			}); err != nil {
				log.Error("orphans cleanup failed", "err", err)
				p.SetError(err.Error())
			}
			if taskCanceled(p) {
				// 即使中止，也尽量让已删除部分后的索引保持一致
				buildIndexes(cfg.DataDir(), nil)
				p.Finish()
				return
			}
			p.BeginPhase(p.Phases)
			buildIndexes(cfg.DataDir(), p)
			p.Finish()
		}()
		writeJSON(w, map[string]any{"status": "cleaning", "task_id": p.ID})
	}
}

func orphanCleanPhasePlan() []phaseSpec {
	return []phaseSpec{
		{Name: locales.Get("progress.scanOrphans", nil), Start: 0, End: 40},
		{Name: locales.Get("progress.cleanOrphans", nil), Start: 40, End: 90},
		{Name: locales.Get("progress.rebuildIndex", nil), Start: 90, End: 100},
	}
}
