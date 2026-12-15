---
name: upstream
description: Draft and file an issue or PR on a third-party repository (not attmcojp or motoki317). Use when a bug or a needed change belongs to an upstream project.
argument-hint: "[owner/repo]"
---

# Upstream issue or PR

1. Search open and closed issues and PRs (`gh search issues --include-prs -R <owner/repo> "<keywords>"`), docs, and the default branch for an existing report or fix. If one exists, report it instead of drafting.
2. Follow the repo's issue/PR template and `CONTRIBUTING`. If the repo bans LLM-written text, as nixpkgs does, leave the template's prose and every reply to the user.
3. Draft with `/tech-writing`. Include only the minimal facts and a minimal reproduction against the upstream project — no names, URLs, code, or data from `attmcojp` repos.
4. Show the draft and wait for user approval before posting.
5. Before posting, run `cd ~ && gh api user -q .login` in a separate call. If it does not print `motoki317`, stop and tell the user. Post from `~`. Push a PR branch to the fork `git@github.com:motoki317/<repo>.git`, or straight to the repo in `traPtitech`, where the user can push.
