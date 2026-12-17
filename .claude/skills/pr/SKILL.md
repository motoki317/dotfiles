---
name: pr
description: Push the current branch, open a pull request, and run /address. Use at the Ship step, when the user asks for a PR or authorized Ship at plan approval.
argument-hint: "[base-branch]"
allowed-tools: [Bash, Read, Grep, Agent]
---

Ship the current branch: tidy its commits, write the PR body, open the PR, and hand it to `/address`. The base branch is the argument, or `main`.

1. Run `/rebase-clean <base>`.
2. Load `/tech-writing` before you write the PR body, and follow it.
   - Write the title in Conventional Commits, under 70 characters.
   - Follow the repo's PR template or project PR skill. If it has neither, use `## Motivation`, `## Changes`, and `## Test plan`.
   - Write the motivation as the intent (`~/.claude/CLAUDE.md`, Core Values): who needs what outcome, and what gets better for them once this merges. A description of the old behavior or of the code change does not say why.
   - Cover only why the change exists, what changed, how you verified it, and any skipped findings. In the test plan, list the tests that prove the change with their CI jobs, plus any manual checks and why CI cannot run them.
   - If a future reader needs a detail that the body leaves out, put it in code, comments, or docs, and run step 1 again.
   - Save `git diff origin/<base>...HEAD` to a file, and run `/tech-writing`'s rewrite on the draft with that file as `--context`.
3. For a UI change, add a section with before-and-after screenshots of each changed screen or state. Capture "before" from a build of `origin/<base>`, for example in a `git worktree`. Upload the PNGs to a secret gist by running these commands in one shell call, and embed their raw URLs:
   ```bash
   export GH_TOKEN=$(gh auth token --user <account that opens the PR>)
   url=$(gh gist create -d "<repo> PR screenshots" <a one-line README.md>)
   git -c credential.helper='!gh auth git-credential' clone -q "https://gist.github.com/${url##*/}.git" <dir>
   cp <PNGs> <dir> && git -C <dir> add . && git -C <dir> commit -qm screenshots
   git -C <dir> -c credential.helper='!gh auth git-credential' push -q
   # In the body: ![after](https://gist.githubusercontent.com/<account that opens the PR>/<gist id>/raw/<file>.png)
   ```
4. End the body with a line `@codex review` and save it to a file. Never push to `main`. Push and open the PR:
   ```bash
   git push --force-with-lease -u origin HEAD
   gh pr create --base <base> --title "<title>" --body-file <file>
   ```
5. Unless the user opted out, run `/address` on the new PR.

## Edit the body of an open PR

1. Fetch the body with `gh pr view <pr> --json body -q .body > <file>`, and count its images with `grep -oE 'user-attachments|gist\.githubusercontent' <file> | wc -l`.
2. Edit the file and apply it with `gh pr edit <pr> --body-file <file>`.
3. Fetch the body again and check that the image count did not change.
