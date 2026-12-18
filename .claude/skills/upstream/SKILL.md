---
name: upstream
description: Draft and file an issue or PR on a third-party repository (not attmcojp or motoki317). Use when a bug or a needed change belongs to an upstream project.
argument-hint: "[owner/repo]"
---

# Upstream issue or PR

Report a bug or propose a change to a project that neither `attmcojp` nor `motoki317` owns. Post nothing until the user approves the draft, and post only as `motoki317`.

1. Search for an existing report or fix: open and closed issues and PRs (`gh search issues --include-prs -R <owner/repo> "<keywords>"`), the docs, and the default branch. If one exists, report it to the user instead of drafting.
2. Read the repo's issue or PR template and its `CONTRIBUTING` file, and follow them. If the repo bans text written by an LLM, as nixpkgs does, leave the template's prose and every reply on the thread to the user.
3. Draft with `/tech-writing`. Include only the facts the maintainers need and a minimal reproduction against the upstream project. Leave out every name, URL, piece of code, and data from `attmcojp` repos.
4. Show the draft to the user and wait for approval.
5. Before you post, run `cd ~ && gh api user -q .login` in a separate call. If it does not print `motoki317`, stop and tell the user. Post from `~`.
6. Push a PR branch to the fork `git@github.com:motoki317/<repo>.git`. For a repo in `traPtitech`, push to the repo itself, because the user can push there.
