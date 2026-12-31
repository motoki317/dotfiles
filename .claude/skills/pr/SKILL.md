---
name: pr
description: Push the current branch, open a pull request, and run /address. Use at the Ship step, when the user asks for a PR or authorized Ship at plan approval.
argument-hint: "[base-branch]"
allowed-tools: [Bash, Read, Grep, Agent]
---

Open a PR whose body says why the change exists, then run `/address`. One PR holds one feature or one fix: split off what a reviewer could accept alone. The base branch is the argument, or `main`.

1. Run `/rebase-clean <base>`.
2. Load `/tech-writing` before you write the PR body, and follow it.
   - Write the title in Conventional Commits, under 70 characters.
   - Follow the repo's PR template, or use `## Motivation`, `## Changes`, and `## Test plan`.
   - In the motivation, say who needs what outcome and what gets better. A description of the old behavior or of the code change does not say why.
   - Include each skipped finding. In the test plan, list the tests that prove the change, and each manual check with why CI cannot run it.
   - Put details a future reader needs in code or docs, not only in the body.
   - Pass `git diff origin/<base>...HEAD` as `--context` to the rewrite.
   - Then delete each group without which the reviewer would decide the same.
3. For a UI change, add before-and-after screenshots of the whole real screen with invented, realistic data, in the light theme, with "before" from a build of `origin/<base>`. Upload them to a secret gist in one shell call (`GH_TOKEN` does not persist), and embed their raw URLs. The empty `credential.helper=` skips the macOS Keychain helper, which asks the user for a password:
   ```bash
   export GH_TOKEN=$(gh auth token --user <account that opens the PR>)
   url=$(gh gist create -d "<repo> PR screenshots" <a one-line README.md>)
   git -c credential.helper= -c credential.helper='!gh auth git-credential' clone -q "https://gist.github.com/${url##*/}.git" <dir>
   cp <PNGs> <dir> && git -C <dir> add . && git -C <dir> commit -qm screenshots
   git -C <dir> -c credential.helper= -c credential.helper='!gh auth git-credential' push -q
   # In the body: ![after](https://gist.githubusercontent.com/<account that opens the PR>/<gist id>/raw/<file>.png)
   ```
4. End the body with a line `@codex review`. Never push to `main`. Push with `--force-with-lease`, and open the PR with `gh pr create`.
5. Unless the user opted out, run `/address` on the new PR.

After a push that changes the UI, retake the affected screenshots. When you edit an open PR's body, check that its image count (`user-attachments`, `gist.githubusercontent`) did not change.
