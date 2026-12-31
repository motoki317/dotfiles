---
name: commit
description: Split changes into logical commits, each with a message that says why. Use when you commit changes.
allowed-tools: Bash(git status:*), Bash(git diff:*), Bash(git log:*), Bash(git add:*), Bash(git commit:*), Bash(git restore:*), Bash(git show:*)
---

## Context

!`git status --short`
!`git diff --stat`
!`git diff --cached --stat`
!`git log --oneline -10`
!`git branch --show-current`

## Steps

1. Commit each logical change alone, and refactors apart from behavior changes. Each commit builds and passes the checks by itself, and holds the generated code of its source.
2. To split a file, pipe answers to `git add -p`, such as `printf 'y\nn\n' | git add -p <file>`. A bare `git add -p` has no TTY and stages nothing.
3. Write the subject in Conventional Commits, under 50 characters, except a `fixup!` subject. In the body, write only why, as `~/.claude/CLAUDE.md` (Code and text) says.
