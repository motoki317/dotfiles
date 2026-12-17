---
name: rebase-clean
description: Fold and regroup commits into reviewer-readable logical units, rebase them onto the target branch, and force-push to an open PR. Use to tidy trial-and-error history.
allowed-tools: [Bash, Read]
---

Rewrite a branch's commits into the fewest commits a first-time reviewer can follow, rebase them onto the target branch, and force-push if a PR is open.

- `<target>` is the argument branch, or the open PR's `baseRefName`, or `main`.
- In every command, write `<base>` and `<orig>` as literal SHAs.
- When a step says to stop and report, the tidy failed: report the failure and the step where it happened.

## Grouping

Group the commits by the rules of `/commit`, and put each commit after the commits it depends on. Also:

- Commit each feature with its tests, each bug fix with its regression test, and generated code with its source.
- Fold every fix into the commit it corrects. If the corrected commit is older than `<base>`, leave the fix as a `fixup!` commit.
- Make one change that repeats across services or packages one commit.

## Steps

### 1. Find the base

If you run as the Implementer of a dispatched task, `<base>` is the task's Tidy base: the commit that the Orchestrator recorded on the task's `Tidy base:` line in the plan before the task's first run. Read it again from the plan entry, or from the brief if there is no plan file. If neither names a Tidy base, stop and report. Skip steps 6 and 7.

Otherwise, run `git fetch origin <target>`. If `origin/<target>` does not exist, stop and report. Set `<base>` to the output of `git merge-base origin/<target> HEAD`.

### 2. Check the preconditions

If `git log <base>..HEAD` is empty, there is nothing to tidy: exit without error. If `git status --porcelain` is not empty, stop and report.

### 3. Survey

Record `<orig>`, the output of `git rev-parse HEAD`, in your report. Read every commit in `git log --reverse --oneline <base>..HEAD` with `git show <sha>`, and plan the new commits by the Grouping rules.

### 4. Regroup

If the plan only folds `fixup!` commits, run `git rebase --autosquash <base>`. On a conflict, resolve it toward `<orig>` and run `git rebase --continue`, or run `git rebase --abort` and stop and report.

To merge, split, or reorder commits, run `git reset -N <base>` and create the planned commits in order:

- Write messages as `/commit` says, and keep the `Co-Authored-By` trailers of the commits you replace.
- For a commit identical to an original one, reuse its message with `git commit -C <sha>`.
- Do not run tests for each commit: the worktree holds the final tree, not the state of the commit.
- To split a file, pipe answers to `git add -p` as `/commit` shows. A newly added file is one hunk, so to commit its earlier state at `<sha>`, run `git restore --source=<sha> <path>`, stage and commit it, then run `git restore --source=<orig> <path>`.

### 5. Verify

If `git status --porcelain` or `git diff <orig>` is not empty, the regroup lost or changed something: run `git reset --hard <orig>`, then stop and report. Otherwise, include `git log --oneline <base>..HEAD` in your report.

### 6. Rebase onto origin/<target>

Run `git rebase origin/<target>`. On a conflict, resolve it so that both sides keep their intent. If that is impossible, run `git rebase --abort`, then stop and report. Then run the repo's checks. If they fail, leave the rebased branch as it is, and stop and report.

### 7. Push

If `git log origin/<target>..HEAD` is empty, stop and report: GitHub closes a PR whose head is already on its base. Otherwise, if `gh pr view --json state --jq .state` prints `OPEN`, run `git push --force-with-lease`.
