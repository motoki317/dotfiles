---
name: rebase-clean
description: Fold and regroup commits into reviewer-readable logical units, rebase them onto the target branch, and force-push to an open PR. Use to tidy trial-and-error history.
allowed-tools: [Bash, Read]
---

Rewrite a branch's commits into the fewest commits that a first-time reviewer can follow, without changing the final tree. Then rebase them onto the target branch, and force-push if a PR is open.

- `<target>` is the argument branch, or the open PR's `baseRefName`, or `main`.
- In every command, write `<base>` and `<orig>` as literal SHAs.
- When you run as the Implementer of a dispatched task, do steps 1 to 5 only.
- When a step says to stop and report, the tidy failed. Report the failure and the step where it happened.

## Grouping

Group the commits by the rules of `/commit`, and put each commit after the commits it depends on. Also:

- Commit each feature with its tests, each bug fix with its regression test, and generated code with its source.
- Fold each fix into the commit it corrects. If the corrected commit is older than `<base>`, leave the fix as a `fixup!` commit.
- Make one change that repeats across services or packages one commit.

## Steps

### 1. Find the base

As the Implementer, `<base>` is the task's Tidy base. Read it again from the task's `Tidy base:` line in the plan, or from the brief if there is no plan file. If neither names a Tidy base, stop and report.

Otherwise, run `git fetch origin <target>`. If `origin/<target>` does not exist, stop and report. Set `<base>` to the output of `git merge-base origin/<target> HEAD`.

### 2. Check the preconditions

If `git log <base>..HEAD` is empty, exit without error. If `git status --porcelain` is not empty, stop and report.

### 3. Survey

Record `<orig>`, the output of `git rev-parse HEAD`, in your report. Read each commit in `git log --reverse --oneline <base>..HEAD` with `git show <sha>`, and plan the new commits by the Grouping rules.

### 4. Regroup

If the plan only folds `fixup!` commits, run `git rebase --autosquash <base>`. On a conflict, resolve it so that the final tree still matches `<orig>`, and run `git rebase --continue`. If you cannot, run `git rebase --abort`, and stop and report.

To merge, split, or reorder commits, run `git reset -N <base>` and create the planned commits in order:

- Write each message as `/commit` says, and keep the `Co-Authored-By` trailers of the commits you replace.
- For a commit identical to an original one, reuse its message with `git commit -C <sha>`.
- Do not run tests for each commit, because the worktree holds the final tree, not the state of that commit.
- To split a file, pipe answers to `git add -p` as `/commit` shows. A new file is one hunk. To commit its earlier state at `<sha>`, run `git restore --source=<sha> <path>`, then stage and commit it, then run `git restore --source=<orig> <path>`.

### 5. Verify

If `git status --porcelain` or `git diff <orig>` is not empty, the regroup lost or changed something. Run `git reset --hard <orig>`, then stop and report. Otherwise, include `git log --oneline <base>..HEAD` in your report.

### 6. Rebase onto origin/<target>

Run `git rebase origin/<target>`. On a conflict, resolve it so that both sides keep their intent. If you cannot, run `git rebase --abort`, then stop and report. After the rebase, run the repo's checks. If they fail, leave the rebased branch as it is, and stop and report.

### 7. Push

If `git log origin/<target>..HEAD` is empty, stop and report, because GitHub closes a PR whose head is already on its base. Otherwise, if `gh pr view --json state --jq .state` prints `OPEN`, run `git push --force-with-lease`.
