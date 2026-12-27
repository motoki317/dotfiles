package main

import (
	"slices"
	"sync"
	"time"
)

// After a failed fetch, Error stands beside the cached Windows, whose AgeSeconds keeps a
// caller from taking them for current usage.
type sourceUsage struct {
	Windows    []usageWindow `json:"windows,omitempty"`
	AgeSeconds *int64        `json:"age_seconds,omitempty"`
	Error      string        `json:"error,omitempty"`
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
			usage := source.usage(time.Now().Unix())
			mu.Lock()
			report[source.name] = usage
			mu.Unlock()
		}()
	}
	wg.Wait()
	for _, usage := range report {
		if len(usage.Windows) > 0 {
			return report, true
		}
	}
	return report, false
}

func (s usageSource) usage(now int64) sourceUsage {
	var u sourceUsage
	cache := s.read()
	if s.stale(cache, now) {
		windows, err := s.refresh()
		if err != nil {
			u.Error = err.Error()
			// The status line may have refreshed the cache during the fetch.
			cache = s.read()
			cache.Windows = slices.DeleteFunc(cache.Windows, func(w Window) bool { return w.reset(now) })
		} else {
			cache = cacheFile{FetchedAt: now, Windows: windows}
		}
	}
	if len(cache.Windows) == 0 {
		return u
	}
	age := now - cache.FetchedAt
	u.AgeSeconds = &age
	for _, w := range cache.Windows {
		uw := usageWindow{WindowMinutes: w.Minutes, UsedPercent: w.Used}
		if w.ResetsAt != nil {
			uw.ResetsAt = time.Unix(*w.ResetsAt, 0).UTC().Format(time.RFC3339)
		}
		u.Windows = append(u.Windows, uw)
	}
	return u
}
