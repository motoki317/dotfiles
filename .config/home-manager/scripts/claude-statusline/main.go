package main

import (
	"encoding/json"
	"fmt"
	"os"
	"time"
)

type Payload struct {
	Model struct {
		DisplayName string `json:"display_name"`
	} `json:"model"`
	ContextWindow *ContextWindow `json:"context_window"`
	RateLimits    map[string]struct {
		Used     *float64 `json:"used_percentage"`
		ResetsAt *int64   `json:"resets_at"`
	} `json:"rate_limits"`
	SessionID string `json:"session_id"`
}

func main() {
	if len(os.Args) > 1 {
		for _, source := range usageSources {
			if os.Args[1] == source.refreshArg() {
				source.refresh()
				return
			}
		}
		switch os.Args[1] {
		case "--usage":
			report, ok := fetchUsage(usageSources)
			_ = json.NewEncoder(os.Stdout).Encode(report)
			if !ok {
				os.Exit(1)
			}
			return
		case "--refresh-cost":
			if len(os.Args) == 3 {
				refreshCost(os.Args[2])
			}
			return
		}
	}

	var p Payload
	// encoding/json keeps filling the other fields after a type error, so a malformed
	// field drops only its own segment.
	_ = json.NewDecoder(os.Stdin).Decode(&p)
	now := time.Now().Unix()
	windows := make(map[string][]Window, len(usageSources))
	for _, source := range usageSources {
		windows[source.name] = source.current(now)
	}
	if len(windows[claudeSource.name]) == 0 {
		windows[claudeSource.name] = p.claudeWindows()
	}
	cost := sessionCost(p.SessionID)
	fmt.Println(render(p, windows, cost, now, termWidth()))
}
