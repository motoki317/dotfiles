package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"time"
)

const (
	claudeUsageFetchTimeout  = 15 * time.Second
	claudeUsageResponseLimit = 1 << 20
)

var claudeSource = usageSource{
	name: "claude", label: "",
	file: "claude-usage.json", bin: "claude", fetch: fetchClaudeUsage,
	// The endpoint allows about one request in two minutes and answers the others with
	// HTTP 429.
	interval: 300,
}

func fetchClaudeUsage() ([]Window, error) {
	token, expired := claudeAccessToken()
	if expired {
		if err := renewClaudeLogin(); err != nil {
			return nil, err
		}
		token, expired = claudeAccessToken()
		if expired {
			return nil, errors.New("Claude Code OAuth token still expired after renewal")
		}
	}
	if token == "" {
		return nil, errors.New("no Claude Code OAuth token")
	}
	ctx, cancel := context.WithTimeout(context.Background(), claudeUsageFetchTimeout)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "https://api.anthropic.com/api/oauth/usage", nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("User-Agent", "claude-statusline")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("usage API: HTTP %s", resp.Status)
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, claudeUsageResponseLimit+1))
	if err != nil {
		return nil, err
	}
	if len(data) > claudeUsageResponseLimit {
		return nil, errors.New("usage API: response too large")
	}
	return parseClaudeUsage(data), nil
}

func renewClaudeLogin() error {
	home, err := os.UserHomeDir()
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "claude", "-p", "--no-session-persistence", "/usage")
	// With -p, Claude Code runs the hooks of its folder's project without asking for trust.
	cmd.Dir = home
	// Each of these makes Claude Code ignore the saved login.
	cmd.Env = slices.DeleteFunc(os.Environ(), func(entry string) bool {
		name, _, _ := strings.Cut(entry, "=")
		return slices.Contains([]string{"CLAUDE_CODE_OAUTH_TOKEN", "ANTHROPIC_API_KEY", "ANTHROPIC_AUTH_TOKEN"}, name)
	})
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("Claude Code login renewal: %w", err)
	}
	return nil
}

func claudeAccessToken() (token string, expired bool) {
	var data []byte
	var err error
	if runtime.GOOS == "darwin" {
		ctx, cancel := context.WithTimeout(context.Background(), claudeUsageFetchTimeout)
		defer cancel()
		data, err = exec.CommandContext(ctx, "security", "find-generic-password", "-s", "Claude Code-credentials", "-w").Output()
	} else {
		home, homeErr := os.UserHomeDir()
		if homeErr != nil {
			return "", false
		}
		data, err = os.ReadFile(filepath.Join(home, ".claude", ".credentials.json"))
	}
	if err != nil {
		return "", false
	}
	var credentials struct {
		ClaudeAIOAuth struct {
			AccessToken string `json:"accessToken"`
			ExpiresAt   *int64 `json:"expiresAt"`
		} `json:"claudeAiOauth"`
	}
	if json.Unmarshal(data, &credentials) != nil {
		return "", false
	}
	login := credentials.ClaudeAIOAuth
	return strings.TrimSpace(login.AccessToken), login.ExpiresAt != nil && *login.ExpiresAt <= time.Now().UnixMilli()
}

func parseClaudeUsage(data []byte) []Window {
	var usage map[string]json.RawMessage
	if json.Unmarshal(data, &usage) != nil {
		return nil
	}
	var windows []Window
	for _, length := range claudeWindowLengths {
		data, ok := usage[length.key]
		if !ok {
			continue
		}
		var w struct {
			Utilization *float64 `json:"utilization"`
			ResetsAt    string   `json:"resets_at"`
		}
		if json.Unmarshal(data, &w) != nil {
			return nil
		}
		if w.Utilization == nil {
			continue
		}
		window := Window{Minutes: length.minutes, Used: *w.Utilization}
		if reset, err := time.Parse(time.RFC3339, w.ResetsAt); err == nil {
			unix := reset.Unix()
			window.ResetsAt = &unix
		}
		windows = append(windows, window)
	}
	return windows
}
