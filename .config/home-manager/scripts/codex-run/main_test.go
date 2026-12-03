package main

import (
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
)

func checkShippingSkillsDisabled(t *testing.T, arguments string) {
	t.Helper()
	want := "\n--config\n" + `skills.config=[{name="pr",enabled=false},{name="address",enabled=false},{name="upstream",enabled=false}]` + "\n"
	if !strings.Contains(arguments, want) || strings.Count(arguments, "\n--config\nskills.config=") != 1 {
		t.Fatalf("codex arguments:%swant exactly one shipping skills override", arguments)
	}
}

func TestRunUsesStatelessContextLimitOverrides(t *testing.T) {
	tmp := t.TempDir()
	argsPath := filepath.Join(tmp, "args")
	logPath := filepath.Join(tmp, "events.jsonl")
	fakeCodex := filepath.Join(tmp, "codex")
	script := `#!/bin/sh
previous=
for argument do
	printf '%s\n' "$argument" >> "$CODEX_ARGS_FILE"
	if [ "$previous" = "--output-last-message" ]; then
		printf 'STATUS: COMPLETE\n' > "$argument"
	fi
	previous=$argument
done
printf '%s\n' '{"type":"turn.completed","usage":{"input_tokens":1,"output_tokens":1}}'
`
	if err := os.WriteFile(fakeCodex, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("CODEX_ARGS_FILE", argsPath)
	t.Setenv("PATH", tmp+string(os.PathListSeparator)+os.Getenv("PATH"))

	prompt, err := os.CreateTemp(tmp, "prompt")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := prompt.WriteString("review this"); err != nil {
		t.Fatal(err)
	}
	if _, err := prompt.Seek(0, 0); err != nil {
		t.Fatal(err)
	}
	previousArgs, previousStdin := os.Args, os.Stdin
	os.Args, os.Stdin = []string{"codex-run", "work", "-C", tmp, "-l", logPath}, prompt
	t.Cleanup(func() {
		os.Args, os.Stdin = previousArgs, previousStdin
		prompt.Close()
	})

	if code := run(); code != 0 {
		t.Fatalf("run() = %d, want 0", code)
	}
	got, err := os.ReadFile(argsPath)
	if err != nil {
		t.Fatal(err)
	}
	arguments := "\n" + string(got)
	checkShippingSkillsDisabled(t, arguments)
	want := "\n--config\nmodel_context_window=272000\n--config\nmodel_auto_compact_token_limit=240000\n"
	if !strings.Contains(arguments, want) || strings.Contains(arguments, "\n--profile\n") {
		t.Fatalf("codex arguments:\n%s\nwant context-limit overrides without --profile", got)
	}
}

// TestSessionAnnouncerPrintsEarlyAndForwardsVerbatim pins the crash-robustness fix: the watcher
// must surface the session id the moment thread.started flows past — even when that event is split
// across two writes — while forwarding every byte to the log unchanged. A corrupted log or a
// missed id would defeat the resume feature.
func TestSessionAnnouncerPrintsEarlyAndForwardsVerbatim(t *testing.T) {
	var log, banner strings.Builder
	printed := false
	ann := &sessionAnnouncer{sink: &log, out: &banner, mode: "advise", printed: &printed}

	stream := `{"type":"thread.started","thread_id":"sess-xyz"}` + "\n" +
		`{"type":"turn.completed","usage":{"input_tokens":1,"output_tokens":1}}` + "\n"
	// Split mid thread.started line: the first chunk carries the type marker but not yet the id,
	// so it must NOT print — the id only becomes parseable once the second chunk completes the line.
	cut := 30
	if _, err := ann.Write([]byte(stream[:cut])); err != nil {
		t.Fatal(err)
	}
	if printed {
		t.Fatal("printed on a partial thread.started line (no id yet); want no print until the line completes")
	}
	if _, err := ann.Write([]byte(stream[cut:])); err != nil {
		t.Fatal(err)
	}

	if log.String() != stream {
		t.Fatalf("log = %q, want the stream forwarded verbatim %q", log.String(), stream)
	}
	if !printed {
		t.Fatal("session id never printed after thread.started completed")
	}
	b := banner.String()
	if !strings.Contains(b, "session: sess-xyz") {
		t.Fatalf("banner = %q, want it to name the session id", b)
	}
	if !strings.Contains(b, "codex-run advise --resume sess-xyz") {
		t.Fatalf("banner = %q, want the ready-to-run headless resume command", b)
	}
	// A later chunk (more of the same stream) must not reprint.
	before := banner.Len()
	if _, err := ann.Write([]byte(`{"type":"item.completed"}` + "\n")); err != nil {
		t.Fatal(err)
	}
	if banner.Len() != before {
		t.Fatalf("banner grew on a later write (%q) — the session id must print exactly once", banner.String()[before:])
	}
}

// TestRunResumeBuildsResumeCommand pins the resume path: it must invoke `codex exec resume
// <id>`, drop the flags resume rejects (-C/--sandbox/--color), and send only the follow-up
// prompt — never the preamble, which the resumed session already holds in its history.
func TestRunResumeBuildsResumeCommand(t *testing.T) {
	tmp := t.TempDir()
	argsPath := filepath.Join(tmp, "args")
	stdinPath := filepath.Join(tmp, "stdin")
	logPath := filepath.Join(tmp, "events.jsonl")
	fakeCodex := filepath.Join(tmp, "codex")
	script := `#!/bin/sh
previous=
for argument do
	printf '%s\n' "$argument" >> "$CODEX_ARGS_FILE"
	if [ "$previous" = "--output-last-message" ]; then
		printf 'resumed answer\n' > "$argument"
	fi
	previous=$argument
done
cat > "$CODEX_STDIN_FILE"
printf '%s\n' '{"type":"thread.started","thread_id":"abc-123"}'
printf '%s\n' '{"type":"turn.completed","usage":{"input_tokens":1,"output_tokens":1}}'
`
	if err := os.WriteFile(fakeCodex, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("CODEX_ARGS_FILE", argsPath)
	t.Setenv("CODEX_STDIN_FILE", stdinPath)
	t.Setenv("PATH", tmp+string(os.PathListSeparator)+os.Getenv("PATH"))

	prompt, err := os.CreateTemp(tmp, "prompt")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := prompt.WriteString("please continue"); err != nil {
		t.Fatal(err)
	}
	if _, err := prompt.Seek(0, 0); err != nil {
		t.Fatal(err)
	}
	previousArgs, previousStdin := os.Args, os.Stdin
	os.Args, os.Stdin = []string{"codex-run", "advise", "--resume", "abc-123", "-l", logPath}, prompt
	t.Cleanup(func() {
		os.Args, os.Stdin = previousArgs, previousStdin
		prompt.Close()
	})

	if code := run(); code != 0 {
		t.Fatalf("run() = %d, want 0", code)
	}
	got, err := os.ReadFile(argsPath)
	if err != nil {
		t.Fatal(err)
	}
	arguments := "\n" + string(got)
	checkShippingSkillsDisabled(t, arguments)
	if !strings.Contains(arguments, "\nexec\nresume\nabc-123\n") {
		t.Fatalf("codex arguments:\n%s\nwant `exec resume abc-123`", got)
	}
	for _, forbidden := range []string{"\n-C\n", "\n--sandbox\n", "\n--color\n"} {
		if strings.Contains(arguments, forbidden) {
			t.Fatalf("codex arguments:\n%s\nresume must not pass %q (rejected by `exec resume`)", got, strings.TrimSpace(forbidden))
		}
	}
	stdin, err := os.ReadFile(stdinPath)
	if err != nil {
		t.Fatal(err)
	}
	if strings.TrimSpace(string(stdin)) != "please continue" {
		t.Fatalf("codex stdin = %q, want only the follow-up prompt (no preamble re-injected)", stdin)
	}
}

// fakeFreehand lays out a FreeHand tool environment as uv does: freehand and python in one bin
// directory, and only a symlink to freehand on PATH. Both record their arguments in the returned
// dir; freehand also records its working directory and stdin, then prints events and exits with
// exit. python answers the trust probe with trust ("<state> <key>"), a "set" call with "trusted
// <key>", and fails when trust is empty.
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

// runAs calls run() with args as os.Args and stdin piped in, and returns its exit code and stdout.
func runAs(t *testing.T, args []string, stdin string) (int, string) {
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
	previousArgs, previousStdin, previousStdout := os.Args, os.Stdin, os.Stdout
	os.Args, os.Stdin, os.Stdout = args, in, out
	defer func() { os.Args, os.Stdin, os.Stdout = previousArgs, previousStdin, previousStdout }()
	code := run()
	got, err := os.ReadFile(outPath)
	if err != nil {
		t.Fatal(err)
	}
	return code, string(got)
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

// TestFreehandRun pins freehand-run's contract against codex-run's: the brief goes to `freehand
// -p - --json` with the mode's preamble, a fresh run first trusts its folder through FreeHand's
// own Python unless that would trust $HOME, stdout carries only a finished result's summary, and
// FreeHand's exit codes pass through, except that an exit 0 without a finished result fails.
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
		trust      string // the trust probe's answer, "<state> <key>"; "" makes python fail
		wantCode   int
		wantStdout string
		wantArgs   string // "" when freehand must not run
		wantPrompt string // a substring of freehand's stdin
		wantCalls  string // the python calls, one line each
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
			code, stdout := runAs(t, args, tc.stdin)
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
				if stdin != tc.stdin {
					t.Fatalf("freehand stdin = %q, want only the follow-up %q", stdin, tc.stdin)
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

// TestFreehandSessionBanner pins the early session banner on FreeHand's opening event: it must
// name freehand-run's headless resume and FreeHand's own interactive one.
func TestFreehandSessionBanner(t *testing.T) {
	previousArgs := os.Args
	os.Args = []string{"freehand-run"}
	t.Cleanup(func() { os.Args = previousArgs })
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
