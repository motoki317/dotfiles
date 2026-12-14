---
name: pr
description: Push the current branch, open a pull request, and run /address. Use at the Ship step, when the user asks for a PR or authorized Ship at plan approval.
argument-hint: "[base-branch]"
allowed-tools: [Bash, Read, Grep, Agent]
---

Base: the argument, or `main`.

1. Run `/rebase-clean <base>`.
2. Load `/tech-writing` before writing the PR body. Write the title in Conventional Commits (under 70 characters). Follow the repo's PR template or project PR skill, or default to `## Motivation`, `## Changes`, and `## Test plan`. Write the motivation as the intent (`CLAUDE.md`, Core Values): who needs what outcome, and what gets better for them once this merges. A description of the old behavior or of the code change does not say why. Aim for a one-minute read covering only why the change exists, what changed, how you verified it, and any skipped findings. In the test plan, list the proving tests with their CI jobs, plus any manual checks and why CI cannot run them. Keep other details out of the body — if future readers need them, put them in code, comments, or docs and rerun step 1. Run `/tech-writing`'s rewrite on the draft with `git diff origin/<base>...HEAD` saved to a file as `--context`.
3. For UI changes, add a section showing before-and-after screenshots of each changed screen or state (capture "before" from a build of `origin/<base>`, for example in a `git worktree`). Upload the PNGs to a secret gist in one command and embed their raw URLs:
   ```bash
   export GH_TOKEN=$(gh auth token --user <account that opens the PR>)
   url=$(gh gist create -d "<repo> PR screenshots" <a one-line README.md>)
   git -c credential.helper='!gh auth git-credential' clone -q "https://gist.github.com/${url##*/}.git" <dir>
   cp <PNGs> <dir> && git -C <dir> add . && git -C <dir> commit -qm screenshots
   git -C <dir> -c credential.helper='!gh auth git-credential' push -q
   # In the body: ![after](https://gist.githubusercontent.com/<account that opens the PR>/<gist id>/raw/<file>.png)
   ```
4. Save the body to a file ending with `@codex review`. Never push to `main`. Push and open the PR:
   ```bash
   git push --force-with-lease -u origin HEAD
   gh pr create --base <base> --title "<title>" --body-file <file>
   ```
5. Unless the user opted out, run `/address` on the new PR.

To edit an open PR body, fetch it with `gh pr view <pr> --json body -q .body > <file>` and count its images with `grep -oE 'user-attachments|gist\.githubusercontent' <file> | wc -l`. Edit the file, apply it with `gh pr edit <pr> --body-file <file>`, refetch, and verify the image count did not change.
