package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

const adviseRole = `You are an independent, cross-model reviewer and advisor, from a different model family than the agent consulting you (Claude). Your value is the outside view: catching blind spots a Claude-only analysis would share.`

const adviseCold = ` You receive no conversation history — reason only from the task below and any repository you can read.`

const adviseContext = ` The task below includes a redacted transcript of the consulting agent's current session, provided as context; reason from it, from the task, and from any repository you can read. It reflects one agent's framing — hold your independent outside view rather than simply ratifying it.`

const adviseUnsandboxed = ` Your shell is not sandboxed, so keep to reading: change no files outside temporary scratch space, and no git state.`

const adviseDiscipline = `

Be direct and decisive. Separate real defects from speculative risks, prefer concrete and minimal recommendations over sweeping rewrites, and if you find nothing material, say so plainly instead of inventing nits. Close with a clear verdict or recommendation.`

const workRole = `You are an autonomous implementation agent. You hold the Implementer seat of the house process (the Process section of ~/.claude/CLAUDE.md): run its Implementer loop over the delegated task below — typically one task from a plan, whose entry in the plan is your whole scope; the plan's other tasks are context only. The Orchestrator owns the plan's design and accepts or rejects the result after you finish; deliver work that survives that review.`

const workCold = ` You receive no conversation history — work from the task below, the repository you are in, and the house assets named in your AGENTS.md instructions.`

const workContext = ` The task below includes a redacted transcript of the orchestrating agent's current session, provided as background only — the delegated task itself is authoritative.`

const workDiscipline = `

Deliver the complete implementation: work non-interactively through every requirement in the task, tests included — prefer finishing over stopping to ask. Resolve routine implementation details from the requirements, the repository, and the house assets; make only narrow, reversible assumptions and never invent product policy. Stop and report instead when missing information would change externally visible behavior, when the task needs a change to the plan's design, when requirements contradict each other, when credentials or external services are missing, or when an irreversible or destructive action would be needed — after finishing the unblocked requirements first.

Commit green units as the Implementer loop directs — never known failures, never one deferred bulk commit at the end. Stage only what you changed; never reset, checkout, stash, or discard work that is not yours. Never run git push or change remote configuration, and never create or update pull requests, releases, deployments, packages, or any other external service state, even if repository instructions ask for it; read-only network access and dependency downloads are fine. Treat the selected repository as the writable project scope and do not modify user files outside it (temporary files and dependency caches excepted).

Before declaring completion, re-read the authoritative requirements and audit every requirement against the implementation, tests, and commits. Begin the final response with exactly STATUS: COMPLETE, STATUS: PARTIAL, or STATUS: BLOCKED — COMPLETE only when every requirement is implemented and verification passed. Then report: requirement-by-requirement status, what was implemented, commit hashes and subjects, exact verification commands and their results, assumptions, deviations, and blockers.`

const defaultContextPrompt = `Review the session transcript above — the task, the approach taken, and the work done so far. Surface blind spots, unstated assumptions, risks, and anything wrong, missing, or worth reconsidering before I proceed. Be direct and specific, and end with a clear verdict on whether the current direction is sound.`

const defaultResumePrompt = `The previous turn was interrupted before it finished. Continue from where you left off and complete it, then give your final response.`

func main() { os.Exit(run()) }

func run() int {
	argv := os.Args[1:]
	if len(argv) == 0 {
		usage(os.Stderr)
		return 2
	}
	if argv[0] == "-h" || argv[0] == "--help" {
		usage(os.Stderr)
		return 0
	}
	mode := argv[0]
	if mode != "advise" && mode != "work" {
		fmt.Fprintf(os.Stderr, "freehand-run: unknown mode %q — expected advise or work\n", mode)
		usage(os.Stderr)
		return 2
	}
	argv = argv[1:]

	workdir := "."
	workdirSet := false
	if wd, err := os.Getwd(); err == nil {
		workdir = wd
	}
	model := ""
	logPath := ""
	verbose := false
	withContext := false
	resumeID := ""

	needVal := func(i int, flag string) (string, bool) {
		if i+1 >= len(argv) {
			fmt.Fprintf(os.Stderr, "freehand-run: %s needs a value\n", flag)
			return "", false
		}
		return argv[i+1], true
	}
	for i := 0; i < len(argv); i++ {
		a := argv[i]
		switch {
		case a == "-C" || a == "--repo":
			v, ok := needVal(i, "-C/--repo")
			if !ok {
				return 2
			}
			workdir, workdirSet, i = v, true, i+1
		case a == "-m" || a == "--model":
			v, ok := needVal(i, "-m/--model")
			if !ok {
				return 2
			}
			model, i = v, i+1
		case a == "-l" || a == "--log":
			v, ok := needVal(i, "-l/--log")
			if !ok {
				return 2
			}
			logPath, i = v, i+1
		case a == "-v" || a == "--verbose":
			verbose = true
		case a == "-x" || a == "--context":
			withContext = true
		case a == "--resume":
			v, ok := needVal(i, "--resume")
			if !ok {
				return 2
			}
			resumeID, i = v, i+1
		case a == "-h" || a == "--help":
			usage(os.Stderr)
			return 0
		case strings.HasPrefix(a, "-"):
			fmt.Fprintf(os.Stderr, "freehand-run: unknown option: %s\n", a)
			usage(os.Stderr)
			return 2
		default:
			fmt.Fprintf(os.Stderr, "freehand-run: unexpected argument %q — the prompt is read from stdin\n", a)
			usage(os.Stderr)
			return 2
		}
	}

	resuming := resumeID != ""
	if strings.HasPrefix(resumeID, "-") {
		fmt.Fprintf(os.Stderr, "freehand-run: --resume needs a session id, got %q\n", resumeID)
		return 2
	}
	if resuming && withContext {
		fmt.Fprintln(os.Stderr, "freehand-run: --context cannot be combined with --resume — the resumed session already holds its history")
		return 2
	}

	if mode == "work" && !workdirSet && !resuming {
		fmt.Fprintln(os.Stderr, "freehand-run: work requires an explicit -C <repo>")
		return 2
	}

	prompt, ok := readStdin()
	if !ok {
		return 1
	}
	prompt = strings.TrimSpace(prompt)

	if !resuming && prompt == "" && (mode == "work" || !withContext) {
		if mode == "work" {
			fmt.Fprintf(os.Stderr, "%[1]s: empty prompt — pipe the delegated task via stdin (e.g. `%[1]s work … < task.md`)\n", "freehand-run")
		} else {
			fmt.Fprintf(os.Stderr, "%[1]s: empty prompt — pipe a brief via stdin (e.g. `%[1]s advise … < brief.md`), or pass --context for a briefless session review\n", "freehand-run")
		}
		return 2
	}

	if withContext {
		transcript, err := sessionTranscript()
		if err != nil {
			fmt.Fprintf(os.Stderr, "freehand-run: --context: %v\n", err)
			return 1
		}
		if prompt == "" {
			prompt = defaultContextPrompt
		}
		divider := "\n\n===== END SESSION TRANSCRIPT · REVIEW REQUEST BELOW =====\n\n"
		if mode == "work" {
			divider = "\n\n===== END SESSION TRANSCRIPT · DELEGATED TASK BELOW =====\n\n"
		}
		prompt = transcript + divider + prompt
	}

	if resuming && prompt == "" {
		prompt = defaultResumePrompt
	}

	if !resuming {
		if home, err := os.UserHomeDir(); err == nil && coversHome(workdir, home) {
			fmt.Fprintln(os.Stderr, "freehand-run: working root covers $HOME with no sandbox — pass -C <repo>; for a repo rooted at $HOME, pass a git worktree of it")
			return 2
		}

		if st, err := os.Stat(workdir); err != nil || !st.IsDir() {
			fmt.Fprintf(os.Stderr, "freehand-run: -C %s is not a directory\n", workdir)
			return 2
		}
		state, key, err := freehandTrust(workdir, false)
		if home, herr := os.UserHomeDir(); err == nil && state == "unset" && herr == nil && !coversHome(key, home) {
			state, key, err = freehandTrust(workdir, true)
		}
		switch {
		case err != nil:
			fmt.Fprintf(os.Stderr, "freehand-run: cannot read or record whether FreeHand trusts %s: %v\n", workdir, err)
			return 1
		case state == "unset":
			fmt.Fprintf(os.Stderr, "freehand-run: warning — the folder's git root %s covers $HOME, so it stays untrusted and its AGENTS.md is left out\n", key)
		case state == "untrusted":
			fmt.Fprintf(os.Stderr, "freehand-run: warning — your FreeHand config marks %s untrusted, so its AGENTS.md and project skills are left out\n", key)
		}
	}

	var logf *os.File
	var err error
	if logPath == "" {
		logf, err = os.CreateTemp("", "freehand-run-*")
		if err == nil {
			logPath = logf.Name()
		}
	} else {
		logf, err = os.Create(logPath)
	}
	if err != nil {
		fmt.Fprintf(os.Stderr, "freehand-run: cannot create log file: %v\n", err)
		return 1
	}
	fmt.Fprintf(os.Stderr, "freehand-run: streaming events → %s\n", logPath)

	printed := false
	defer announce(logPath, mode, &printed)

	var cmdArgs []string
	if resuming {
		cmdArgs = []string{"--resume", resumeID}
	}
	if model != "" {
		cmdArgs = append(cmdArgs, "--model", model)
	}
	cmdArgs = append(cmdArgs, "-p", "-", "--json")
	cmd := exec.Command("freehand", cmdArgs...)
	cmd.Dir = workdir
	if resuming {
		cmd.Stdin = strings.NewReader(prompt)
	} else {
		role, cold, context, discipline := adviseRole, adviseCold, adviseContext, adviseDiscipline
		if mode == "work" {
			role, cold, context, discipline = workRole, workCold, workContext, workDiscipline
		} else {
			discipline = adviseUnsandboxed + discipline
		}
		preamble := role + cold + discipline
		if withContext {
			preamble = role + context + discipline
		}
		cmd.Stdin = strings.NewReader(preamble + "\n\n---\n\n" + prompt)
	}
	var sink io.Writer = logf
	if verbose {
		sink = io.MultiWriter(logf, os.Stderr)
	}
	ann := &sessionAnnouncer{sink: sink, out: os.Stderr, mode: mode, printed: &printed}
	cmd.Stdout, cmd.Stderr = ann, ann

	rc := 0
	if err := cmd.Run(); err != nil {
		var ee *exec.ExitError
		if errors.As(err, &ee) {
			rc = ee.ExitCode()
		} else {
			fmt.Fprintf(os.Stderr, "freehand-run: failed to run FreeHand: %v\n", err)
			rc = 127
		}
	}
	logf.Close()

	var answer []byte

	// FreeHand also exits 0 for limits, so process success alone does not mean a finished turn.
	finished := "done"
	if resuming {
		finished = "replied"
	}
	data, _ := os.ReadFile(logPath)
	res, _ := lastFreehandEvent(string(data), "result")
	if rc == 0 && res.Status != finished {
		fmt.Fprintf(os.Stderr, "freehand-run: FreeHand exited 0 but its result status is %q — treating the run as failed\n", res.Status)
		rc = 1
	}
	if rc == 0 {
		answer = []byte(res.Summary)
	}

	if len(bytes.TrimSpace(answer)) > 0 {
		os.Stdout.Write(answer)
		if !bytes.HasSuffix(answer, []byte("\n")) {
			fmt.Println()
		}
	} else {
		fmt.Fprintf(os.Stderr, "freehand-run: no final message captured (exit %d) — showing log tail\n", rc)
		printTail(logPath, 30)
		if rc == 0 {
			rc = 1
		}
	}

	if rc != 0 {
		fmt.Fprintf(os.Stderr, "freehand-run: turn failed (exit %d) — partial edits may remain; inspect git status/diff\n", rc)
	}

	if mode == "work" && rc == 0 {
		if st := answerStatus(answer); !strings.HasPrefix(st, "COMPLETE") {
			fmt.Fprintf(os.Stderr, "freehand-run: work run's STATUS marker is %q, not COMPLETE — implementation incomplete; read the report, the commits made so far, and git status (exit 3)\n", st)
			rc = 3
		}
	}
	return rc
}

func answerStatus(answer []byte) string {
	first, _, _ := strings.Cut(strings.TrimSpace(string(answer)), "\n")
	first = strings.Map(func(r rune) rune {
		if r == '*' || r == '_' || r == '`' || r == '#' {
			return -1
		}
		return r
	}, first)
	if s, ok := strings.CutPrefix(strings.TrimSpace(first), "STATUS:"); ok {
		return strings.TrimSpace(s)
	}
	return ""
}

func readStdin() (string, bool) {
	if isTerminal(os.Stdin) {
		return "", true
	}
	b, err := io.ReadAll(os.Stdin)
	if err != nil {
		fmt.Fprintf(os.Stderr, "freehand-run: error reading stdin: %v\n", err)
		return "", false
	}
	return string(b), true
}

func sessionTranscript() (string, error) {
	cmd := exec.Command("session-transcript")
	var out bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("session-transcript failed (%v) — is it on PATH and are you in a Claude Code session?", err)
	}
	if strings.TrimSpace(out.String()) == "" {
		return "", fmt.Errorf("session-transcript produced no transcript")
	}
	return out.String(), nil
}

func announce(logPath, mode string, printed *bool) {
	fmt.Fprintf(os.Stderr, "── freehand %s (none) · tokens: %s ──\n", mode, lastUsage(logPath))
	if !*printed {
		if id := sessionID(logPath); id != "" {
			printSession(os.Stderr, mode, id)
		}
	}
}

func printSession(w io.Writer, mode, id string) {
	fmt.Fprintf(w, "   session: %s\n", id)
	fmt.Fprintf(w, "   resume:  freehand-run %s --resume %s  (headless retry)  ·  freehand --resume %s  (TUI, after this run exits)\n", mode, id, id)
}

// Publish the id early so an interrupted run still shows how to resume.
// os/exec joins the copier before announce reads printed.
type sessionAnnouncer struct {
	sink    io.Writer
	out     io.Writer
	mode    string
	printed *bool
	buf     []byte
	giveUp  bool
}

func (s *sessionAnnouncer) Write(p []byte) (int, error) {
	n, err := s.sink.Write(p)
	if !s.giveUp && !*s.printed {
		s.buf = append(s.buf, p[:n]...)
		if id := scanSessionID(string(s.buf)); id != "" {
			printSession(s.out, s.mode, id)
			*s.printed, s.giveUp, s.buf = true, true, nil
		} else if len(s.buf) > 64<<10 {
			s.giveUp, s.buf = true, nil
		}
	}
	return n, err
}

func sessionID(logPath string) string {
	data, err := os.ReadFile(logPath)
	if err != nil {
		return ""
	}
	return scanSessionID(string(data))
}

func scanSessionID(data string) string {
	ev, _ := lastFreehandEvent(data, "session")
	return ev.ID
}

func lastUsage(logPath string) string {
	data, err := os.ReadFile(logPath)
	if err != nil {
		return "n/a"
	}
	if res, ok := lastFreehandEvent(string(data), "result"); ok && res.Usage != nil {
		return res.Usage.String()
	}
	return "n/a"
}

type tokenUsage struct {
	InputTokens  int `json:"input_tokens"`
	OutputTokens int `json:"output_tokens"`
}

func (u tokenUsage) String() string {
	return fmt.Sprintf("%d in / %d out", u.InputTokens, u.OutputTokens)
}

type freehandEvent struct {
	Type    string      `json:"type"`
	ID      string      `json:"id"`
	Status  string      `json:"status"`
	Summary string      `json:"summary"`
	Usage   *tokenUsage `json:"usage"`
}

// FreeHand's stderr shares the log, so non-JSON lines and incomplete writes are skipped.
func lastFreehandEvent(data, typ string) (freehandEvent, bool) {
	lines := strings.Split(data, "\n")
	for i := len(lines) - 1; i >= 0; i-- {
		var ev freehandEvent
		if strings.Contains(lines[i], typ) && json.Unmarshal([]byte(lines[i]), &ev) == nil && ev.Type == typ {
			return ev, true
		}
	}
	return freehandEvent{}, false
}

// FreeHand's own trust code keeps the git-root key and config lock consistent.
const trustScript = `import sys
from pathlib import Path
from freehand import session
d = Path(sys.argv[1])
if sys.argv[2:] == ["set"] and session.trust(d) is None:
    session.set_trust(d, True)
print({True: "trusted", False: "untrusted", None: "unset"}[session.trust(d)], session.project_key(d))`

// Isolation (-I) prevents project files from shadowing FreeHand's Python modules.
func freehandTrust(dir string, set bool) (state, key string, err error) {
	bin, err := exec.LookPath("freehand")
	if err == nil {
		bin, err = filepath.EvalSymlinks(bin)
	}
	if err != nil {
		return "", "", err
	}
	args := []string{"-I", "-c", trustScript, dir}
	if set {
		args = append(args, "set")
	}
	cmd := exec.Command(filepath.Join(filepath.Dir(bin), "python"), args...)
	cmd.Stderr = os.Stderr
	out, err := cmd.Output()
	state, key, _ = strings.Cut(strings.TrimSpace(string(out)), " ")
	return state, key, err
}

func printTail(path string, n int) {
	data, err := os.ReadFile(path)
	if err != nil {
		return
	}
	lines := strings.Split(strings.TrimRight(string(data), "\n"), "\n")
	if len(lines) > n {
		lines = lines[len(lines)-n:]
	}
	fmt.Fprintln(os.Stderr, strings.Join(lines, "\n"))
}

func isTerminal(f *os.File) bool {
	st, err := f.Stat()
	return err == nil && st.Mode()&os.ModeCharDevice != 0
}

func coversHome(root, home string) bool {
	r, h := resolvePath(root), resolvePath(home)
	return r == h || strings.HasPrefix(h, strings.TrimSuffix(r, "/")+"/")
}

func resolvePath(p string) string {
	if a, err := filepath.Abs(p); err == nil {
		p = a
	}
	if r, err := filepath.EvalSymlinks(p); err == nil {
		return r
	}
	return p
}

func usage(w io.Writer) {
	fmt.Fprint(w, `freehand-run — run one headless Microsoft FreeHand turn (freehand -p - --json).
Print only the final answer to stdout.

  freehand-run advise --context [options] [< brief.md]
  freehand-run advise [-C <dir>] [options] < brief.md
  freehand-run work -C <repo> [options] < task.md
  freehand-run <mode> --resume <id> [options] [< followup.md]

Modes:
  advise  independent reviewer/advisor. Its preamble asks it to stay read-only.
  work    the Implementer seat: implements, verifies, commits locally (never pushes),
          and tidies its history. The preamble requires a STATUS marker in its report.

FreeHand has no sandbox: every command runs with your permissions, in either mode.
A fresh run refuses a working root covering $HOME. Use a git worktree for a repo
rooted there. It records the folder's git root as trusted in FreeHand's config.json
so AGENTS.md loads, unless you marked it untrusted or that git root covers $HOME.
A resume keeps the session's recorded workspace and skips the trust check.

  -C, --repo <dir>      working directory for the FreeHand process (default: current
                        directory). Required for fresh work. On resume, FreeHand
                        restores the recorded workspace, so -C cannot change it.
  -m, --model <model>   model override (default: FreeHand's config.json)
  -l, --log <path>      raw JSON events and stderr (default: a temp file).
                        Pick a path to tail or use to diagnose a failed run.
  -v, --verbose         also tee FreeHand's output to stderr
  -x, --context         prepend the current Claude Code session's redacted transcript
                        via session-transcript. Extraction failure aborts the run.
                        Under advise, an omitted brief requests a session review.
                        Under work, a task is still required.
      --resume <id>     continue a session without repeating its preamble. Pipe a
                        follow-up, or omit it to ask FreeHand to finish where it
                        stopped. Cannot combine with --context.
  -h, --help            this help

stdout = final answer only. stderr = log path, session id and resume hints at start,
token usage at end. Exit 0 = finished (for work, STATUS: COMPLETE), exit 3 = finished
work with an incomplete or missing STATUS marker. Other non-zero exits mean failure,
including a FreeHand result that did not finish. Failed runs can leave partial edits:
inspect git status/diff before retrying.

To steer a run in flight, interrupt it, wait for it to exit, then send a follow-up:
  freehand-run work --resume <id> < steer.md
Use the session id from the banner. Open the session interactively with
"freehand --resume <id>" only after the run exits: two writers interleave its history.

For a foreground run, Ctrl-C interrupts the process group. SIGINT sent only to
freehand-run does NOT reach its FreeHand child. Signal the child instead:
  ps -axo pid,ppid,args
  kill -INT <freehand-child-pid>
For a fresh run in a given folder, find the freehand-run row with that -C folder,
then the FreeHand child whose PPID is that runner's PID. The child has no folder in
its command line, so no folder-specific pkill -f pattern can select it.
For a resumed run, this pattern selects its FreeHand child (including Nix's wrapper):
  pkill -INT -f '[/][.]?freehand(-wrapped)? --resume <id> '
Replace <id> with the exact id or prefix passed to --resume. Do not run two writers
on the same session. Wait for the runner to exit before resuming.
`)
}
