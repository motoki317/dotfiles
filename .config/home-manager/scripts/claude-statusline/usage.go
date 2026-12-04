package main

import (
	"sync"
	"time"
)

type usageReport struct {
	Claude sourceUsage `json:"claude"`
	Codex  sourceUsage `json:"codex"`
}

// Each source is an object in both outcomes, so a caller reads .windows or .error
// without checking the JSON type.
type sourceUsage struct {
	Windows []usageWindow `json:"windows,omitempty"`
	Error   string        `json:"error,omitempty"`
}

type usageWindow struct {
	WindowMinutes int     `json:"window_minutes"`
	UsedPercent   float64 `json:"used_percent"`
	ResetsAt      string  `json:"resets_at,omitempty"`
}

// The sources run in parallel, so the wait is the slower fetch timeout, not the sum.
func fetchUsage(claude, codex usageSource) (report usageReport, ok bool) {
	var wg sync.WaitGroup
	wg.Add(2)
	go func() { defer wg.Done(); report.Claude = freshUsage(claude) }()
	go func() { defer wg.Done(); report.Codex = freshUsage(codex) }()
	wg.Wait()
	return report, report.Claude.Error == "" || report.Codex.Error == ""
}

func freshUsage(s usageSource) sourceUsage {
	windows, err := s.refresh()
	if err != nil {
		return sourceUsage{Error: err.Error()}
	}
	var u sourceUsage
	for _, w := range windows {
		uw := usageWindow{WindowMinutes: w.Minutes, UsedPercent: w.Used}
		if w.ResetsAt != nil {
			uw.ResetsAt = time.Unix(*w.ResetsAt, 0).UTC().Format(time.RFC3339)
		}
		u.Windows = append(u.Windows, uw)
	}
	return u
}
