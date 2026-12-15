---
name: rebase-clean
description: Fold and regroup commits into reviewer-readable logical units, rebase them onto the target branch, and force-push to an open PR. Use to tidy trial-and-error history.
allowed-tools: [Bash, Read]
---

Substitute literal SHAs for `<base>` and `<orig>` in commands. `<target>` is the argument branch, or the open PR's `baseRefName`, or `main`. When a step says to stop and report, the tidy failed: report the failure and the step where it occurred.

## Grouping

Aim for the fewest commits a first-time reviewer can follow — one logical change per commit, dependencies first:
- Commit each feature with its tests, each bug fix with its regression test, and generated code with its source. Keep refactors in standalone commits.
- Fold every fix into the commit it corrects. Leave fixes targeting commits below `<base>` as `fixup!` commits.
- One change repeated across services or packages is one commit.

## Steps

### 1. Base
If you hold only the Implementer role, `<base>` is your current task's Tidy base (reread it from the plan entry, or the brief if there is no plan file). If neither names a Tidy base, stop and report. Skip steps 6 and 7.

Otherwise, run `git fetch origin <target>`. If `origin/<target>` does not exist, stop and report. Set `<base>` to `git merge-base origin/<target> HEAD`.

### 2. Preconditions
If `git log <base>..HEAD` is empty, exit cleanly. If `git status --porcelain` is non-empty, stop and report.

### 3. Survey
Record `<orig>` (`git rev-parse HEAD`) in your report. Inspect every commit in `git log --reverse --oneline <base>..HEAD` with `git show <sha>` and plan the new commits per "Grouping".

### 4. Regroup
If the plan only folds `fixup!` commits, run `git rebase --autosquash <base>`. On a conflict, resolve toward `<orig>` and run `git rebase --continue`, or run `git rebase --abort` and stop and report.

To merge, split, or reorder commits, run `git reset -N <base>` and recreate the planned commits in order:
- Follow the `commit` skill's message format and preserve `Co-Authored-By` trailers from replaced commits.
- For a commit identical to an original one, reuse its message with `git commit -C <sha>`.
- Do not run tests per commit — the worktree holds the final tree.
- To split a file, use piped `git add -p` from the `commit` skill. A newly added file is a single hunk: to commit its earlier state at `<sha>`, run `git restore --source=<sha> <path>`, stage and commit, then run `git restore --source=<orig> <path>`.

### 5. Verify
If `git status --porcelain` or `git diff <orig>` is non-empty, run `git reset --hard <orig>`, then stop and report. Otherwise, include `git log --oneline <base>..HEAD` in your report.

### 6. Rebase onto origin/<target>
Run `git rebase origin/<target>`. On a conflict, resolve it preserving both sides' intent — if that is impossible, run `git rebase --abort`, then stop and report. Then run the repo's checks. If they fail, leave the rebased branch intact and stop and report.

### 7. Push
If `git log origin/<target>..HEAD` is empty, stop and report: GitHub closes a PR whose head is already on its base. Otherwise, if `gh pr view --json state --jq .state` prints `OPEN`, run `git push --force-with-lease`.
