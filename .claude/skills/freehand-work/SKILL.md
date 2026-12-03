---
name: freehand-work
description: Delegate one task from a plan to Microsoft FreeHand, which implements, verifies, and commits it. Use at the Implement step of the Orchestrator loop.
argument-hint: "[plan file] [task ID]"
---

# FreeHand work

Flags, and how to interrupt a run: `freehand-run --help`.

```bash
freehand-run work -C <repo> < brief.md          # first task
freehand-run work --resume <id> < next.md       # next task, fixes, a steer, or a retry (id in the banner)
```

- **Brief** = the absolute path of the `/define` plan file and the task ID. Add only what FreeHand cannot learn from the repo: in-session decisions and scope bounds. For a brief without a plan file, such as an `/address` review fix, name the Tidy base. For a fix to an accepted commit, name its SHA as the `--fixup` target.
- Before a plan's first task, branch off the default branch. If two plans run at the same time, give each its own worktree.
- FreeHand has no sandbox: its shell can do whatever you can. Only the work preamble keeps it from pushing or touching external services, so check `git log` and the remote after each run.
- Dispatch the bare command with `run_in_background: true` and `timeout: 7200000`, the maximum; without it the job is killed after 30 minutes. Add no output redirect, pipe, or trailing `echo`. The completion notice then carries the exit code, and its output file holds the STATUS report and the log path.
- Wait for that notice: do not poll the log, sleep on it, or arm a Monitor. Read the log only to answer a progress question from the user, or to diagnose a failed or killed run. A goal check-in is not a progress question. During a run, do not edit the checkout.
- If you learn during a run that its brief is wrong, **steer** it. Interrupt it, wait for its completion notice, then `--resume` with the correction. The session keeps its history, so write "drop X, do Y instead", not a re-brief.
- Exit 3 = finished but not COMPLETE: read the report, settle each blocker, then `--resume` with the resolution. If the run failed or was killed, check `git status` for partial edits, then `--resume` to retry.
- After you accept a task, update the plan's remaining tasks with what it revealed. Then send the next task with `--resume`.
