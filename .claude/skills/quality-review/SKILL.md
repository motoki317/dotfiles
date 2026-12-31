---
name: quality-review
description: Review a change or plan against its intent, then exercise its runnable behavior. Use after a change, to pressure-test a plan, or on any request for a review, critique, QA, or quality check.
---

Find where a change fails its intent: read it under the review lenses, then run it. For a plan, skip Exercise.

# Review

1. The target is the argument, or else `git diff $(git merge-base HEAD <base>)` plus untracked files. `<base>` is the Implementer's Tidy base, and `origin/main` otherwise. The intent is the plan task or the user's request.
2. Read the whole target, not your memory of it, with this brief:

       Read-only: do not edit files or change state. Read only your lenses in the rubric.
       Target: {diff command, or paths}
       Intent: {intent}
       Lens: Correctness, Simplicity, and Risk if a Risk trigger matches, in $HOME/.claude/skills/quality-review/rubric.md
       Return one line per finding — `severity · file:line · failure scenario · fix` — or `No findings`. Severity is `high`, `medium`, or `low`. Judge only the change.

   If the diff is over about 1,000 lines, split it into at most three areas, and give each to a `reviewer` agent with this brief, all in one message.
3. Merge findings with one root cause. Measure each fact a finding depends on ("slow if the table is large"), or report the finding at its worst-case severity.
4. Check each fix under the lens that raised it.

# Exercise

After the fixes, run adversarial scenarios on a UI, CLI, API, or database, on each angle that applies:

- empty, repeated, and boundary input, denied permissions, and double submits
- the authoritative state in the database, file, or queue, not in the UI
- neighboring features after a restart, and the spec rather than the implementation
- a first-time user: a fresh agent that gets only the product and a goal. Afterwards ask it what it believed, where it guessed, and what it did not find
- end to end, with input captured from the real source, and on the merged result of stacked branches

Drive web UIs with `agent-browser`. Give parallel ones to separate agents (not `reviewer`, which may only inspect), each with its own `agent-browser --session`. Do not fix bugs during the run.

Report each scenario as `executed` with its evidence, or `not run` with the reason. A unit test counts as `not run`. Report each bug and each untested requirement as a finding.
