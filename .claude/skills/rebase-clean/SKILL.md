---
name: rebase-clean
description: Fold and regroup commits into reviewer-readable logical units, rebase them onto the target branch, and force-push to an open PR. Use to tidy trial-and-error history.
allowed-tools: [Bash, Read]
---

Rewrite a branch into the fewest commits that a first-time reviewer can follow, without changing the final tree. Then rebase onto the target branch, and force-push if a PR is open.

- `<target>` is the argument branch, the open PR's base, or `main`. Write `<base>` and `<orig>` as literal SHAs.
- As the Implementer of a dispatched task, do steps 1 to 5 only.
- When a step says to stop, report the failure and the step.

## Grouping

Group by the rules of `/commit`, each commit after the commits it depends on. Fold each fix into the commit it corrects, or leave it as a `fixup!` commit if that commit is older than `<base>`.

## Steps

1. **Base.** As the Implementer, `<base>` is the task's Tidy base, from the plan or the brief. If neither names one, stop. Otherwise, run `git fetch origin <target>` (stop if it does not exist), and set `<base>` to `git merge-base origin/<target> HEAD`.
2. **Preconditions.** If `git log <base>..HEAD` is empty, exit without error. If `git status --porcelain` is not empty, stop.
3. **Survey.** Record `<orig>` in your report. Read each commit since `<base>`, and plan the new commits.
4. **Regroup.**
   - If the plan only folds `fixup!` commits, run `git rebase --autosquash <base>`. Resolve a conflict so that the final tree still matches `<orig>`, or abort and stop.
   - Otherwise, run `git reset -N <base>` and create the planned commits in order. Keep the `Co-Authored-By` trailers of the commits you replace. Do not run tests per commit: the worktree holds only the final tree.
   - To split a file, pipe answers to `git add -p` as `/commit` shows. A new file is one hunk: to commit its earlier state, run `git restore --source=<sha> <path>`, commit, then `git restore --source=<orig> <path>`.
5. **Verify.** If `git status --porcelain` or `git diff <orig>` is not empty, run `git reset --hard <orig>` and stop. Otherwise, include `git log --oneline <base>..HEAD` in your report.
6. **Rebase.** Run `git rebase origin/<target>`. Resolve conflicts so that both sides keep their intent, or abort and stop. Run the repo's checks. If they fail, leave the branch and stop.
7. **Push.** If `git log origin/<target>..HEAD` is empty, stop, because GitHub closes a PR whose head is already on its base. Otherwise, if `gh pr view --json state --jq .state` prints `OPEN`, run `git push --force-with-lease`.
