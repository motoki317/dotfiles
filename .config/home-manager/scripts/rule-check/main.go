package main

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"regexp"
	"strings"
)

const history = ".claude/META.md"

var rules = []string{".claude/CLAUDE.md", ".claude/probes.md", history, ".claude/agents", ".claude/refs", ".claude/skills", ".agents/skills"}
var allow = map[string]bool{"~/.claude/rules": true, "/dataviz": true}
var retired = regexp.MustCompile(`(?i)codex-run|codex-work|codex-advise|freehand-run|freehand-work|freehand-advise|cold-read`)
var homePath = regexp.MustCompile("(?:(~|\\$HOME|\\$\\{HOME\\})|(?:^|[\\s`(=])[\"']?)/\\.claude((?:/[\\w.-]+)*)")
var skill = regexp.MustCompile("(?:^|[\\s`])/([a-z][a-z0-9-]*)")
var skillEnd = regexp.MustCompile("^(?:`|[.,;:)]*(?:\\s|$))")
var hashWord = regexp.MustCompile(`(?i)\b[0-9a-f]{7,12}\b`)
var citation = regexp.MustCompile("(?i)\\bcommits?\\s+`?$")
var trailer = regexp.MustCompile(`(?im)^Probes:[\t \r\f]*\S`)

func git(args ...string) (string, error) {
	out, err := exec.Command("git", args...).Output()
	if err != nil {
		return "", fmt.Errorf("git %s: %w", strings.Join(args, " "), err)
	}
	return string(out), nil
}

func status(err error) int {
	var e *exec.ExitError
	if errors.As(err, &e) {
		return e.ExitCode()
	}
	return -1
}

func warn(format string, args ...any) {
	fmt.Fprintf(os.Stderr, "rule-check: warning: "+format+"\n", args...)
}

func main() {
	if err := run(os.Args[1:]); err != nil {
		warn("check could not run: %v", err)
	}
}

func run(args []string) error {
	var message string
	switch {
	case len(args) == 0, len(args) == 1 && args[0] == "pre-commit":
	case len(args) == 2 && args[0] == "commit-msg":
		var err error
		message, err = filepath.Abs(args[1])
		if err != nil {
			return err
		}
	default:
		return errors.New("usage: rule-check [pre-commit | commit-msg <file>]")
	}
	root, err := git("rev-parse", "--show-toplevel")
	if err != nil {
		return err
	}
	if err = os.Chdir(strings.TrimSuffix(root, "\n")); err != nil {
		return err
	}
	if message != "" {
		return probes(message)
	}
	return pointers()
}

type index struct {
	tracked, skills map[string]bool
	ancestry        map[string]relationship
}

func pointers() error {
	paths, err := git("ls-files", "-z", "--", ".claude")
	if err != nil {
		return err
	}
	idx := index{map[string]bool{}, map[string]bool{}, map[string]relationship{}}
	for _, p := range strings.Split(strings.TrimSuffix(paths, "\x00"), "\x00") {
		if name, ok := strings.CutPrefix(p, ".claude/skills/"); ok {
			name = strings.TrimSuffix(name, "/SKILL.md")
			if !strings.Contains(name, "/") {
				idx.skills[name] = true
			}
		}
		for p != "" && p != "." {
			idx.tracked[p] = true
			p = path.Dir(p)
		}
	}
	lines, err := git(append([]string{"grep", "--cached", "--no-color", "--no-column", "-zIne", "", "--"}, rules...)...)
	if status(err) == 1 {
		return nil
	}
	if err != nil {
		return err
	}
	for lines != "" {
		var file, n, text string
		file, lines, _ = strings.Cut(lines, "\x00")
		n, lines, _ = strings.Cut(lines, "\x00")
		text, lines, _ = strings.Cut(lines, "\n")
		if err := idx.check(file, n, text); err != nil {
			return err
		}
	}
	return nil
}

type relationship int

const (
	ancestor relationship = iota
	unrelated
	unknown
)

func ancestry(hash string) (relationship, error) {
	_, err := git("rev-parse", "--verify", "--quiet", hash+"^{commit}")
	if status(err) == 1 {
		return unknown, nil
	}
	if err != nil {
		return unknown, err
	}
	_, err = git("merge-base", "--is-ancestor", hash, "HEAD")
	if status(err) == 1 {
		return unrelated, nil
	}
	return ancestor, err
}

func (idx index) check(file, n, text string) error {
	report := func(format string, args ...any) { warn("%s:%s: %s", file, n, fmt.Sprintf(format, args...)) }
	for _, m := range hashWord.FindAllStringIndex(text, -1) {
		before, hash, after := text[:m[0]], text[m[0]:m[1]], text[m[1]:]
		if strings.HasSuffix(before, "-") || strings.HasPrefix(after, "-") {
			continue
		}
		a, ok := idx.ancestry[hash]
		if !ok {
			var err error
			a, err = ancestry(hash)
			if err != nil {
				return err
			}
			idx.ancestry[hash] = a
		}
		if a == unrelated || a == unknown && citation.MatchString(before) {
			report("commit %s is not an ancestor of HEAD: cite a commit that HEAD holds, or the full 40-character hash for another repo", hash)
		}
	}
	for _, m := range homePath.FindAllStringSubmatch(text, -1) {
		home, rest := m[1], strings.TrimRight(m[2], "./")
		p := ".claude" + rest
		if home == "" {
			report("/%s lacks its home: write ~/%s, or %s for a path relative to the repo root", p, p, p)
		} else if !idx.tracked[p] && !allow["~/"+p] {
			report("%s/%s is not a tracked path: fix it, or list ~/%s in allow of rule-check if git does not track it", home, p, p)
		}
	}
	if strings.HasSuffix(file, ".md") {
		for _, m := range skill.FindAllStringSubmatchIndex(text, -1) {
			name := text[m[2]:m[3]]
			if skillEnd.MatchString(text[m[1]:]) && !idx.skills[name] && !allow["/"+name] {
				report("/%s is not a skill in ~/.claude/skills: fix the name, or list a /word that is no skill in allow of rule-check", name)
			}
		}
	}
	if file != history {
		for _, name := range retired.FindAllString(text, -1) {
			report("%s is a retired name: write the current name, or reword (the list is retired in rule-check)", name)
		}
	}
	return nil
}

func probes(message string) error {
	body, err := os.ReadFile(message)
	if err != nil {
		return err
	}
	if strings.HasPrefix(string(body), "fixup! ") {
		return nil
	}
	paths, err := git("diff", "--cached", "--name-only", "--no-renames", "-z")
	if err != nil {
		return err
	}
	var changed []string
	for _, p := range strings.Split(paths, "\x00") {
		if p == ".claude/CLAUDE.md" || path.Base(p) == "SKILL.md" {
			changed = append(changed, p)
		}
	}
	if len(changed) == 0 {
		return nil
	}
	trailers, err := git("interpret-trailers", "--parse", "--no-divider", message)
	if err != nil {
		return err
	}
	if !trailer.MatchString(trailers) {
		warn("%s changed: report the ~/.claude/probes.md runs in the last paragraph of the message, beside Co-Authored-By, as 'Probes: <id> <passed>/<runs>, ...' or 'Probes: none (<reason>)', on one line", strings.Join(changed, " "))
	}
	return nil
}
