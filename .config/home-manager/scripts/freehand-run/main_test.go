package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
)

func fakeFreehand(t *testing.T, events string, exit int, trust string) string {
	t.Helper()
	dir := t.TempDir()
	venv, path := filepath.Join(dir, "venv"), filepath.Join(dir, "path")
	for _, d := range []string{venv, path} {
		if err := os.Mkdir(d, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	files := map[string]string{
		"venv/freehand": `#!/bin/sh
printf '%s\n' "$@" > "$FH_DIR/args"
pwd -P > "$FH_DIR/cwd"
cat > "$FH_DIR/stdin"
echo 'progress on stderr' >&2
cat "$FH_DIR/events"
exit "$(cat "$FH_DIR/exit")"
`,
		"venv/python": `#!/bin/sh
echo "$1 $2 $4${5:+ $5}" >> "$FH_DIR/python-calls"
answer=$(cat "$FH_DIR/trust")
[ -n "$answer" ] || exit 1
if [ "$5" = set ]; then echo "trusted ${answer#* }"; else echo "$answer"; fi
`,
		"events": events,
		"exit":   strconv.Itoa(exit),
		"trust":  trust,
	}
	for name, body := range files {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Symlink(filepath.Join(venv, "freehand"), filepath.Join(path, "freehand")); err != nil {
		t.Fatal(err)
	}
	t.Setenv("FH_DIR", dir)
	t.Setenv("PATH", path+string(os.PathListSeparator)+os.Getenv("PATH"))
	return dir
}

func runAs(t *testing.T, args []string, stdin string) (int, string, string) {
	t.Helper()
	dir := t.TempDir()
	inPath, outPath := filepath.Join(dir, "stdin"), filepath.Join(dir, "stdout")
	if err := os.WriteFile(inPath, []byte(stdin), 0o644); err != nil {
		t.Fatal(err)
	}
	in, err := os.Open(inPath)
	if err != nil {
		t.Fatal(err)
	}
	defer in.Close()
	out, err := os.Create(outPath)
	if err != nil {
		t.Fatal(err)
	}
	defer out.Close()
	errPath := filepath.Join(dir, "stderr")
	errOut, err := os.Create(errPath)
	if err != nil {
		t.Fatal(err)
	}
	defer errOut.Close()
	previousArgs, previousStdin, previousStdout, previousStderr := os.Args, os.Stdin, os.Stdout, os.Stderr
	os.Args, os.Stdin, os.Stdout, os.Stderr = args, in, out, errOut
	defer func() {
		os.Args, os.Stdin, os.Stdout, os.Stderr = previousArgs, previousStdin, previousStdout, previousStderr
	}()
	code := run()
	got, err := os.ReadFile(outPath)
	if err != nil {
		t.Fatal(err)
	}
	return code, string(got), readOr(t, errPath, "")
}

func readOr(t *testing.T, path, missing string) string {
	t.Helper()
	b, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return missing
	}
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestFreehandRun(t *testing.T) {
	const session = `{"type": "session", "schema": 1, "id": "s-1", "path": "/x", "version": "0.1.0", "resumed": false}` + "\n"
	result := func(status, summary string) string {
		return `{"type": "result", "status": "` + status + `", "summary": ` + strconv.Quote(summary) +
			`, "usage": {"input_tokens": 5, "output_tokens": 2}}` + "\n"
	}
	home := t.TempDir()
	t.Setenv("HOME", home)
	repo := t.TempDir()
	realRepo, err := filepath.EvalSymlinks(repo)
	if err != nil {
		t.Fatal(err)
	}
	probe, set := "-I -c "+repo+"\n", "-I -c "+repo+" set\n"
	tests := []struct {
		name       string
		args       []string
		stdin      string
		events     string
		exit       int
		trust      string
		wantCode   int
		wantStdout string
		wantArgs   string
		wantPrompt string
		wantCalls  string
	}{
		{
			name: "work trusts an unasked folder", args: []string{"work", "-C", repo, "-m", "gpt-x"}, stdin: "do the task",
			events: session + result("done", "STATUS: COMPLETE\nall done"), trust: "unset " + repo,
			wantCode: 0, wantStdout: "STATUS: COMPLETE\nall done\n",
			wantArgs: "--model\ngpt-x\n-p\n-\n--json\n", wantPrompt: workRole, wantCalls: probe + set,
		},
		{
			name: "advise asks to stay read-only", args: []string{"advise", "-C", repo}, stdin: "review this",
			events: session + result("done", "looks fine"), trust: "trusted " + repo,
			wantCode: 0, wantStdout: "looks fine\n",
			wantArgs: "-p\n-\n--json\n", wantPrompt: adviseCold + adviseUnsandboxed, wantCalls: probe,
		},
		{
			name: "an untrusted folder stays untrusted", args: []string{"advise", "-C", repo}, stdin: "review this",
			events: session + result("done", "looks fine"), trust: "untrusted " + repo,
			wantCode: 0, wantStdout: "looks fine\n", wantArgs: "-p\n-\n--json\n", wantCalls: probe,
		},
		{
			name: "a git root covering $HOME is not trusted", args: []string{"advise", "-C", repo}, stdin: "review this",
			events: session + result("done", "looks fine"), trust: "unset " + home,
			wantCode: 0, wantStdout: "looks fine\n", wantArgs: "-p\n-\n--json\n", wantCalls: probe,
		},
		{
			name: "missing login fails cleanly", args: []string{"advise", "-C", repo}, stdin: "review this",
			events: result("error", "Not signed in. Run `freehand login`."), exit: 2, trust: "trusted " + repo,
			wantCode: 2, wantStdout: "", wantArgs: "-p\n-\n--json\n", wantCalls: probe,
		},
		{
			name: "exit 0 without a finished result fails", args: []string{"advise", "-C", repo}, stdin: "review this",
			events: session + result("stopped_max_turns", "max_turns=1000 reached"), trust: "trusted " + repo,
			wantCode: 1, wantStdout: "", wantArgs: "-p\n-\n--json\n", wantCalls: probe,
		},
		{
			name: "resume sends only the follow-up and skips trust", args: []string{"work", "--resume", "s-1", "-m", "gpt-x"}, stdin: "now the tests",
			events:   session + result("replied", "STATUS: COMPLETE"),
			wantCode: 0, wantStdout: "STATUS: COMPLETE\n", wantArgs: "--resume\ns-1\n--model\ngpt-x\n-p\n-\n--json\n",
		},
		{
			name: "a resume that ran as a new session fails", args: []string{"advise", "--resume", "s-1"}, stdin: "and now?",
			events:   session + result("done", "a fresh answer"),
			wantCode: 1, wantStdout: "", wantArgs: "--resume\ns-1\n-p\n-\n--json\n",
		},
		{
			name: "trust failure stops before FreeHand runs", args: []string{"work", "-C", repo}, stdin: "do the task",
			trust: "", wantCode: 1, wantStdout: "", wantCalls: probe,
		},
		{
			name: "a missing -C folder is never trusted", args: []string{"work", "-C", filepath.Join(repo, "missing")}, stdin: "do the task",
			trust: "unset " + repo, wantCode: 2, wantStdout: "",
		},
		{
			name: "resume without follow-up uses retry prompt", args: []string{"work", "--resume", "s-1"},
			events:   session + result("replied", "STATUS: COMPLETE"),
			wantCode: 0, wantStdout: "STATUS: COMPLETE\n", wantArgs: "--resume\ns-1\n-p\n-\n--json\n",
			wantPrompt: "The previous turn was interrupted before it finished. Continue from where you left off and complete it, then give your final response.",
		},
		{
			name: "partial work exits 3", args: []string{"work", "-C", repo}, stdin: "do the task",
			events: session + result("done", "STATUS: PARTIAL\nneeds more work"), trust: "trusted " + repo,
			wantCode: 3, wantStdout: "STATUS: PARTIAL\nneeds more work\n", wantArgs: "-p\n-\n--json\n", wantCalls: probe,
		},
		{
			name: "blocked resumed work exits 3", args: []string{"work", "--resume", "s-1"}, stdin: "try again",
			events:   session + result("replied", "STATUS: BLOCKED\nneeds credentials"),
			wantCode: 3, wantStdout: "STATUS: BLOCKED\nneeds credentials\n", wantArgs: "--resume\ns-1\n-p\n-\n--json\n",
		},
		{
			name: "work without STATUS exits 3", args: []string{"work", "-C", repo}, stdin: "do the task",
			events: session + result("done", "done"), trust: "trusted " + repo,
			wantCode: 3, wantStdout: "done\n", wantArgs: "-p\n-\n--json\n", wantCalls: probe,
		},
		{
			name: "empty final answer fails", args: []string{"advise", "-C", repo}, stdin: "review this",
			events: session + result("done", ""), trust: "trusted " + repo,
			wantCode: 1, wantArgs: "-p\n-\n--json\n", wantCalls: probe,
		},
		{
			name: "missing result fails", args: []string{"advise", "-C", repo}, stdin: "review this",
			events: session, trust: "trusted " + repo,
			wantCode: 1, wantArgs: "-p\n-\n--json\n", wantCalls: probe,
		},
		{
			name: "home is refused for advise", args: []string{"advise", "-C", home}, stdin: "review this",
			wantCode: 2,
		},
		{
			name: "home ancestor is refused for work", args: []string{"work", "-C", filepath.Dir(home)}, stdin: "do the task",
			wantCode: 2,
		},
		{
			name: "no --last", args: []string{"work", "--last"}, stdin: "go on",
			wantCode: 2, wantStdout: "",
		},
		{
			name: "no sandbox to pick", args: []string{"advise", "-s", "read-only"}, stdin: "review this",
			wantCode: 2, wantStdout: "",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			dir := fakeFreehand(t, tc.events, tc.exit, tc.trust)
			args := append([]string{"freehand-run"}, tc.args...)
			args = append(args, "-l", filepath.Join(dir, "events.jsonl"))
			code, stdout, stderr := runAs(t, args, tc.stdin)
			if tc.wantArgs != "" {
				if got := readOr(t, filepath.Join(dir, "events.jsonl"), ""); got != "progress on stderr\n"+tc.events {
					t.Fatalf("log = %q, want raw FreeHand output", got)
				}
				if !strings.Contains(stderr, "streaming events → "+filepath.Join(dir, "events.jsonl")) {
					t.Fatalf("stderr = %q, want log path", stderr)
				}
			}
			if code != tc.wantCode || stdout != tc.wantStdout {
				t.Fatalf("run() = %d with stdout %q, want %d with %q", code, stdout, tc.wantCode, tc.wantStdout)
			}
			if got := readOr(t, filepath.Join(dir, "args"), ""); got != tc.wantArgs {
				t.Fatalf("freehand arguments = %q, want %q", got, tc.wantArgs)
			}
			if got := readOr(t, filepath.Join(dir, "python-calls"), ""); got != tc.wantCalls {
				t.Fatalf("python calls = %q, want %q", got, tc.wantCalls)
			}
			stdin := readOr(t, filepath.Join(dir, "stdin"), "")
			switch {
			case tc.wantArgs == "":
			case slices.Contains(tc.args, "--resume"):
				want := tc.stdin
				if tc.wantPrompt != "" {
					want = tc.wantPrompt
				}
				if stdin != want {
					t.Fatalf("freehand stdin = %q, want only the follow-up %q", stdin, want)
				}
			default:
				if !strings.Contains(stdin, tc.wantPrompt) || !strings.HasSuffix(stdin, tc.stdin) {
					t.Fatalf("freehand stdin = %q, want it to hold %q and end with the brief", stdin, tc.wantPrompt)
				}
				if got := strings.TrimSpace(readOr(t, filepath.Join(dir, "cwd"), "")); got != realRepo {
					t.Fatalf("freehand ran in %q, want the -C folder %q", got, realRepo)
				}
			}
		})
	}
}

func TestFreehandSessionBanner(t *testing.T) {
	var log, banner strings.Builder
	printed := false
	ann := &sessionAnnouncer{sink: &log, out: &banner, mode: "work", printed: &printed}
	if _, err := ann.Write([]byte("This folder is not trusted\n" + `{"type": "session", "schema": 1, "id": "s-9", "resumed": false}` + "\n")); err != nil {
		t.Fatal(err)
	}
	b := banner.String()
	if !strings.Contains(b, "freehand-run work --resume s-9") || !strings.Contains(b, "freehand --resume s-9") {
		t.Fatalf("banner = %q, want freehand-run's and FreeHand's resume commands for s-9", b)
	}
}

func TestUsageErrors(t *testing.T) {
	tests := []struct {
		args        []string
		stdin, want string
	}{
		{args: nil, want: "freehand-run —"},
		{args: []string{"exec"}, want: `unknown mode "exec"`},
		{args: []string{"advise", "--last"}, want: "unknown option: --last"},
		{args: []string{"advise", "-s", "read-only"}, want: "unknown option: -s"},
		{args: []string{"advise", "--sandbox", "read-only"}, want: "unknown option: --sandbox"},
		{args: []string{"advise", "--config", "sandbox_mode=none"}, want: "unknown option: --config"},
		{args: []string{"advise", "--resume"}, want: "--resume needs a value"},
		{args: []string{"advise", "--resume", "--last"}, want: "--resume needs a session id"},
		{args: []string{"work", "--resume", "id", "--context"}, want: "--context cannot be combined with --resume"},
		{args: []string{"work"}, stdin: "task", want: "work requires an explicit -C"},
		{args: []string{"work", "-C", t.TempDir(), "--context"}, want: "empty prompt"},
		{args: []string{"advise"}, want: "empty prompt"},
		{args: []string{"advise", "positional prompt"}, want: "prompt is read from stdin"},
	}
	for _, tc := range tests {
		t.Run(strings.Join(tc.args, " "), func(t *testing.T) {
			code, stdout, stderr := runAs(t, append([]string{"freehand-run"}, tc.args...), tc.stdin)
			if code != 2 || stdout != "" || !strings.Contains(stderr, tc.want) {
				t.Fatalf("run() = %d, stdout = %q, stderr = %q; want usage error containing %q", code, stdout, stderr, tc.want)
			}
		})
	}
}

func TestHelp(t *testing.T) {
	code, stdout, stderr := runAs(t, []string{"freehand-run", "--help"}, "")
	if code != 0 || stdout != "" {
		t.Fatalf("help = %d, stdout = %q", code, stdout)
	}
	for _, want := range []string{"--context", "--log", "--resume <id>", "kill -INT <freehand-child-pid>",
		"no folder-specific pkill -f pattern", "SIGINT sent only to", "does NOT reach", "pkill -INT -f '[/][.]?freehand(-wrapped)? --resume <id> '"} {
		if !strings.Contains(stderr, want) {
			t.Errorf("help is missing %q", want)
		}
	}
	for _, removed := range []string{"--sandbox", "--last", "--config"} {
		if strings.Contains(stderr, removed) {
			t.Errorf("help advertises removed option %q", removed)
		}
	}
}

func TestContext(t *testing.T) {
	repo := t.TempDir()
	for _, mode := range []string{"advise", "work"} {
		for _, brief := range []string{"", "the brief"} {
			if mode == "work" && brief == "" {
				continue
			}
			for _, extraction := range []string{"ok", "empty", "failed"} {
				t.Run(mode+"/"+brief+"/"+extraction, func(t *testing.T) {
					dir := fakeFreehand(t, `{"type":"result","status":"done","summary":"STATUS: COMPLETE"}`+"\n", 0, "trusted "+repo)
					body := "#!/bin/sh\necho 'redacted transcript'\n"
					if extraction == "empty" {
						body = "#!/bin/sh\nexit 0\n"
					} else if extraction == "failed" {
						body = "#!/bin/sh\necho 'partial transcript'\nexit 1\n"
					}
					if err := os.WriteFile(filepath.Join(dir, "path", "session-transcript"), []byte(body), 0o755); err != nil {
						t.Fatal(err)
					}
					code, _, stderr := runAs(t, []string{"freehand-run", mode, "-C", repo, "--context", "--log", filepath.Join(dir, "log")}, brief)
					if extraction != "ok" {
						if code != 1 || !strings.Contains(stderr, "--context:") || readOr(t, filepath.Join(dir, "args"), "") != "" {
							t.Fatalf("failed extraction ran FreeHand: exit %d, stderr %q", code, stderr)
						}
						return
					}
					if code != 0 {
						t.Fatalf("run() = %d, stderr %q", code, stderr)
					}
					prompt := readOr(t, filepath.Join(dir, "stdin"), "")
					wantRole, wantContext, noContext, wantDiscipline := adviseRole, adviseContext, adviseCold, adviseUnsandboxed+adviseDiscipline
					divider := "===== END SESSION TRANSCRIPT · REVIEW REQUEST BELOW ====="
					if mode == "work" {
						wantRole, wantContext, noContext, wantDiscipline = workRole, workContext, workCold, workDiscipline
						divider = "===== END SESSION TRANSCRIPT · DELEGATED TASK BELOW ====="
					}
					for _, want := range []string{wantRole + wantContext + wantDiscipline, "redacted transcript\n\n\n" + divider, brief} {
						if !strings.Contains(prompt, want) {
							t.Errorf("prompt = %q, missing %q", prompt, want)
						}
					}
					if strings.Contains(prompt, noContext) || (brief == "" && !strings.Contains(prompt, "Review the session transcript above")) {
						t.Errorf("wrong context preamble or missing default review: %q", prompt)
					}
				})
			}
		}
	}
}

func TestSessionAnnouncerForwardsSplitEvents(t *testing.T) {
	var log, banner strings.Builder
	printed := false
	ann := &sessionAnnouncer{sink: &log, out: &banner, mode: "advise", printed: &printed}
	first := "stderr noise\n" + `{"type":"session","id":"`
	last := "s-2\"}\n"
	if _, err := ann.Write([]byte(first)); err != nil {
		t.Fatal(err)
	}
	if printed {
		t.Fatal("session banner printed before complete event")
	}
	if _, err := ann.Write([]byte(last)); err != nil {
		t.Fatal(err)
	}
	if !printed || !strings.Contains(banner.String(), "freehand-run advise --resume s-2") {
		t.Fatalf("missing early resume hint: %q", banner.String())
	}
	before := banner.String()
	more := `{"type":"session","id":"s-2"}` + "\n"
	if _, err := ann.Write([]byte(more)); err != nil {
		t.Fatal(err)
	}
	if banner.String() != before || log.String() != first+last+more {
		t.Fatalf("banner repeated or log changed: banner %q, log %q", banner.String(), log.String())
	}
}

func TestTokenBanner(t *testing.T) {
	dir := fakeFreehand(t, `{"type":"session","id":"s-3"}`+"\n"+
		`{"type":"result","status":"replied","summary":"answer","usage":{"input_tokens":9,"output_tokens":4}}`+"\n", 0, "")
	code, _, stderr := runAs(t, []string{"freehand-run", "advise", "--resume", "s-3", "--log", filepath.Join(dir, "log")}, "review")
	if code != 0 || !strings.Contains(stderr, "── freehand advise (none) · tokens: 9 in / 4 out ──") ||
		strings.Count(stderr, "session: s-3") != 1 || !strings.Contains(stderr, "freehand-run advise --resume s-3") {
		t.Fatalf("run() = %d, stderr = %q", code, stderr)
	}
}

func TestExecutableNameDoesNotSelectAgent(t *testing.T) {
	dir := fakeFreehand(t, `{"type":"result","status":"replied","summary":"answer"}`+"\n", 0, "")
	cat, err := exec.LookPath("cat")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(cat, filepath.Join(dir, "path", "cat")); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", filepath.Join(dir, "path"))
	code, stdout, stderr := runAs(t, []string{"renamed-runner", "advise", "--resume", "s-1", "--log", filepath.Join(dir, "log")}, "review")
	if code != 0 || stdout != "answer\n" || !strings.Contains(stderr, "freehand-run:") {
		t.Fatalf("renamed runner = %d, stdout %q, stderr %q", code, stdout, stderr)
	}
}

func TestDefaultLogAndVerbose(t *testing.T) {
	for _, verbose := range []bool{false, true} {
		t.Run(strconv.FormatBool(verbose), func(t *testing.T) {
			events := `{"type":"result","status":"replied","summary":"answer"}` + "\n"
			dir := fakeFreehand(t, events, 0, "")
			t.Setenv("TMPDIR", dir)
			args := []string{"freehand-run", "advise", "--resume", "s-1"}
			if verbose {
				args = append(args, "--verbose")
			}
			code, stdout, stderr := runAs(t, args, "review")
			_, after, _ := strings.Cut(stderr, "streaming events → ")
			log, _, _ := strings.Cut(after, "\n")
			if code != 0 || stdout != "answer\n" || !strings.HasPrefix(log, filepath.Join(dir, "freehand-run-")) ||
				readOr(t, log, "") != "progress on stderr\n"+events {
				t.Fatalf("run() = %d, stdout %q, stderr %q", code, stdout, stderr)
			}
			if strings.Contains(stderr, "progress on stderr") != verbose {
				t.Fatalf("verbose = %v, stderr = %q", verbose, stderr)
			}
		})
	}
}
