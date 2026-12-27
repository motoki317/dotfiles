package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"syscall"
	"time"
)

type cacheFile struct {
	FetchedAt int64    `json:"fetched_at"`
	Windows   []Window `json:"windows"`
}

var usageSources = []usageSource{claudeSource, codexSource, geminiSource}

type usageSource struct {
	name  string
	label string
	file  string
	bin   string
	// An interval below statusLine.refreshInterval (60 s in settings.json) makes each idle
	// rerun refresh the cache; a costly fetch may take a longer one and show older usage.
	interval int64
	fetch    func() ([]Window, error)
}

func (s usageSource) refreshArg() string {
	return "--refresh-" + s.name
}

func (s usageSource) current(now int64) []Window {
	cache := s.read()
	if s.stale(cache, now) {
		s.spawn(now)
	}
	return cache.Windows
}

func (s usageSource) stale(c cacheFile, now int64) bool {
	age := now - c.FetchedAt
	reset := func(w Window) bool { return w.reset(now) }
	return age < 0 || age > s.interval || slices.ContainsFunc(c.Windows, reset)
}

func cachePath(file string) string {
	dir, err := os.UserCacheDir()
	if err != nil {
		return ""
	}
	return filepath.Join(dir, "claude-statusline", file)
}

func (s usageSource) cachePath() string {
	return cachePath(s.file)
}

func (s usageSource) lockPath() string {
	if p := s.cachePath(); p != "" {
		return p + ".lock"
	}
	return ""
}

func (s usageSource) read() cacheFile {
	p := s.cachePath()
	if p == "" {
		return cacheFile{}
	}
	data, err := os.ReadFile(p)
	if err != nil {
		return cacheFile{}
	}
	var c cacheFile
	if json.Unmarshal(data, &c) != nil {
		return cacheFile{}
	}
	return c
}

func (s usageSource) write(c *cacheFile) error {
	data, err := json.Marshal(c)
	if err != nil {
		return err
	}
	return writeCache(s.cachePath(), data)
}

func writeCache(p string, data []byte) error {
	if p == "" {
		return fmt.Errorf("no user cache dir")
	}
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		return err
	}
	tmp := p + ".tmp"
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, p)
}

// The lock file's mtime records every refresh attempt, so a failing fetch retries
// once per interval instead of on every render. It does not exclude a concurrent
// render, which at worst starts one extra fetch.
func (s usageSource) spawn(now int64) {
	lock := s.lockPath()
	if lock == "" {
		return
	}
	if st, err := os.Stat(lock); err == nil && now-st.ModTime().Unix() < s.interval {
		return
	}
	if _, err := exec.LookPath(s.bin); err != nil {
		return
	}
	if os.MkdirAll(filepath.Dir(lock), 0o755) != nil {
		return
	}
	if os.WriteFile(lock, []byte(strconv.FormatInt(now, 10)), 0o644) != nil {
		return
	}
	if cmd, err := spawnDetached(s.refreshArg()); err == nil {
		_ = cmd.Process.Release()
	}
}

// Setsid moves the refresh out of the render's session and process group, so a
// signal that cancels the render does not reach it.
func spawnDetached(args ...string) (*exec.Cmd, error) {
	self, err := os.Executable()
	if err != nil {
		return nil, err
	}
	cmd := exec.Command(self, args...)
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	if err := cmd.Start(); err != nil {
		return nil, err
	}
	return cmd, nil
}

// An empty response keeps the cached windows, which are still the best estimate.
func (s usageSource) refresh() ([]Window, error) {
	windows, err := s.fetch()
	if err != nil {
		return nil, err
	}
	if len(windows) == 0 {
		return nil, errors.New("response has no usage windows")
	}
	_ = s.write(&cacheFile{FetchedAt: time.Now().Unix(), Windows: windows})
	return windows, nil
}
