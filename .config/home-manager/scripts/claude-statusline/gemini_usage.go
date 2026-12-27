package main

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"os/exec"
	"slices"
	"strings"
	"time"
)

var geminiSource = usageSource{
	name: "gemini", label: "Gemini ",
	file: "gemini-usage.json", bin: geminiBin, fetch: fetchGeminiUsage,
	// Each agy fetch takes 3.5-5.5 s and about 240 MB of memory, so a five-minute-old
	// reading is worth the saved fetches, even for the five-hour quota.
	interval: 300,
}

const (
	geminiBin          = "agy"
	geminiFetchTimeout = 15 * time.Second
)

// agy names each window instead of stating its length.
var geminiWindowLengths = map[string]int{"5h": 300, "weekly": 10080}

func fetchGeminiUsage() ([]Window, error) {
	ctx, cancel := context.WithTimeout(context.Background(), geminiFetchTimeout)
	defer cancel()
	return geminiUsage(ctx)
}

func geminiUsage(ctx context.Context) ([]Window, error) {
	// Without --log-file, each refresh leaves a log that agy does not prune.
	data, err := exec.CommandContext(ctx, geminiBin, "--log-file", os.DevNull, "usage", "--json").Output()
	if err != nil {
		if exit, ok := err.(*exec.ExitError); ok {
			if message := strings.TrimSpace(string(exit.Stderr)); message != "" {
				return nil, fmt.Errorf("agy usage: %w: %s", err, message)
			}
		}
		return nil, err
	}
	return parseGeminiUsage(data), nil
}

func parseGeminiUsage(data []byte) []Window {
	var usage struct {
		Command struct {
			Data struct {
				Groups []struct {
					Name    string `json:"name"`
					Buckets []struct {
						Window            string   `json:"window"`
						RemainingFraction *float64 `json:"remaining_fraction"`
						ResetTime         string   `json:"reset_time"`
					} `json:"buckets"`
				} `json:"groups"`
			} `json:"data"`
		} `json:"command"`
	}
	if json.Unmarshal(data, &usage) != nil {
		return nil
	}
	var windows []Window
	for _, group := range usage.Command.Data.Groups {
		// The group is labeled Gemini, so another model group's quota must not appear under it.
		if !strings.HasPrefix(group.Name, "Gemini") {
			continue
		}
		for _, bucket := range group.Buckets {
			minutes, ok := geminiWindowLengths[bucket.Window]
			if !ok || bucket.RemainingFraction == nil {
				continue
			}
			used := 100 * (1 - *bucket.RemainingFraction)
			// Float noise must not turn 45% into 44% when rlSegment truncates it.
			window := Window{Minutes: minutes, Used: math.Round(used*100) / 100}
			if reset, err := time.Parse(time.RFC3339, bucket.ResetTime); err == nil {
				unix := reset.Unix()
				window.ResetsAt = &unix
			}
			windows = append(windows, window)
		}
	}
	// agy lists the weekly quota first, but the other providers' segments start with the shortest.
	slices.SortFunc(windows, func(a, b Window) int { return a.Minutes - b.Minutes })
	return windows
}
