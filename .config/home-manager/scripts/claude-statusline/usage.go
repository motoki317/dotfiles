package main

import (
	"sync"
	"time"
)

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

// The sources run in parallel, so the wait is the longest fetch timeout, not their sum.
func fetchUsage(sources []usageSource) (map[string]sourceUsage, bool) {
	report := make(map[string]sourceUsage, len(sources))
	var mu sync.Mutex
	var wg sync.WaitGroup
	wg.Add(len(sources))
	for _, source := range sources {
		go func() {
			defer wg.Done()
			usage := freshUsage(source)
			mu.Lock()
			report[source.name] = usage
			mu.Unlock()
		}()
	}
	wg.Wait()
	for _, usage := range report {
		if usage.Error == "" {
			return report, true
		}
	}
	return report, false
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
