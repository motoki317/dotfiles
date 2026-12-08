---
name: quality-review
description: Review a change or plan against its intent with parallel reviewers, then exercise its runnable behavior. Use after a change, to pressure-test a plan, or on any request for a review, critique, QA, or quality check.
---

# Review

Target: the argument, or `git diff $(git merge-base HEAD <base>)` plus any untracked files (`<base>` is the task's Tidy base in the Implementer role, otherwise `origin/main`). Intent: the plan task, acceptance criteria, or user request.

Spawn at most three reviewers in one message using the `reviewer` agent type in Claude. FreeHand has no subagents, so run the reviews sequentially yourself, each on a fresh read of the target with the prompt below. Lenses are the sections of `$HOME/.claude/skills/quality-review/rubric.md`: always run Correctness and Simplicity, and add Risk when the change matches a trigger in the Risk section. For diffs over ~1,000 lines, split into at most three code areas instead and assign each reviewer one area with the selected lenses:

    Read-only: do not edit files or change state. Read only your lenses in the rubric.
    Target: {diff command, or paths}
    Intent: {intent}
    Lens: {lens names} in $HOME/.claude/skills/quality-review/rubric.md
    Return one line per finding — `severity · file:line · failure scenario · fix` — or `No findings`. Severity is `high`, `medium`, or `low`. Judge only the change.

Merge findings that share a root cause. A finding conditional on an unmeasured fact ("slow if the table is large") is unfinished — resolve it with a count, timing, or `EXPLAIN`, or report it at worst-case severity.

To re-check fixes, send each fix diff to the reviewer that raised the finding (Claude `SendMessage`, or in FreeHand re-read the fix under that lens yourself). Do not spawn new reviewers or re-check lenses that had no findings.

For a plan target, use one or two reviewers to check what the plan gets wrong under each lens.

# Exercise

Resolve review findings first. Then, if the change has runnable behavior you can exercise (UI, CLI, API, DB), run adversarial scenarios covering each applicable angle:
- empty, out-of-order, and repeated input
- boundary values, denied permissions, and double submits
- authoritative state: inspect the DB, file, or queue directly rather than the UI
- neighboring features after a reload or restart
- behavior against the spec, not the implementation
- end to end: drive input captured from the real source through every stage rather than hand-made input, and when the change spans stacked branches, test the merged result

Drive web UIs with `agent-browser`. Run scenarios sequentially on shared state, or in parallel across disjoint surfaces using separate agents (not `reviewer`) with separate `agent-browser --session` instances. Do not fix bugs mid-run. Report each scenario as `executed` with evidence or `not run` with the reason (a unit test counts as `not run`). Report any bug or untested requirement as a finding, and include a CI-runnable test in the fix when possible.
