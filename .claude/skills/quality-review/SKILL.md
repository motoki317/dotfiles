---
name: quality-review
description: Review a change or plan against its intent, then exercise its runnable behavior. Use after a change, to pressure-test a plan, or on any request for a review, critique, QA, or quality check.
---

# Review

Target: the argument, or `git diff $(git merge-base HEAD <base>)` plus any untracked files (`<base>` is the task's Tidy base in the Implementer role, otherwise `origin/main`). Intent: the plan task, acceptance criteria, or user request.

Read the whole target, not your memory of it, and review it yourself with the prompt below. Lenses are the sections of `$HOME/.claude/skills/quality-review/rubric.md`: always run Correctness and Simplicity, and add Risk when the change matches a trigger in the Risk section.

    Read-only: do not edit files or change state. Read only your lenses in the rubric.
    Target: {diff command, or paths}
    Intent: {intent}
    Lens: {lens names} in $HOME/.claude/skills/quality-review/rubric.md
    Return one line per finding — `severity · file:line · failure scenario · fix` — or `No findings`. Severity is `high`, `medium`, or `low`. Judge only the change.

For a diff over ~1,000 lines, split it into at most three code areas and give each area to a `reviewer` agent with the prompt above, spawning all of them in one message. FreeHand has no subagents, so it reviews the areas one at a time.

Merge findings that share a root cause. A finding conditional on an unmeasured fact ("slow if the table is large") is unfinished — resolve it with a count, timing, or `EXPLAIN`, or report it at worst-case severity.

Re-check each fix yourself under the lens that raised its finding, and skip lenses that had no findings.

For a plan target, check what the plan gets wrong under each lens.

# Exercise

Resolve review findings first. Then, if the change has runnable behavior you can exercise (UI, CLI, API, DB), run adversarial scenarios covering each applicable angle:
- empty, out-of-order, and repeated input
- boundary values, denied permissions, and double submits
- authoritative state: inspect the DB, file, or queue directly rather than the UI
- neighboring features after a reload or restart
- behavior against the spec, not the implementation
- end to end: drive input captured from the real source through every stage rather than hand-made input, and when the change spans stacked branches, test the merged result

Drive web UIs with `agent-browser`. Run scenarios sequentially on shared state, or in parallel across disjoint surfaces using separate agents (not `reviewer`) with separate `agent-browser --session` instances. Do not fix bugs mid-run. Report each scenario as `executed` with evidence or `not run` with the reason (a unit test counts as `not run`). Report any bug or untested requirement as a finding, and include a CI-runnable test in the fix when possible.
