---
name: upstream
description: Draft and file an issue or PR on a third-party repository (not attmcojp or motoki317). Use when a bug or a needed change belongs to an upstream project.
argument-hint: "[owner/repo]"
---

Post nothing upstream until the user approves the draft, and post only as `motoki317`.

1. Search open and closed issues and PRs (`gh search issues --include-prs -R <owner/repo> "<keywords>"`) and the default branch. If a report or fix exists, tell the user.
2. Follow the repo's template and `CONTRIBUTING`. If it bans LLM-written text, as nixpkgs does, leave the prose and every reply to the user.
3. Draft with `/tech-writing`, with a minimal reproduction. Say who is hurt in practice; if nobody is, do not report it. Prefer a small PR with a proven fix over a long issue with open design questions. Leave out every name, URL, code, and data from `attmcojp` repos.
4. After the user approves, run `cd ~ && gh api user -q .login` in a separate call. If it does not print `motoki317`, stop and tell the user. Post from `~`.
5. Push the branch to the fork `git@github.com:motoki317/<repo>.git`, or to the repo itself in `traPtitech`.
