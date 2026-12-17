---
name: commit
description: Stage and commit in logical units with WHY-focused messages. Use when you commit changes.
allowed-tools: Bash(git status:*), Bash(git diff:*), Bash(git log:*), Bash(git add:*), Bash(git commit:*), Bash(git restore:*), Bash(git show:*)
---

Commit the current changes as one commit per logical change, each with a message that says why the change exists.

## Context

!`git status --short`
!`git diff --stat`
!`git diff --cached --stat`
!`git log --oneline -10`
!`git branch --show-current`

## Steps

1. Group the changes into logical units, one per commit. Put a refactor in its own commit, apart from behavior changes.
2. To split one file across commits, read `git diff <file>` first, then pipe the answers to `git add -p`, such as `printf 'y\nn\n' | git add -p <file>`. A bare `git add -p` has no TTY and stages nothing.
3. Write each message in Conventional Commits: `type(scope): imperative summary`, under 50 characters. A `git commit --fixup` commit keeps the `fixup!` subject that git writes. Write the body as the comment rule in `~/.claude/CLAUDE.md` (Code) says: only why and why not.
