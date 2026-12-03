package main

import "time"

type usageReport struct {
	Claude sourceUsage `json:"claude"`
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

func fetchUsage(claude usageSource) (report usageReport, ok bool) {
	report.Claude = freshUsage(claude)
	return report, report.Claude.Error == ""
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
