package server

import (
	"encoding/json"
	"net/http"
	"os"
	"sync"
	"time"

	"github.com/vanadiry/seshat/core/config"
	"github.com/vanadiry/seshat/core/index"
	"github.com/vanadiry/seshat/core/log"
	"github.com/vanadiry/seshat/core/store"
)

type statsTracker struct {
	Name  string `json:"name"`
	Count int    `json:"count"`
}

type legacyStatsImages struct {
	Total      int               `json:"total"`
	BySize     index.StatsBySize `json:"by_size"`
	Subjects   int               `json:"subjects"`
	Characters int               `json:"characters"`
	Persons    int               `json:"persons"`
	UniqueSubj int               `json:"unique_subjects"`
	UniqueChar int               `json:"unique_characters"`
	UniquePers int               `json:"unique_persons"`
}

type legacyStatsEntries struct {
	Subjects   int `json:"subjects"`
	Characters int `json:"characters"`
	Persons    int `json:"persons"`
}

type statsReport struct {
	Version        int                `json:"version"`
	GeneratedAt    string             `json:"generated_at"`
	Subjects       index.StatsDomain  `json:"subjects"`
	Characters     index.StatsDomain  `json:"characters"`
	Persons        index.StatsDomain  `json:"persons"`
	Trackers       []statsTracker     `json:"trackers"`
	TrackerTotal   int                `json:"tracker_total"`
	EloScores      int                `json:"elo_scores"`
	EloComparisons int                `json:"elo_comparisons"`
	Images         legacyStatsImages  `json:"images"`
	DataEntries    legacyStatsEntries `json:"data_entries"`
}

var statsMu sync.Mutex

func statsReportPath(dd string) string {
	return store.IndexFile(dd, "stats.json")
}

func collectTrackerStats() ([]statsTracker, int) {
	infos := loadTrackerInfos(&config.Config{})
	out := make([]statsTracker, 0, len(infos))
	total := 0
	for _, info := range infos {
		out = append(out, statsTracker{Name: info.Name, Count: info.Count})
		total += info.Count
	}
	return out, total
}

func collectELOStats() (int, int) {
	return len(loadEloData().Subjects), len(loadELOHistory())
}

func legacyStatsFromContent(c index.ContentStats) (legacyStatsImages, legacyStatsEntries) {
	var img legacyStatsImages
	add := func(d index.StatsDomain) {
		img.Total += d.Images.Files
		img.BySize.Large += d.Images.BySize.Large
		img.BySize.Grid += d.Images.BySize.Grid
		img.BySize.Small += d.Images.BySize.Small
	}
	add(c.Subjects)
	add(c.Characters)
	add(c.Persons)
	img.Subjects = c.Subjects.Images.Files
	img.Characters = c.Characters.Images.Files
	img.Persons = c.Persons.Images.Files
	img.UniqueSubj = c.Subjects.Images.IDs
	img.UniqueChar = c.Characters.Images.IDs
	img.UniquePers = c.Persons.Images.IDs
	entries := legacyStatsEntries{
		Subjects:   c.Subjects.Count,
		Characters: c.Characters.Count,
		Persons:    c.Persons.Count,
	}
	return img, entries
}

func collectStatsReport(dd string) statsReport {
	content := index.BuildContentStats(dd)
	trackers, trackerTotal := collectTrackerStats()
	eloScores, eloComparisons := collectELOStats()
	images, entries := legacyStatsFromContent(content)
	return statsReport{
		Version:        content.Version,
		GeneratedAt:    content.GeneratedAt,
		Subjects:       content.Subjects,
		Characters:     content.Characters,
		Persons:        content.Persons,
		Trackers:       trackers,
		TrackerTotal:   trackerTotal,
		EloScores:      eloScores,
		EloComparisons: eloComparisons,
		Images:         images,
		DataEntries:    entries,
	}
}

func writeStatsReportLocked(dd string, report statsReport) {
	data, err := json.MarshalIndent(report, "", "  ")
	if err != nil {
		log.Error("stats report marshal", "err", err)
		return
	}
	data = append(data, '\n')
	if err := store.WriteAtomic(statsReportPath(dd), data, 0o644); err != nil {
		log.Error("stats report write", "err", err)
	}
}

func buildStatsReport(dd string) {
	report := collectStatsReport(dd)
	statsMu.Lock()
	defer statsMu.Unlock()
	writeStatsReportLocked(dd, report)
}

func patchStatsReport(dd string, fn func(*statsReport)) {
	if dd == "" {
		return
	}
	statsMu.Lock()
	defer statsMu.Unlock()
	path := statsReportPath(dd)
	data, err := os.ReadFile(path)
	var report statsReport
	if err == nil && json.Unmarshal(data, &report) == nil {
		fn(&report)
		report.GeneratedAt = time.Now().Format(time.RFC3339)
		writeStatsReportLocked(dd, report)
		return
	}
	report = collectStatsReport(dd)
	writeStatsReportLocked(dd, report)
}

func updateStatsTrackers(dd string) {
	patchStatsReport(dd, func(r *statsReport) {
		r.Trackers, r.TrackerTotal = collectTrackerStats()
	})
}

func updateStatsELO(dd string) {
	patchStatsReport(dd, func(r *statsReport) {
		r.EloScores, r.EloComparisons = collectELOStats()
	})
}

func handleStats(dd string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		path := statsReportPath(dd)
		data, err := os.ReadFile(path)
		if err != nil || !json.Valid(data) {
			buildStatsReport(dd)
			data, err = os.ReadFile(path)
		}
		if err != nil {
			writeJSON(w, collectStatsReport(dd))
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		if _, err := w.Write(data); err != nil {
			log.Error("stats report write response", "err", err)
		}
	}
}
