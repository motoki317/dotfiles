---
name: commit
description: Stage and commit in logical units with WHY-focused messages. Use when you commit changes.
allowed-tools: Bash(git status:*), Bash(git diff:*), Bash(git log:*), Bash(git add:*), Bash(git commit:*), Bash(git restore:*), Bash(git show:*)
---

## Context

!`git status --short`
!`git diff --stat`
!`git diff --cached --stat`
!`git log --oneline -10`
!`git branch --show-current`

## Rules

- One commit per logical unit. Keep refactors separate from behavior changes.
- To split one file across commits, read `git diff <file>` first, then pipe answers to `git add -p`: `printf 'y\nn\n' | git add -p <file>` (bare `git add -p` has no TTY and stages nothing).
- Use Conventional Commits: `type(scope): imperative summary` (under 50 characters). Explain WHY and WHY-NOT in the body — code shows HOW and tests show WHAT.
