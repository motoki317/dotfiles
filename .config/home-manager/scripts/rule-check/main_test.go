package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestMain(m *testing.M) {
	if os.Getenv("TEST_RULE_CHECK") == "1" {
		if hook := filepath.Base(os.Args[0]); hook == "commit-msg" || hook == "pre-commit" {
			os.Args = append([]string{os.Args[0], hook}, os.Args[1:]...)
		}
		if os.Getenv("TEST_ALLOW_WORD") == "1" {
			allow["/no-such-skill"] = true
		}
		main()
		return
	}
	os.Exit(m.Run())
}

const rubric = ".claude/skills/quality-review/rubric.md"
const entry = ".claude/skills/quality-review/SKILL.md"
const vendor = ".agents/skills/agent-browser/SKILL.md"
const script = ".claude/skills/pr/scripts/test"
const dead = "~/.claude/refs/no-such-file.md"
const linked = ".claude/skills/agent-browser"

func write(t *testing.T, dir, p, text string) {
	t.Helper()
	p = filepath.Join(dir, p)
	if err := os.MkdirAll(filepath.Dir(p), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(text), 0644); err != nil {
		t.Fatal(err)
	}
}

func command(t *testing.T, dir, name string, args ...string) (string, string) {
	t.Helper()
	cmd := exec.Command(name, args...)
	cmd.Dir = dir
	var stderr strings.Builder
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("%s %v: %v: %s", name, args, err, stderr.String())
	}
	return string(out), stderr.String()
}

func repoGit(t *testing.T, dir string, args ...string) string {
	t.Helper()
	out, _ := command(t, dir, "git", args...)
	return strings.TrimSpace(out)
}

func exe(t *testing.T) string {
	t.Helper()
	p, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func repo(t *testing.T) string {
	t.Helper()
	d := t.TempDir()
	for _, v := range os.Environ() {
		k, _, _ := strings.Cut(v, "=")
		if strings.HasPrefix(k, "GIT_") {
			t.Setenv(k, os.Getenv(k))
			os.Unsetenv(k)
		}
	}
	t.Setenv("HOME", t.TempDir())
	t.Setenv("GIT_AUTHOR_DATE", "2001-01-01T00:00:00Z")
	t.Setenv("GIT_COMMITTER_DATE", os.Getenv("GIT_AUTHOR_DATE"))
	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")
	t.Setenv("GIT_CONFIG_GLOBAL", os.DevNull)
	t.Setenv("TEST_RULE_CHECK", "1")
	repoGit(t, d, "init", "-q")
	repoGit(t, d, "config", "user.name", "Test")
	repoGit(t, d, "config", "user.email", "t@example.invalid")
	for _, p := range []string{rubric, entry, vendor, script, ".claude/CLAUDE.md", ".claude/META.md", ".claude/agents/reviewer.md", ".claude/refs/ref.md", ".claude/probes.md"} {
		write(t, d, p, "clean\n")
	}
	write(t, d, ".gitignore", ".claude/projects/\n")
	if err := os.Symlink("../../"+filepath.Dir(vendor), filepath.Join(d, linked)); err != nil {
		t.Fatal(err)
	}
	repoGit(t, d, "add", ".")
	repoGit(t, d, "commit", "-qm", "fixture")
	return d
}

func warnings(t *testing.T, out string, want ...string) {
	t.Helper()
	lines := strings.Split(strings.TrimSuffix(out, "\n"), "\n")
	if out == "" {
		lines = nil
	}
	if len(lines) != len(want) {
		t.Fatalf("want %q; got %q", want, out)
	}
	for i, w := range want {
		if !strings.HasPrefix(lines[i], "rule-check: warning: ") || !strings.Contains(lines[i], w) {
			t.Fatalf("want warning containing %q; got %q", w, lines[i])
		}
	}
}

func check(t *testing.T, d string, args ...string) string {
	t.Helper()
	out, stderr := command(t, d, exe(t), args...)
	if out != "" {
		t.Fatalf("unexpected stdout: %q", out)
	}
	return stderr
}

func TestPointerForms(t *testing.T) {
	d := repo(t)
	repoGit(t, d, "config", "color.ui", "always")
	repoGit(t, d, "config", "grep.column", "true")
	head := repoGit(t, d, "rev-parse", "--short", "HEAD")
	orphan := repoGit(t, d, "commit-tree", "HEAD^{tree}", "-m", "other")[:12]
	drift := func(p, text string, want ...string) {
		t.Helper()
		write(t, d, p, text+"\n")
		repoGit(t, d, "add", p)
		warnings(t, check(t, d, "pre-commit"), want...)
		repoGit(t, d, "restore", "-SW", "--source=HEAD", p)
	}
	for _, text := range []string{
		"`/.claude/CLAUDE.md`", `cat "/.claude/CLAUDE.md"`, "/.claude/CLAUDE.md is",
		"See /.claude/CLAUDE.md.",
		"(/.claude/CLAUDE.md)",
		"FILE=/.claude/CLAUDE.md",
	} {
		drift(rubric, text, "/.claude/CLAUDE.md lacks its home")
	}
	for _, home := range []string{"~", "$HOME", "${HOME}"} {
		drift(rubric, `cat "`+home+dead[1:]+`"`, home+dead[1:]+" is not a tracked path")
	}
	for _, p := range []string{".claude/CLAUDE.md", ".claude/probes.md", ".claude/META.md", ".claude/agents/reviewer.md", ".claude/refs/ref.md", vendor, script} {
		drift(p, dead, p+":1: "+dead+" is not a tracked path")
	}
	for _, text := range []string{
		"/no-such-skill runs first.",
		"Run `/no-such-skill`.",
		"Run `/no-such-skill arg`.",
		"Run /no-such-skill.",
		"Run /no-such-skill",
		"Run /no-such-skill, then check.",
	} {
		drift(rubric, text, "/no-such-skill is not a skill")
	}
	drift(".claude/META.md", "/no-such-skill", "/no-such-skill is not a skill")
	for _, text := range []string{"codex-run", "Cold-read", "cold-reads"} {
		drift(rubric, text, "is a retired name")
	}
	drift(".claude/META.md", "codex-run")
	for _, text := range []string{"commit 9fb5dbd", "commit 1a2b3c4", "commit `1a2b3c4`", "git log 23dd4b5.." + orphan} {
		drift(rubric, text, "is not an ancestor")
	}
	drift(".claude/META.md", "commit 9fb5dbd", "is not an ancestor")
	drift(rubric, "commit "+head)
	drift(rubric, "perl -i -pe 's/\\s+/ /g' file.txt && perl -ne 'print if /foo*/i' file.txt\n"+
		`cp "$HOME"/.claude/settings.json "$tmp"/out && cd "$(git rev-parse --show-toplevel)/.claude"`+"\n"+
		"Compare `<worktree>/.claude/CLAUDE.md` with `!/.claude/scripts`.\n"+
		"日本語/english で書く。 See [the guide](/guide) and `/tmp/out`.\n"+
		"ssh-keygen -t ed25519 && git show 1a2b3c4 && echo deadbeef12\n"+
		"MIT, commit 6b78e9f4e46c75d1697d837e51f07c2692e60b24.\n"+
		"See /no-such-skill.json for the schema.\n"+
		"The commit facade is six hex letters.")
	drift(script, "cd /tmp # GET /health")
	drift(rubric, "Run /agent-browser. Read ~/.claude/rules and ~/.claude/skills/quality-review/...")
	t.Setenv("TEST_ALLOW_WORD", "1")
	drift(rubric, "`/no-such-skill`")
}

func TestIndex(t *testing.T) {
	d := repo(t)
	sub := filepath.Join(d, ".claude")
	warnings(t, check(t, d))
	warnings(t, check(t, sub, "pre-commit"))
	write(t, d, rubric, dead)
	warnings(t, check(t, d))
	write(t, d, ".claude/projects/x", "")
	repoGit(t, d, "mv", ".claude/agents/reviewer.md", ".claude/agents/new.md")
	repoGit(t, d, "rm", "--cached", entry)
	write(t, d, rubric, "/quality-review /agent-browser\n~/.claude/projects/x ~/.claude/agents/reviewer.md ~/.claude/agents/new.md ~/.claude/skills/quality-review\n")
	repoGit(t, d, "add", rubric)
	warnings(t, check(t, sub), "/quality-review is not a skill", "~/.claude/projects/x is not a tracked path", "~/.claude/agents/reviewer.md is not a tracked path")
	t.Setenv("GIT_DIR", filepath.Join(d, "missing"))
	warnings(t, check(t, d), "check could not run: git")
}

func TestProbes(t *testing.T) {
	d := repo(t)
	msg := func(body string, want ...string) {
		t.Helper()
		write(t, d, "msg", body+"\n")
		warnings(t, check(t, d, "commit-msg", "msg"), want...)
	}
	stage := func(p string) {
		repoGit(t, d, "reset", "--hard", "-q")
		write(t, d, p, "edit")
		repoGit(t, d, "add", p)
	}
	stage(".claude/CLAUDE.md")
	msg("docs: x", "last paragraph")
	stage(".claude/META.md")
	msg("docs: x")
	write(t, d, entry, "unstaged")
	msg("docs: x")
	repoGit(t, d, "mv", entry, ".claude/refs/renamed.md")
	msg("docs: x", "last paragraph")
	stage(vendor)
	msg("docs: x", "last paragraph")
	stage(entry)
	for _, body := range []string{
		"docs: x",
		"docs: x\n\nProbes: none (test)\n\nCo-Authored-By: A <a@example.invalid>",
		"docs: x\n\nProbes:",
		"docs: x\n\nProbes: a 1/1,\nb 2/2\nCo-Authored-By: A <a@example.invalid>",
		"amend! docs: x\n\ndocs: y",
		"squash! docs: x\n\ndocs: y",
	} {
		msg(body, "on one line")
	}
	msg("docs: x\n\n---\n\nProbes: none (test)\nCo-Authored-By: A <a@example.invalid>")
	msg("fixup! docs: x")
}

func TestWorktreeHooks(t *testing.T) {
	d := repo(t)
	wt := filepath.Join(t.TempDir(), "wt")
	repoGit(t, d, "worktree", "add", "-q", "--detach", wt)
	hooks := t.TempDir()
	for _, hook := range []string{"pre-commit", "commit-msg"} {
		if err := os.Symlink(exe(t), filepath.Join(hooks, hook)); err != nil {
			t.Fatal(err)
		}
	}
	repoGit(t, d, "config", "core.hooksPath", hooks)
	write(t, d, rubric, "/primary-only")
	repoGit(t, d, "add", rubric)
	write(t, wt, entry, "/linked-only\n"+dead)
	repoGit(t, wt, "add", entry)
	_, out := command(t, wt, "git", "commit", "-qm", "docs: x")
	warnings(t, out, "/linked-only is not a skill", dead+" is not a tracked path", "last paragraph")
	write(t, wt, entry, "no drift")
	repoGit(t, wt, "add", entry)
	_, out = command(t, wt, "git", "commit", "-qm", "docs: x\n\nProbes: none (test)\nCo-Authored-By: A <a@example.invalid>")
	warnings(t, out)
}
