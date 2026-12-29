package main

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"
)

func pi(i int64) *int64 { return &i }

func TestMain(m *testing.M) {
	if len(os.Args) > 1 && (strings.HasPrefix(os.Args[1], "--refresh-") || os.Args[1] == "--usage") {
		main()
		os.Exit(0)
	}
	trueColor = false
	os.Exit(m.Run())
}

func TestHumanize(t *testing.T) {
	cases := []struct {
		in   int64
		want string
	}{
		{0, "0"},
		{999, "999"},
		{1000, "1K"},
		{1234, "1.2K"},
		{12340, "12K"},
		{123400, "123K"},
		{178289, "178K"},
		{1000000, "1M"},
		{1230000, "1.2M"},
		{1260000, "1.3M"},
		{1500000, "1.5M"},
		{999600, "1M"},
		{1_200_000_000, "1.2B"},
	}
	for _, c := range cases {
		if got := humanize(c.in); got != c.want {
			t.Errorf("humanize(%d) = %q, want %q", c.in, got, c.want)
		}
	}
}

func TestSigFig(t *testing.T) {
	cases := []struct {
		v    float64
		n    int
		want string
	}{
		{2.73, 3, "2.73"},
		{12.34, 3, "12.3"},
		{127.4, 3, "127"},
		{0.05, 3, "0.05"},
		{2.7, 2, "2.7"},
		{12.34, 2, "12"},
		{178.9, 2, "179"},
		{1.0, 2, "1"},
	}
	for _, c := range cases {
		if got := sigFig(c.v, c.n); got != c.want {
			t.Errorf("sigFig(%v,%d) = %q, want %q", c.v, c.n, got, c.want)
		}
	}
}

func TestTrimZeros(t *testing.T) {
	cases := []struct {
		v     float64
		scale int
		want  string
	}{
		{1.0, 2, "1"},
		{2.50, 2, "2.5"},
		{178.2, 1, "178.2"},
		{1.25, 2, "1.25"},
	}
	for _, c := range cases {
		if got := trimZeros(c.v, c.scale); got != c.want {
			t.Errorf("trimZeros(%v,%d) = %q, want %q", c.v, c.scale, got, c.want)
		}
	}
}

func TestTcolor(t *testing.T) {
	cases := []struct {
		v      int64
		lo, hi int64
		want   string
	}{
		{0, 50, 80, cGreen},
		{49, 50, 80, cGreen},
		{50, 50, 80, cYellow},
		{79, 50, 80, cYellow},
		{80, 50, 80, cRed},
		{100, 50, 80, cRed},
	}
	for _, c := range cases {
		if got := tcolor(c.v, c.lo, c.hi); got != c.want {
			t.Errorf("tcolor(%d,%d,%d) = %q, want %q", c.v, c.lo, c.hi, got, c.want)
		}
	}
}

func TestSupportsTrueColor(t *testing.T) {
	cases := []struct {
		colorterm, termProgram string
		want                   bool
	}{
		{"truecolor", "", true},
		{"24bit", "", true},
		{"", "WarpTerminal", true},
		{"", "iTerm.app", true},
		{"", "", false},
		{"256color", "Apple_Terminal", false},
	}
	for _, c := range cases {
		env := func(k string) string {
			switch k {
			case "COLORTERM":
				return c.colorterm
			case "TERM_PROGRAM":
				return c.termProgram
			}
			return ""
		}
		if got := supportsTrueColor(env); got != c.want {
			t.Errorf("supportsTrueColor(CT=%q,TP=%q) = %v, want %v", c.colorterm, c.termProgram, got, c.want)
		}
	}
}

func TestVisWidth(t *testing.T) {
	cases := []struct {
		name string
		in   string
		want int
	}{
		{"plain ASCII", "hello", 5},
		{"colored text", cGreen + "green" + cReset, 5},
		{"supplementary PUA icon is 2 cells", glyphModel, 2},
		{"BMP PUA icon is 2 cells", glyphToken, 2},
		{"ambiguous arrows are 2 cells each", "↑↓", 4},
		{"glyph plus ASCII", glyphTimer + " 5h", 5},
		{"truecolor escape", "\x1b[38;2;12;34;56mcolor" + cReset, 5},
		{"unterminated escape", "\x1b[31", 4},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := visWidth(c.in); got != c.want {
				t.Errorf("visWidth(%q) = %d, want %d", c.in, got, c.want)
			}
		})
	}
}

func TestLayoutWrapsGlyphHeavyLine(t *testing.T) {
	segments := []string{
		glyphModel + " Opus 4.8",
		glyphToken + " 222K/1M",
		glyphCost + " $9.9 ↑6.9M/429K/78 ↓86K",
		glyphTimer + " ~5h, 52% 5d1h/7d",
		glyphTimer + " ChatGPT 18% 3h7m/5h",
	}
	const pane = 97
	if w := visWidth(strings.Join(segments, " | ")); w <= pane {
		t.Fatalf("joined width = %d, want > %d so the line must wrap", w, pane)
	}
	rows := strings.Split(layout(segments, pane), "\n")
	if len(rows) < 2 {
		t.Errorf("layout did not wrap: got %d row(s)", len(rows))
	}
	for _, row := range rows {
		if visWidth(row) > pane {
			t.Errorf("row %q has width %d, want <= %d", row, visWidth(row), pane)
		}
	}
}

func TestLayout(t *testing.T) {
	cases := []struct {
		name     string
		segments []string
		width    int
		want     string
		rowsFit  bool
	}{
		{"unknown width", []string{"one", "two"}, 0, "one | two", false},
		{"wide enough", []string{"one", "two"}, 9, "one | two", true},
		{"one over", []string{"one", "two"}, 8, "one\ntwo", true},
		{"wraps greedily", []string{"aa", "bb", "ccc"}, 8, "aa | bb\nccc", true},
		{"packs after wrap", []string{"aa", "bb", "ccc", "d"}, 8, "aa | bb\nccc | d", true},
		{"measures visible width", []string{cGreen + "aaa" + cReset, "bbb"}, 9, cGreen + "aaa" + cReset + " | bbb", true},
		{"over-wide segment", []string{"aa", "toolong", "b"}, 4, "aa\ntoolong\nb", false},
		{"empty", nil, 40, "", false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := layout(c.segments, c.width)
			if got != c.want {
				t.Errorf("layout(%q, %d) = %q, want %q", c.segments, c.width, got, c.want)
			}
			if c.rowsFit {
				for _, row := range strings.Split(got, "\n") {
					if visWidth(row) > c.width {
						t.Errorf("row %q has width %d, want <= %d", row, visWidth(row), c.width)
					}
				}
			}
		})
	}
}

func TestTermWidth(t *testing.T) {
	cases := []struct {
		name  string
		value string
		unset bool
		want  int
	}{
		{"unset", "", true, 0},
		{"positive", "94", false, 94},
		{"zero", "0", false, 0},
		{"non-numeric", "abc", false, 0},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Setenv("COLUMNS", c.value)
			if c.unset {
				if err := os.Unsetenv("COLUMNS"); err != nil {
					t.Fatal(err)
				}
			}
			if got := termWidth(); got != c.want {
				t.Errorf("termWidth() with COLUMNS=%q = %d, want %d", c.value, got, c.want)
			}
		})
	}
}

func TestGradient(t *testing.T) {
	const lo, hi = int64(0), int64(100)
	if got := gradient(lo, lo, hi); got != gradLow.escape() {
		t.Errorf("low end = %q, want green stop", got)
	}
	if got := gradient(50, lo, hi); got != gradMid.escape() {
		t.Errorf("midpoint = %q, want yellow stop", got)
	}
	if got := gradient(hi, lo, hi); got != gradHigh.escape() {
		t.Errorf("high end = %q, want red stop", got)
	}
	if gradient(-10, lo, hi) != gradLow.escape() {
		t.Error("below lo should clamp to the green stop")
	}
	if gradient(999, lo, hi) != gradHigh.escape() {
		t.Error("above hi should clamp to the red stop")
	}
	if !strings.HasPrefix(gradient(25, lo, hi), "\x1b[38;2;") {
		t.Errorf("expected a 24-bit escape, got %q", gradient(25, lo, hi))
	}
}

func TestTcolorTrueColor(t *testing.T) {
	trueColor = true
	defer func() { trueColor = false }()
	if got := tcolor(75, 50, 80); !strings.HasPrefix(got, "\x1b[38;2;") {
		t.Errorf("truecolor tcolor = %q, want a 24-bit escape", got)
	}
}

func TestFmtDur(t *testing.T) {
	cases := []struct {
		s    int64
		want string
	}{
		{-5, "0m"},
		{0, "0m"},
		{47 * 60, "47m"},
		{3*3600 + 28*60, "3h28m"},
		{3*86400 + 23*3600 + 28*60, "3d23h"},
		{1*86400 + 21*3600 + 24*60, "1d21h"},
		{1*86400 + 0*3600 + 24*60, "1d0h"},
	}
	for _, c := range cases {
		if got := fmtDur(c.s); got != c.want {
			t.Errorf("fmtDur(%d) = %q, want %q", c.s, got, c.want)
		}
	}
}

func TestWinLabel(t *testing.T) {
	cases := []struct {
		min  int
		want string
	}{
		{300, "5h"},
		{10080, "7d"},
		{60, "1h"},
		{1440, "1d"},
		{90, "90m"},
	}
	for _, c := range cases {
		if got := winLabel(c.min); got != c.want {
			t.Errorf("winLabel(%d) = %q, want %q", c.min, got, c.want)
		}
	}
}

func TestRlSegment(t *testing.T) {
	const now int64 = 1_000_000

	fresh := rlSegment(Window{Minutes: 300, Used: 28, ResetsAt: pi(now + 5000)}, now)
	want := cGreen + "28%" + cReset + " " + cYellow + "3h36m" + cReset + cGray + "/5h" + cReset
	if fresh != want {
		t.Errorf("fresh:\n got %q\nwant %q", fresh, want)
	}

	if got := rlSegment(Window{Minutes: 300, Used: 93, ResetsAt: pi(now - 1)}, now); got != cGray+"~5h"+cReset {
		t.Errorf("stale = %q, want %q", got, cGray+"~5h"+cReset)
	}

	if got := rlSegment(Window{Minutes: 300, Used: 28}, now); got != cGreen+"28%"+cReset+" "+cGray+"5h"+cReset {
		t.Errorf("no-resets = %q", got)
	}

	if got := rlSegment(Window{Minutes: 10080, Used: 15.9}, now); !strings.Contains(got, "15%") {
		t.Errorf("fractional pct: got %q, want it to contain 15%%", got)
	}
}

func TestModelName(t *testing.T) {
	cases := []struct {
		in   string
		want string
	}{
		{"Opus 4.8 (1M context)", "Opus 4.8"},
		{"Sonnet 4.5 (200K context)", "Sonnet 4.5"},
		{"Opus 4.8", "Opus 4.8"},
		{"Claude 3.5 Sonnet (New)", "Claude 3.5 Sonnet (New)"},
		{"", ""},
	}
	for _, c := range cases {
		if got := modelName(c.in); got != c.want {
			t.Errorf("modelName(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}

func TestRenderContextElidesPercent(t *testing.T) {
	c := &ContextWindow{
		TotalInputTokens:  178200,
		ContextWindowSize: 1_000_000,
	}
	got := renderContext(c)
	if strings.Contains(got, "%") {
		t.Errorf("context should elide the percentage, got %q", got)
	}
	if !strings.Contains(got, "178K") || !strings.Contains(got, "/1M") {
		t.Errorf("context = %q, want 178K/1M", got)
	}
}

func TestRenderContextPayload(t *testing.T) {
	cases := []struct {
		name, data, context string
	}{
		{"absent context", `{}`, ""},
		{"null context", `{"context_window":null}`, ""},
		{"before first response", `{"context_window":{"total_input_tokens":0,"context_window_size":200000}}`, cGreen + "0" + cReset + "/200K"},
		{"ignores current usage", `{"context_window":{"context_window_size":200000,"current_usage":{"input_tokens":1000,"cache_creation_input_tokens":2000,"cache_read_input_tokens":3000}}}`, cGreen + "0" + cReset + "/200K"},
		{"missing limit", `{"context_window":{"total_input_tokens":1000}}`, ""},
		{"zero limit", `{"context_window":{"total_input_tokens":1000,"context_window_size":0}}`, ""},
		{"negative limit", `{"context_window":{"total_input_tokens":1000,"context_window_size":-1}}`, ""},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			var p Payload
			if err := json.Unmarshal([]byte(c.data), &p); err != nil {
				t.Fatal(err)
			}
			p.Model.DisplayName = "Opus 4.8"
			want := glyphModel + " Opus 4.8"
			if c.context != "" {
				want += " | " + glyphToken + " " + c.context
			}
			if got := render(p, nil, nil, 1_000_000, 0); got != want {
				t.Errorf("render = %q, want %q", got, want)
			}
		})
	}
}

func TestRenderContextColor(t *testing.T) {
	cases := []struct {
		used, limit int64
		color       string
	}{
		{59999, 200000, cGreen},
		{60000, 200000, cYellow},
		{119999, 200000, cYellow},
		{120000, 200000, cRed},
		{299999, 1000000, cGreen},
		{300000, 1000000, cYellow},
		{600000, 1000000, cRed},
	}
	for _, c := range cases {
		context := &ContextWindow{TotalInputTokens: c.used, ContextWindowSize: c.limit}
		if got := renderContext(context); !strings.HasPrefix(got, c.color) {
			t.Errorf("context %d/%d = %q, want color %q", c.used, c.limit, got, c.color)
		}
	}
}

func TestRenderFull(t *testing.T) {
	const now int64 = 1_000_000
	var p Payload
	p.Model.DisplayName = "Opus 4.8"
	p.ContextWindow = &ContextWindow{
		TotalInputTokens:  178200,
		ContextWindowSize: 1_000_000,
	}

	codex := []Window{
		{Minutes: 300, Used: 94, ResetsAt: pi(now + 3000)},
		{Minutes: 10080, Used: 16, ResetsAt: pi(now + 500000)},
	}

	got := render(p, map[string][]Window{"codex": codex}, nil, now, 0)
	for _, want := range []string{glyphModel + " Opus 4.8", " | " + glyphToken + " ", "178K", "/1M", glyphTimer + " ChatGPT", "94%", "16%"} {
		if !strings.Contains(got, want) {
			t.Errorf("render missing %q in:\n%s", want, got)
		}
	}
}

func TestRenderCodexAbsent(t *testing.T) {
	var p Payload
	p.Model.DisplayName = "Opus 4.8"
	got := render(p, nil, nil, 1_000_000, 0)
	if strings.Contains(got, "ChatGPT") {
		t.Errorf("no Codex data should render no ChatGPT group, got %q", got)
	}
}

func TestParseCost(t *testing.T) {
	data := []byte(`{"session":{
		"tokens":{"uncached_input":7817,"output":40734,"cache_write":78295,"cache_read":1770917},
		"cost":{"usd":2.7258,"complete":true,"estimated":false,"missing_pricing":[]}
	}}`)
	ci := parseCost(data)
	if ci == nil {
		t.Fatal("expected a session summary")
	}
	if ci.USD != 2.7258 || ci.Input != 7817 || ci.Output != 40734 ||
		ci.CacheCreation != 78295 || ci.CacheRead != 1770917 || !ci.Complete {
		t.Errorf("parsed = %+v", ci)
	}
	if parseCost([]byte(`{"error":{"code":"not_found","message":"session not found"}}`)) != nil {
		t.Error("not-found response should be nil")
	}
	if parseCost([]byte("not json")) != nil {
		t.Error("malformed input should be nil")
	}
}

// sleepPath resolves sleep before fakeCommand narrows PATH. The Nix build sandbox has no
// /bin/sleep, and a fake that cannot sleep exits at once.
func sleepPath(t *testing.T) string {
	t.Helper()
	p, err := exec.LookPath("sleep")
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func fakeCommand(t *testing.T, name, script string) string {
	t.Helper()
	t.Setenv("HOME", t.TempDir())
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	dir := t.TempDir()
	t.Setenv("PATH", dir)
	bin := filepath.Join(dir, name)
	if err := os.WriteFile(bin, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	return bin
}

func TestAgtlogCostCommand(t *testing.T) {
	fake := `#!/bin/sh
printf 'call\n' >> "$AGTLOG_TEST_ARGS"
printf '%s\n' "$@" >> "$AGTLOG_TEST_ARGS"
printf '%s\n' '{"session":{"tokens":{},"cost":{"usd":1.25,"complete":true}}}'
`
	bin := fakeCommand(t, "agtlog", fake)
	argsPath := filepath.Join(filepath.Dir(bin), "args")
	t.Setenv("AGTLOG_TEST_ARGS", argsPath)
	const sid = "00000000-0000-4000-8000-000000000001"
	p := costCacheBase(sid) + ".json"
	if err := writeCache(p, []byte(`{"session":{"cost":{"usd":0.5}}}`)); err != nil {
		t.Fatal(err)
	}
	if ci := sessionCost(""); ci != nil {
		t.Fatalf("cost without session ID = %+v, want nil", ci)
	}
	ci := sessionCost(sid)
	if ci == nil || ci.USD != 1.25 || !ci.Complete {
		t.Fatalf("session cost = %+v", ci)
	}
	args, err := os.ReadFile(argsPath)
	if err != nil {
		t.Fatal(err)
	}
	want := "call\nshow\nclaude:00000000-0000-4000-8000-000000000001\n--no-events\n--offline\n"
	if string(args) != want {
		t.Errorf("agtlog arguments = %q, want %q", args, want)
	}
	wantData := "{\"session\":{\"tokens\":{},\"cost\":{\"usd\":1.25,\"complete\":true}}}\n"
	if data, err := os.ReadFile(p); err != nil || string(data) != wantData {
		t.Errorf("stored raw output = %q, %v; want %q", data, err, wantData)
	}
}

func TestSessionCostSlowRefresh(t *testing.T) {
	fake := `#!/bin/sh
printf 'call\n' >> "$AGTLOG_TEST_ARGS"
` + sleepPath(t) + ` 3
printf '%s\n' '{"session":{"cost":{"usd":2.5,"complete":true}}}'
`
	bin := fakeCommand(t, "agtlog", fake)
	argsPath := filepath.Join(filepath.Dir(bin), "args")
	t.Setenv("AGTLOG_TEST_ARGS", argsPath)
	p := costCacheBase("slow") + ".json"
	if err := writeCache(p, []byte(`{"session":{"cost":{"usd":0.5,"complete":true}}}`)); err != nil {
		t.Fatal(err)
	}
	started := time.Now()
	ci := sessionCost("slow")
	if elapsed := time.Since(started); elapsed < costTimeout || elapsed > costTimeout+500*time.Millisecond {
		t.Errorf("slow render took %s, want about %s", elapsed, costTimeout)
	}
	if ci == nil || ci.USD != 0.5 {
		t.Fatalf("slow refresh returned %+v, want stored cost 0.5", ci)
	}
	deadline := time.Now().Add(5 * time.Second)
	for {
		data, _ := os.ReadFile(p)
		if cost := parseCost(data); cost != nil && cost.USD == 2.5 {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("background refresh did not replace stored cost: %q", data)
		}
		time.Sleep(10 * time.Millisecond)
	}
	if args, err := os.ReadFile(argsPath); err != nil || string(args) != "call\n" {
		t.Errorf("agtlog calls = %q, %v; want one call", args, err)
	}
}

func TestSessionCostLocked(t *testing.T) {
	for _, stored := range []string{"", "{", "{}", `{"session":{"cost":{"usd":0.5}}}`} {
		t.Run(stored, func(t *testing.T) {
			bin := fakeCommand(t, "agtlog", "#!/bin/sh\nprintf call > \"$AGTLOG_TEST_ARGS\"\nprintf '%s' '{\"session\":{\"cost\":{\"usd\":1.25}}}'\n")
			argsPath := filepath.Join(filepath.Dir(bin), "args")
			t.Setenv("AGTLOG_TEST_ARGS", argsPath)
			base := costCacheBase("locked")
			if err := os.MkdirAll(filepath.Dir(base), 0o755); err != nil {
				t.Fatal(err)
			}
			if stored != "" {
				if err := writeCache(base+".json", []byte(stored)); err != nil {
					t.Fatal(err)
				}
			}
			lock, err := os.OpenFile(base+".lock", os.O_CREATE|os.O_RDWR, 0o644)
			if err != nil {
				t.Fatal(err)
			}
			defer lock.Close()
			if err := syscall.Flock(int(lock.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
				t.Fatal(err)
			}
			refreshCost("locked")
			for i := 0; i < 5; i++ {
				started := time.Now()
				got := sessionCost("locked")
				if elapsed := time.Since(started); elapsed >= costTimeout/2 {
					t.Errorf("locked render took %s, want less than %s", elapsed, costTimeout/2)
				}
				if want := parseCost([]byte(stored)); !reflect.DeepEqual(got, want) {
					t.Errorf("locked cost = %+v, want %+v", got, want)
				}
			}
			if _, err := os.Stat(argsPath); !os.IsNotExist(err) {
				t.Fatalf("agtlog ran while lock held: %v", err)
			}
			if err := lock.Close(); err != nil {
				t.Fatal(err)
			}
			if ci := sessionCost("locked"); ci == nil || ci.USD != 1.25 {
				t.Errorf("cost after releasing lock = %+v, want 1.25", ci)
			}
		})
	}
}

func TestSessionCostRefreshFailures(t *testing.T) {
	for _, output := range []string{
		`printf '%s' '{"session":{"cost":{"usd":9}}}'; exit 3`,
		`printf '%s' '{'`,
		`printf '%s' '{}'`,
	} {
		t.Run(output, func(t *testing.T) {
			fakeCommand(t, "agtlog", "#!/bin/sh\n"+output+"\n")
			const stored = `{"session":{"cost":{"usd":0.5,"complete":true}}}`
			p := costCacheBase("failed") + ".json"
			if err := writeCache(p, []byte(stored)); err != nil {
				t.Fatal(err)
			}
			if ci := sessionCost("failed"); ci == nil || ci.USD != 0.5 {
				t.Errorf("failed refresh returned %+v, want stored cost 0.5", ci)
			}
			if data, err := os.ReadFile(p); err != nil || string(data) != stored {
				t.Errorf("failed refresh changed stored cost: %q, %v", data, err)
			}
		})
	}
}

func TestSessionCostUnsafeID(t *testing.T) {
	for _, sid := range []string{"", "../x", "a/b", ".", "a_b", "a.b", "a b", "é", "a\n", `a\b`} {
		t.Run(sid, func(t *testing.T) {
			bin := fakeCommand(t, "agtlog", "#!/bin/sh\nprintf call > \"$AGTLOG_TEST_ARGS\"\n")
			argsPath := filepath.Join(filepath.Dir(bin), "args")
			t.Setenv("AGTLOG_TEST_ARGS", argsPath)
			if ci := sessionCost(sid); ci != nil {
				t.Errorf("unsafe ID returned %+v", ci)
			}
			refreshCost(sid)
			cmd, err := spawnDetached("--refresh-cost", sid)
			if err != nil {
				t.Fatal(err)
			}
			if err := cmd.Wait(); err != nil {
				t.Fatal(err)
			}
			if _, err := os.Stat(argsPath); !os.IsNotExist(err) {
				t.Errorf("unsafe ID ran agtlog: %v", err)
			}
			if _, err := os.Stat(cachePath("")); !os.IsNotExist(err) {
				t.Errorf("unsafe ID created a cache file or directory: %v", err)
			}
		})
	}
}

func TestAgtlogCostTimeout(t *testing.T) {
	bin := fakeCommand(t, "agtlog", "#!/bin/sh\nexec "+sleepPath(t)+" 10\n")
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel()
	if data := agtlogCost(ctx, bin, "slow"); data != nil {
		t.Errorf("timeout returned %q, want nil", data)
	}
}

func TestRenderCost(t *testing.T) {
	if renderCost(nil) != "" {
		t.Error("nil cost should render empty")
	}
	got := renderCost(&costInfo{USD: 2.73, Complete: true, Input: 7817, CacheCreation: 78245, CacheRead: 1700000, Output: 40734})
	for _, want := range []string{glyphCost, "$2.73", "1.7M", "78K", "7.8K", "41K"} {
		if !strings.Contains(got, want) {
			t.Errorf("renderCost missing %q in %q", want, got)
		}
	}
	if strings.Index(got, "1.7M") > strings.Index(got, "7.8K") {
		t.Errorf("cache-read should precede input, got %q", got)
	}
	if !strings.Contains(got, cGreen) && !strings.Contains(got, cYellow) && !strings.Contains(got, cRed) {
		t.Errorf("expected colored numbers, got %q", got)
	}
}

func TestRenderCostUnpriced(t *testing.T) {
	got := renderCost(&costInfo{USD: 0, Input: 7, CacheCreation: 39800, CacheRead: 148136, Output: 22715})
	if !strings.Contains(got, "$?") {
		t.Errorf("unpriced session should render $?, got %q", got)
	}
	if strings.Contains(got, "$0") {
		t.Errorf("should not render a misleading $0, got %q", got)
	}
	if !strings.Contains(got, "148K") {
		t.Errorf("tokens should still render, got %q", got)
	}
}

func TestRenderCostCompleteZero(t *testing.T) {
	got := renderCost(&costInfo{Complete: true})
	if !strings.Contains(got, "$0") || strings.Contains(got, "$?") || strings.Contains(got, "!") {
		t.Errorf("complete zero cost should render $0, got %q", got)
	}
}

func TestRenderCostPartial(t *testing.T) {
	got := renderCost(&costInfo{USD: 2.73})
	want := "$2.73" + cReset + cGray + "!" + cReset
	if !strings.Contains(got, want) {
		t.Errorf("partial cost should render a gray ! after the total, got %q", got)
	}
	if strings.Contains(got, "$?") {
		t.Errorf("partial nonzero cost should render its known total, got %q", got)
	}
}

func TestRenderWithCost(t *testing.T) {
	var p Payload
	p.Model.DisplayName = "Opus 4.8"
	got := render(p, nil, &costInfo{USD: 1.17, Complete: true, Input: 1000, CacheCreation: 2000, CacheRead: 3000, Output: 500}, 1_000_000, 0)
	if !strings.Contains(got, "$1.17") {
		t.Errorf("render should include the cost segment, got %q", got)
	}
}

func TestRenderWraps(t *testing.T) {
	const now int64 = 1_000_000
	var p Payload
	p.Model.DisplayName = "Opus 4.8"
	p.ContextWindow = &ContextWindow{
		TotalInputTokens:  178200,
		ContextWindowSize: 1_000_000,
	}
	claude := []Window{
		{Minutes: 300, Used: 28, ResetsAt: pi(now + 5000)},
		{Minutes: 10080, Used: 15, ResetsAt: pi(now + 500000)},
	}
	codex := []Window{
		{Minutes: 300, Used: 94, ResetsAt: pi(now + 3000)},
		{Minutes: 10080, Used: 16, ResetsAt: pi(now + 500000)},
	}
	cost := &costInfo{USD: 1.17, Complete: true, Input: 1000, Output: 500}

	narrow := render(p, map[string][]Window{"claude": claude, "codex": codex}, cost, now, 40)
	if !strings.Contains(narrow, "\n") {
		t.Fatalf("width 40 should wrap, got %q", narrow)
	}
	for _, row := range strings.Split(narrow, "\n") {
		if visWidth(row) > 40 {
			t.Errorf("row %q has width %d, want <= 40", row, visWidth(row))
		}
	}

	unwrapped := render(p, map[string][]Window{"claude": claude, "codex": codex}, cost, now, 0)
	wide := render(p, map[string][]Window{"claude": claude, "codex": codex}, cost, now, 200)
	if strings.Contains(unwrapped, "\n") || strings.Contains(wide, "\n") {
		t.Errorf("non-wrapping widths produced a newline: width 0=%q, width 200=%q", unwrapped, wide)
	}
	if wide != unwrapped {
		t.Errorf("wide render differs from unwrapped render:\nwide %q\nunwrapped %q", wide, unwrapped)
	}
}

func TestWriteCache(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	p := cachePath(filepath.Join("nested", "raw"))
	for _, data := range [][]byte{[]byte("old"), {0, '\n', 0xff}} {
		if err := writeCache(p, data); err != nil {
			t.Fatal(err)
		}
		if got, err := os.ReadFile(p); err != nil || string(got) != string(data) {
			t.Fatalf("cache = %q, %v; want %q", got, err, data)
		}
		if _, err := os.Stat(p + ".tmp"); !os.IsNotExist(err) {
			t.Fatalf("temporary file remains: %v", err)
		}
	}
	if err := os.Mkdir(p+".tmp", 0o755); err != nil {
		t.Fatal(err)
	}
	if err := writeCache(p, []byte("failed")); err == nil {
		t.Fatal("write with a directory at the temporary path succeeded")
	}
	if got, err := os.ReadFile(p); err != nil || string(got) != string([]byte{0, '\n', 0xff}) {
		t.Fatalf("failed write changed cache: %q, %v", got, err)
	}
}

func TestSpawnDetached(t *testing.T) {
	const resultEnv = "STATUSLINE_TEST_DETACHED_RESULT"
	if result := os.Getenv(resultEnv); result != "" {
		if group := syscall.Getpgrp(); group != os.Getpid() {
			t.Errorf("process group = %d, want child PID %d", group, os.Getpid())
		}
		null, err := os.Stat(os.DevNull)
		if err != nil {
			t.Fatal(err)
		}
		for _, stream := range []*os.File{os.Stdin, os.Stdout, os.Stderr} {
			if info, err := stream.Stat(); err != nil || !os.SameFile(info, null) {
				t.Errorf("%s is not /dev/null: %v", stream.Name(), err)
			}
		}
		if err := os.WriteFile(result, []byte("finished"), 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	t.Setenv("HOME", t.TempDir())
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	t.Setenv("PATH", t.TempDir())
	result := filepath.Join(t.TempDir(), "result")
	t.Setenv(resultEnv, result)
	cmd, err := spawnDetached("-test.run=^TestSpawnDetached$", "-test.count=1")
	if err != nil {
		t.Fatal(err)
	}
	if err := cmd.Wait(); err != nil {
		t.Fatal(err)
	}
	if got, err := os.ReadFile(result); err != nil || string(got) != "finished" {
		t.Fatalf("child result = %q, %v", got, err)
	}
}

func TestUsageSourceCurrent(t *testing.T) {
	const now int64 = 1_000_000
	snapshot := []Window{{Minutes: 300, Used: 42, ResetsAt: pi(now + 9000)}}
	for _, source := range usageSources {
		t.Run(source.file, func(t *testing.T) {
			cases := []struct {
				name    string
				age     *int64
				data    string
				want    []Window
				refresh bool
			}{
				{"missing", nil, "", nil, true},
				{"fresh", pi(0), "", snapshot, false},
				{"at interval", pi(source.interval), "", snapshot, false},
				{"stale", pi(source.interval + 1), "", snapshot, true},
				{"fresh Claude rate_limits cache", nil, `{"fetched_at":1000000,"rate_limits":{"seven_day":{"used_percentage":70}}}`, nil, false},
				{"fresh Codex rate_limits cache", nil, `{"fetched_at":1000000,"rate_limits":{"primary":{"used_percent":21,"window_minutes":10080}}}`, nil, false},
				{"stale Claude rate_limits cache", nil, `{"fetched_at":0,"rate_limits":{"seven_day":{"used_percentage":70}}}`, nil, true},
				{"stale Codex rate_limits cache", nil, `{"fetched_at":0,"rate_limits":{"primary":{"used_percent":21,"window_minutes":10080}}}`, nil, true},
				{"malformed", nil, `{`, nil, true},
				{"invalid cached type", nil, `{"fetched_at":1000000,"windows":"invalid"}`, nil, true},
				{"empty windows", nil, `{"fetched_at":1000000,"windows":[]}`, []Window{}, false},
			}
			for _, c := range cases {
				t.Run(c.name, func(t *testing.T) {
					fakeCommand(t, source.bin, "#!/bin/sh\nexit 0\n")
					if c.age != nil {
						if err := source.write(&cacheFile{FetchedAt: now - *c.age, Windows: snapshot}); err != nil {
							t.Fatal(err)
						}
					} else if c.data != "" {
						if err := os.MkdirAll(filepath.Dir(source.cachePath()), 0o755); err != nil {
							t.Fatal(err)
						}
						if err := os.WriteFile(source.cachePath(), []byte(c.data), 0o644); err != nil {
							t.Fatal(err)
						}
					}
					if got := source.current(now); !reflect.DeepEqual(got, c.want) {
						t.Errorf("current = %+v, want %+v", got, c.want)
					}
					_, err := os.Stat(source.lockPath())
					if refreshed := err == nil; refreshed != c.refresh {
						t.Errorf("refresh attempted = %v, want %v (lock error: %v)", refreshed, c.refresh, err)
					}
				})
			}
		})
	}
}

func TestFetchUsage(t *testing.T) {
	windows := []Window{{Minutes: 10080, Used: 54, ResetsAt: pi(1784786400)}, {Minutes: 300, Used: 15.5}}
	type outcome struct {
		fetch  func() ([]Window, error)
		json   string
		cached []Window
	}
	succeed := outcome{
		func() ([]Window, error) { return windows, nil },
		`{"windows":[{"window_minutes":10080,"used_percent":54,"resets_at":"2026-07-23T06:00:00Z"},{"window_minutes":300,"used_percent":15.5}],"age_seconds":0}`,
		windows,
	}
	fail := outcome{func() ([]Window, error) { return nil, errors.New("HTTP 429") }, `{"error":"HTTP 429"}`, nil}
	empty := outcome{func() ([]Window, error) { return nil, nil }, `{"error":"response has no usage windows"}`, nil}
	cases := []struct {
		name                  string
		claude, codex, gemini outcome
		ok                    bool
	}{
		{"all succeed", succeed, succeed, succeed, true},
		{"Claude only", succeed, fail, empty, true},
		{"Codex only", fail, succeed, empty, true},
		{"Gemini only", fail, empty, succeed, true},
		{"Gemini fails", succeed, succeed, fail, true},
		{"all fail", empty, fail, fail, false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Setenv("HOME", t.TempDir())
			t.Setenv("XDG_CACHE_HOME", t.TempDir())
			sources := append([]usageSource(nil), usageSources...)
			outcomes := []outcome{c.claude, c.codex, c.gemini}
			for i := range sources {
				sources[i].fetch = outcomes[i].fetch
			}
			report, ok := fetchUsage(sources)
			got, err := json.Marshal(report)
			if err != nil {
				t.Fatal(err)
			}
			want := `{"claude":` + c.claude.json + `,"codex":` + c.codex.json + `,"gemini":` + c.gemini.json + `}`
			if string(got) != want || ok != c.ok {
				t.Errorf("fetchUsage = %s, %v; want %s, %v", got, ok, want, c.ok)
			}
			for i, source := range sources {
				if cached := source.read().Windows; !reflect.DeepEqual(cached, outcomes[i].cached) {
					t.Errorf("%s cache = %+v, want %+v", source.name, cached, outcomes[i].cached)
				}
			}
		})
	}
}

func TestUsageCached(t *testing.T) {
	now := time.Now().Unix()
	week := Window{Minutes: 10080, Used: 34}
	reset := Window{Minutes: 300, Used: 100, ResetsAt: pi(now - 1)}
	fail := func() ([]Window, error) { return nil, errors.New("HTTP 429") }
	unexpected := func() ([]Window, error) { return nil, errors.New("fetched although the cache is fresh") }
	succeed := func() ([]Window, error) { return []Window{{Minutes: 10080, Used: 35}}, nil }
	cases := []struct {
		name   string
		age    int64
		cached []Window
		fetch  func() ([]Window, error)
		want   string
		ok     bool
	}{
		{"fresh cache needs no request", 60, []Window{week}, unexpected,
			`{"windows":[{"window_minutes":10080,"used_percent":34}],"age_seconds":60}`, true},
		{"fetch replaces old windows", 3600, []Window{week}, succeed,
			`{"windows":[{"window_minutes":10080,"used_percent":35}],"age_seconds":0}`, true},
		{"fetch replaces a window that has reset", 60, []Window{reset, week}, succeed,
			`{"windows":[{"window_minutes":10080,"used_percent":35}],"age_seconds":0}`, true},
		{"failed fetch keeps old windows", 3600, []Window{reset, week}, fail,
			`{"windows":[{"window_minutes":10080,"used_percent":34}],"age_seconds":3600,"error":"HTTP 429"}`, true},
		{"clock moved back after the last fetch", -3600, []Window{week}, fail,
			`{"windows":[{"window_minutes":10080,"used_percent":34}],"age_seconds":-3600,"error":"HTTP 429"}`, true},
		{"failed fetch after every window has reset", 3600, []Window{reset}, fail, `{"error":"HTTP 429"}`, false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Setenv("HOME", t.TempDir())
			t.Setenv("XDG_CACHE_HOME", t.TempDir())
			source := claudeSource
			source.fetch = c.fetch
			if err := source.write(&cacheFile{FetchedAt: now - c.age, Windows: c.cached}); err != nil {
				t.Fatal(err)
			}
			got, err := json.Marshal(source.usage(now))
			if err != nil {
				t.Fatal(err)
			}
			if string(got) != c.want {
				t.Errorf("usage = %s, want %s", got, c.want)
			}
			if _, ok := fetchUsage([]usageSource{source}); ok != c.ok {
				t.Errorf("fetchUsage ok = %v, want %v", ok, c.ok)
			}
		})
	}
}

type captureAuth struct{ header string }

func (c *captureAuth) RoundTrip(req *http.Request) (*http.Response, error) {
	c.header = req.Header.Get("Authorization")
	return &http.Response{StatusCode: http.StatusOK, Body: http.NoBody}, nil
}

func TestClaudeLoginRenewal(t *testing.T) {
	const expired = `{"claudeAiOauth":{"accessToken":"old-token","expiresAt":1}}`
	const valid = `{"claudeAiOauth":{"accessToken":"new-token","expiresAt":4102444800000}}`
	const renew = `printf '%s\n' '` + valid + `' > "$HOME/.claude/.credentials.json"`
	for _, tc := range []struct {
		name, login, script, wantAuth, wantErr string
	}{
		{"expired", expired, renew, "Bearer new-token", ""},
		{"valid", valid, "", "Bearer new-token", ""},
		{"unknown expiry", `{"claudeAiOauth":{"accessToken":"legacy"}}`, "", "Bearer legacy", ""},
		{"still expired", expired, ":", "", "still expired"},
		{"failed", expired, "echo old-token >&2; exit 1", "", "renewal: exit status 1"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			bin := fakeCommand(t, "claude", `#!/bin/sh
printf '%s\n' "$@" >> "$HOME/calls"
[ -z "${CLAUDE_CODE_OAUTH_TOKEN+x}${ANTHROPIC_API_KEY+x}${ANTHROPIC_AUTH_TOKEN+x}" ] || exit 2
[ "$(pwd -P)" = "$(cd "$HOME" && pwd -P)" ] || exit 3
`+tc.script)
			for _, name := range []string{"CLAUDE_CODE_OAUTH_TOKEN", "ANTHROPIC_API_KEY", "ANTHROPIC_AUTH_TOKEN"} {
				t.Setenv(name, "override")
			}
			home := os.Getenv("HOME")
			dir := filepath.Join(home, ".claude")
			if err := os.Mkdir(dir, 0o700); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(dir, ".credentials.json"), []byte(tc.login+"\n"), 0o600); err != nil {
				t.Fatal(err)
			}
			security := `#!/bin/sh
read -r login < "$HOME/.claude/.credentials.json" && printf '%s' "$login"`
			if err := os.WriteFile(filepath.Join(filepath.Dir(bin), "security"), []byte(security), 0o755); err != nil {
				t.Fatal(err)
			}
			transport := &captureAuth{}
			old := http.DefaultTransport
			http.DefaultTransport = transport
			defer func() { http.DefaultTransport = old }()
			_, err := fetchClaudeUsage()
			if (err == nil) != (tc.wantErr == "") || err != nil && (!strings.Contains(err.Error(), tc.wantErr) || strings.Contains(err.Error(), "old-token")) {
				t.Errorf("fetch error = %v, want %q", err, tc.wantErr)
			}
			if transport.header != tc.wantAuth {
				t.Errorf("authorization = %q, want %q", transport.header, tc.wantAuth)
			}
			calls, err := os.ReadFile(filepath.Join(home, "calls"))
			if tc.script == "" {
				if !os.IsNotExist(err) {
					t.Errorf("unexpected renewal: %q, %v", calls, err)
				}
			} else if string(calls) != "-p\n--no-session-persistence\n/usage\n" {
				t.Errorf("claude calls = %q, %v", calls, err)
			}
		})
	}
}

func TestParseClaudeWindows(t *testing.T) {
	cases := []struct {
		name, api, harness string
		want               []Window
	}{
		{
			"both windows",
			`{"seven_day":{"utilization":54,"resets_at":"2026-07-23T06:00:00.272960+00:00"},"five_hour":{"utilization":15,"resets_at":"2026-07-22T03:10:00.272933+00:00"}}`,
			`{"seven_day":{"used_percentage":54,"resets_at":1784786400},"five_hour":{"used_percentage":15,"resets_at":1784689800}}`,
			[]Window{{Minutes: 300, Used: 15, ResetsAt: pi(1784689800)}, {Minutes: 10080, Used: 54, ResetsAt: pi(1784786400)}},
		},
		{
			"five hour only",
			`{"five_hour":{"utilization":23.5,"resets_at":"2026-07-22T03:10:00.272933+00:00"}}`,
			`{"five_hour":{"used_percentage":23.5,"resets_at":1784689800}}`,
			[]Window{{Minutes: 300, Used: 23.5, ResetsAt: pi(1784689800)}},
		},
		{
			"seven day only",
			`{"five_hour":null,"seven_day":{"utilization":70,"resets_at":"2026-07-23T06:00:00Z"},"limits":[]}`,
			`{"five_hour":null,"seven_day":{"used_percentage":70,"resets_at":1784786400}}`,
			[]Window{{Minutes: 10080, Used: 70, ResetsAt: pi(1784786400)}},
		},
		{"missing percent", `{"five_hour":{"resets_at":"2026-07-22T03:10:00Z"},"seven_day":{"utilization":0}}`, `{"five_hour":{"resets_at":1784689800},"seven_day":{"used_percentage":0}}`, []Window{{Minutes: 10080, Used: 0}}},
		{"null percent", `{"five_hour":{"utilization":null}}`, `{"five_hour":{"used_percentage":null}}`, nil},
		{"optional resets", `{"five_hour":{"utilization":15,"resets_at":""},"seven_day":{"utilization":54,"resets_at":"garbage"}}`, `{"five_hour":{"used_percentage":15},"seven_day":{"used_percentage":54,"resets_at":null}}`, []Window{{Minutes: 300, Used: 15}, {Minutes: 10080, Used: 54}}},
		{"absent windows", `{}`, `{}`, nil},
		{"null windows", `{"five_hour":null,"seven_day":null}`, `{"five_hour":null,"seven_day":null}`, nil},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := parseClaudeUsage([]byte(c.api)); !reflect.DeepEqual(got, c.want) {
				t.Errorf("API windows = %+v, want %+v", got, c.want)
			}
			var p Payload
			if err := json.Unmarshal([]byte(`{"rate_limits":`+c.harness+`}`), &p); err != nil {
				t.Fatal(err)
			}
			if got := p.claudeWindows(); !reflect.DeepEqual(got, c.want) {
				t.Errorf("harness windows = %+v, want %+v", got, c.want)
			}
		})
	}
	for _, data := range []string{"", "not json", `[]`, `{"five_hour":{"utilization":"invalid"}}`} {
		if got := parseClaudeUsage([]byte(data)); got != nil {
			t.Errorf("parseClaudeUsage(%q) = %+v, want nil", data, got)
		}
	}
}

func TestParseAppServerRateLimits(t *testing.T) {
	cases := []struct {
		name, data string
		want       []Window
	}{
		{"both windows", `{"rateLimits":{"primary":{"usedPercent":42,"windowDurationMins":300,"resetsAt":9999999999},"secondary":{"usedPercent":8,"windowDurationMins":10080,"resetsAt":9999999999}}}`, []Window{{Minutes: 300, Used: 42, ResetsAt: pi(9999999999)}, {Minutes: 10080, Used: 8, ResetsAt: pi(9999999999)}}},
		{"seven day primary", `{"rateLimits":{"primary":{"usedPercent":21,"windowDurationMins":10080,"resetsAt":1784786400},"secondary":null}}`, []Window{{Minutes: 10080, Used: 21, ResetsAt: pi(1784786400)}}},
		{"length determines label", `{"rateLimits":{"primary":{"usedPercent":21,"windowDurationMins":90}}}`, []Window{{Minutes: 90, Used: 21}}},
		{"missing length", `{"rateLimits":{"primary":{"usedPercent":42},"secondary":{"usedPercent":0,"windowDurationMins":10080}}}`, []Window{{Minutes: 10080, Used: 0}}},
		{"missing percent", `{"rateLimits":{"primary":{"windowDurationMins":300}}}`, nil},
		{"null length", `{"rateLimits":{"primary":{"usedPercent":42,"windowDurationMins":null}}}`, nil},
		{"null windows", `{"rateLimits":{"primary":null,"secondary":null}}`, nil},
		{"empty", `{}`, nil},
		{"malformed", `not json`, nil},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := parseAppServerRateLimits([]byte(c.data)); !reflect.DeepEqual(got, c.want) {
				t.Errorf("parseAppServerRateLimits = %+v, want %+v", got, c.want)
			}
		})
	}
}

func TestRenderSevenDayOnly(t *testing.T) {
	const now int64 = 1784484000
	var harness Payload
	if err := json.Unmarshal([]byte(`{"rate_limits":{"five_hour":null,"seven_day":{"used_percentage":70,"resets_at":1784786400}}}`), &harness); err != nil {
		t.Fatal(err)
	}
	api := parseClaudeUsage([]byte(`{"five_hour":null,"seven_day":{"utilization":70,"resets_at":"2026-07-23T06:00:00Z"}}`))
	codex := parseAppServerRateLimits([]byte(`{"rateLimits":{"primary":{"usedPercent":21,"windowDurationMins":10080,"resetsAt":1784786400},"secondary":null}}`))
	claudeSegment := glyphTimer + " " + cYellow + "70%" + cReset + " " + cYellow + "3d12h" + cReset + cGray + "/7d" + cReset
	codexSegment := glyphTimer + " ChatGPT " + cGreen + "21%" + cReset + " " + cYellow + "3d12h" + cReset + cGray + "/7d" + cReset
	cases := []struct {
		name          string
		claude, codex []Window
		groups        string
	}{
		{"Claude API", api, nil, claudeSegment},
		{"Claude harness", harness.claudeWindows(), nil, claudeSegment},
		{"Codex", nil, codex, codexSegment},
		{"both sources", harness.claudeWindows(), codex, claudeSegment + " | " + codexSegment},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := render(Payload{}, map[string][]Window{"claude": c.claude, "codex": c.codex}, nil, now, 0)
			want := render(Payload{}, nil, nil, now, 0) + " | " + c.groups
			if got != want {
				t.Errorf("render = %q, want %q", got, want)
			}
		})
	}
}

const geminiUsageReply = `{"status":"SUCCESS","response":"Gemini Models\tWeekly Limit Remaining\t0%\t2026-12-10T07:21:41Z\n","command":{"name":"usage","data":{"description":"...","groups":[{"name":"Gemini Models","description":"Models within this group: Gemini 4 Hydrogen","buckets":[{"id":"gemini-weekly","name":"Weekly Limit Remaining","description":"You have hit your weekly limit, ...","window":"weekly","remaining_fraction":0,"reset_time":"2026-12-10T07:21:41Z"}]}]}}}`

func TestParseGeminiUsage(t *testing.T) {
	reset := time.Date(2026, 12, 10, 7, 21, 41, 0, time.UTC).Unix()
	cases := []struct {
		name, data string
		want       []Window
	}{
		{"real weekly quota", geminiUsageReply, []Window{{Minutes: 10080, Used: 100, ResetsAt: pi(reset)}}},
		{"five-hour quota after the weekly one", `{"command":{"data":{"groups":[{"name":"Gemini Models","buckets":[{"window":"weekly","remaining_fraction":0.38},{"window":"5h","remaining_fraction":0,"reset_time":"2026-12-10T07:21:41Z"}]}]}}}`, []Window{{Minutes: 300, Used: 100, ResetsAt: pi(reset)}, {Minutes: 10080, Used: 62}}},
		{"fraction rounding", strings.Replace(geminiUsageReply, `"remaining_fraction":0`, `"remaining_fraction":0.55`, 1), []Window{{Minutes: 10080, Used: 45, ResetsAt: pi(reset)}}},
		{"unused quota", strings.Replace(geminiUsageReply, `"remaining_fraction":0`, `"remaining_fraction":1`, 1), []Window{{Minutes: 10080, Used: 0, ResetsAt: pi(reset)}}},
		{"other model group", `{"command":{"data":{"groups":[{"name":"Gemini Models","buckets":[{"window":"weekly","remaining_fraction":0.55}]},{"name":"Other Models","buckets":[{"window":"weekly","remaining_fraction":0}]}]}}}`, []Window{{Minutes: 10080, Used: 45}}},
		{"unknown window", strings.Replace(geminiUsageReply, `"weekly"`, `"daily"`, 1), nil},
		{"missing fraction", strings.Replace(geminiUsageReply, `"remaining_fraction":0,`, ``, 1), nil},
		{"null fraction", strings.Replace(geminiUsageReply, `"remaining_fraction":0`, `"remaining_fraction":null`, 1), nil},
		{"absent reset", strings.Replace(geminiUsageReply, `,"reset_time":"2026-12-10T07:21:41Z"`, ``, 1), []Window{{Minutes: 10080, Used: 100}}},
		{"unparsable reset", strings.Replace(geminiUsageReply, `"reset_time":"2026-12-10T07:21:41Z"`, `"reset_time":"invalid"`, 1), []Window{{Minutes: 10080, Used: 100}}},
		{"malformed", `{`, nil},
		{"empty object", `{}`, nil},
		{"unsuccessful without data", `{"status":"ERROR","response":"Please sign in"}`, nil},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := parseGeminiUsage([]byte(c.data)); !reflect.DeepEqual(got, c.want) {
				t.Errorf("Gemini windows = %+v, want %+v", got, c.want)
			}
		})
	}
}

func TestGeminiRefresh(t *testing.T) {
	cases := []struct {
		name, script, err string
	}{
		{"success", "printf '%s\\n' '" + geminiUsageReply + "'\n", ""},
		{"signed out", "printf '  Error: Please sign in to view account usage. Launch the CLI without arguments to sign in.  \\n' >&2\nexit 1\n", "Please sign in"},
		{"empty response", "printf '{}'\n", "response has no usage windows"},
		{"malformed response", "printf '{'\n", "response has no usage windows"},
		{"failure without stderr", "exit 2\n", "exit status 2"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			bin := fakeCommand(t, "agy", "#!/bin/sh\nprintf '%s\\n' \"$@\" > \"$GEMINI_TEST_ARGS\"\n"+c.script)
			argsPath := filepath.Join(filepath.Dir(bin), "args")
			t.Setenv("GEMINI_TEST_ARGS", argsPath)
			started := time.Now()
			windows, err := geminiSource.refresh()
			if c.err != "" {
				if err == nil || !strings.Contains(err.Error(), c.err) {
					t.Fatalf("refresh error = %v, want %q", err, c.err)
				}
				if windows != nil {
					t.Errorf("failed refresh windows = %+v, want nil", windows)
				}
				if _, err := os.Stat(geminiSource.cachePath()); !os.IsNotExist(err) {
					t.Errorf("failed refresh created a cache: %v", err)
				}
			} else {
				want := []Window{{Minutes: 10080, Used: 100, ResetsAt: pi(time.Date(2026, 12, 10, 7, 21, 41, 0, time.UTC).Unix())}}
				if err != nil || !reflect.DeepEqual(windows, want) {
					t.Fatalf("refresh = %+v, %v; want %+v", windows, err, want)
				}
				cached := geminiSource.read()
				if !reflect.DeepEqual(cached.Windows, want) || cached.FetchedAt < started.Unix() {
					t.Errorf("cache = %+v, want fresh windows %+v", cached, want)
				}
			}
			wantArgs := "--log-file\n" + os.DevNull + "\nusage\n--json\n"
			if args, err := os.ReadFile(argsPath); err != nil || string(args) != wantArgs {
				t.Errorf("agy arguments = %q, %v; want %q", args, err, wantArgs)
			}
		})
	}
}

func TestGeminiUsageTimeout(t *testing.T) {
	fakeCommand(t, "agy", "#!/bin/sh\nexec "+sleepPath(t)+" 10\n")
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel()
	if windows, err := geminiUsage(ctx); windows != nil || err == nil {
		t.Errorf("timeout returned %+v, %v; want nil windows and an error", windows, err)
	}
	if err := ctx.Err(); err != context.DeadlineExceeded {
		t.Errorf("context error = %v, want deadline exceeded", err)
	}
}

func TestGeminiMissing(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	t.Setenv("PATH", t.TempDir())
	if got := geminiSource.current(time.Now().Unix()); got != nil {
		t.Errorf("missing agy current = %+v, want nil", got)
	}
	const now int64 = 1784484000
	window := []Window{{Minutes: 10080, Used: 70}}
	windows := map[string][]Window{"claude": window, "codex": window}
	want := render(Payload{}, windows, nil, now, 0)
	windows["gemini"] = geminiSource.current(now)
	if got := render(Payload{}, windows, nil, now, 0); got != want {
		t.Errorf("render without agy = %q, want %q", got, want)
	}
	if _, err := os.Stat(geminiSource.lockPath()); !os.IsNotExist(err) {
		t.Errorf("missing agy created a lock: %v", err)
	}
	if _, err := geminiSource.refresh(); err == nil {
		t.Error("missing agy refresh succeeded")
	}
	if _, err := os.Stat(geminiSource.cachePath()); !os.IsNotExist(err) {
		t.Errorf("missing agy created a cache: %v", err)
	}
}

func TestGeminiDetachedRefresh(t *testing.T) {
	fakeCommand(t, "agy", "#!/bin/sh\nprintf '%s\\n' '"+geminiUsageReply+"'\n")
	cmd, err := spawnDetached("--refresh-gemini")
	if err != nil {
		t.Fatal(err)
	}
	if err := cmd.Wait(); err != nil {
		t.Fatal(err)
	}
	cached := geminiSource.read()
	if len(cached.Windows) != 1 || cached.Windows[0].Used != 100 || cached.Windows[0].Minutes != 10080 {
		t.Fatalf("detached refresh cache = %+v", cached)
	}
}

func TestRenderGemini(t *testing.T) {
	const now int64 = 1784484000
	window := []Window{{Minutes: 10080, Used: 100, ResetsAt: pi(now + 302400)}}
	geminiSegment := glyphTimer + " Gemini " + cRed + "100%" + cReset + " " + cYellow + "3d12h" + cReset + cGray + "/7d" + cReset
	claudeSegment := glyphTimer + " " + cRed + "100%" + cReset + " " + cYellow + "3d12h" + cReset + cGray + "/7d" + cReset
	codexSegment := glyphTimer + " ChatGPT " + cRed + "100%" + cReset + " " + cYellow + "3d12h" + cReset + cGray + "/7d" + cReset
	cases := []struct {
		name    string
		windows map[string][]Window
		groups  string
	}{
		{"Gemini only", map[string][]Window{"gemini": window}, geminiSegment},
		{"all sources", map[string][]Window{"gemini": window, "codex": window, "claude": window}, claudeSegment + " | " + codexSegment + " | " + geminiSegment},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			want := render(Payload{}, nil, nil, now, 0) + " | " + c.groups
			if got := render(Payload{}, c.windows, nil, now, 0); got != want {
				t.Errorf("render = %q, want %q", got, want)
			}
		})
	}
	fraction := parseGeminiUsage([]byte(strings.Replace(geminiUsageReply, `"remaining_fraction":0`, `"remaining_fraction":0.55`, 1)))
	if got := render(Payload{}, map[string][]Window{"gemini": fraction}, nil, now, 0); !strings.Contains(got, "45%") {
		t.Errorf("fraction render = %q, want 45%%", got)
	}
}

func TestGeminiFailurePreservesRender(t *testing.T) {
	for _, script := range []string{"exit 1", "printf '{}'"} {
		for _, cached := range []bool{false, true} {
			t.Run(script+"/cached="+strconv.FormatBool(cached), func(t *testing.T) {
				fakeCommand(t, "agy", "#!/bin/sh\n"+script+"\n")
				const now int64 = 1784484000
				window := []Window{{Minutes: 10080, Used: 70}}
				windows := map[string][]Window{"claude": window, "codex": window}
				if cached {
					if err := geminiSource.write(&cacheFile{FetchedAt: now, Windows: window}); err != nil {
						t.Fatal(err)
					}
					windows["gemini"] = window
				}
				want := render(Payload{}, windows, nil, now, 0)
				if _, err := geminiSource.refresh(); err == nil {
					t.Fatal("failed refresh succeeded")
				}
				windows["gemini"] = geminiSource.current(now)
				if got := render(Payload{}, windows, nil, now, 0); got != want {
					t.Errorf("render after failure = %q, want %q", got, want)
				}
			})
		}
	}
}

func TestGeminiUsageCommand(t *testing.T) {
	self, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		name, script, error string
		code                int
	}{
		{"Gemini only succeeds", "printf '%s\\n' '" + strings.Replace(geminiUsageReply, `"remaining_fraction":0`, `"remaining_fraction":0.55`, 1) + "'", "", 0},
		{"signed out", "printf 'Please sign in\\n' >&2\nexit 1", "Please sign in", 1},
		{"empty response", "printf '{}'", "response has no usage windows", 1},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			fakeCommand(t, "agy", "#!/bin/sh\n"+c.script+"\n")
			cmd := exec.Command(self, "--usage")
			data, err := cmd.Output()
			if cmd.ProcessState == nil || cmd.ProcessState.ExitCode() != c.code {
				t.Fatalf("--usage exit = %v, %v; want %d", cmd.ProcessState, err, c.code)
			}
			var report map[string]sourceUsage
			if err := json.Unmarshal(data, &report); err != nil {
				t.Fatal(err)
			}
			if len(report) != 3 || report["claude"].Error != "no Claude Code OAuth token" || !strings.Contains(report["codex"].Error, "executable file not found") {
				t.Errorf("other source results = %s", data)
			}
			gemini := report["gemini"]
			if c.error != "" {
				if !strings.Contains(gemini.Error, c.error) || len(gemini.Windows) != 0 {
					t.Errorf("Gemini error = %+v, want %q", gemini, c.error)
				}
			} else {
				want := sourceUsage{Windows: []usageWindow{{WindowMinutes: 10080, UsedPercent: 45, ResetsAt: "2026-12-10T07:21:41Z"}}, AgeSeconds: pi(0)}
				if !reflect.DeepEqual(gemini, want) || !strings.Contains(string(data), `"used_percent":45`) {
					t.Errorf("Gemini usage = %+v, want %+v", gemini, want)
				}
			}
		})
	}
}
