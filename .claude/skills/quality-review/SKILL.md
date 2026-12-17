---
name: quality-review
description: Review a change or plan against its intent, then exercise its runnable behavior. Use after a change, to pressure-test a plan, or on any request for a review, critique, QA, or quality check.
---

Review a change or a plan against its intent, then exercise the change's runnable behavior with adversarial scenarios.

# Review

1. Set the target and the intent.
   - The target is the argument, or else `git diff $(git merge-base HEAD <base>)` plus any untracked files. `<base>` is the task's Tidy base (the `Tidy base:` line of the task's plan entry) when you run as the Implementer, and `origin/main` otherwise.
   - The intent is the plan task, its acceptance criteria, or the user's request.
2. Choose the lenses. Each lens is a section of `$HOME/.claude/skills/quality-review/rubric.md`. Always use Correctness and Simplicity, and add Risk when the change matches a trigger in the Risk section.
3. Read the whole target, not your memory of it, and review it yourself with this prompt:

       Read-only: do not edit files or change state. Read only your lenses in the rubric.
       Target: {diff command, or paths}
       Intent: {intent}
       Lens: {lens names} in $HOME/.claude/skills/quality-review/rubric.md
       Return one line per finding — `severity · file:line · failure scenario · fix` — or `No findings`. Severity is `high`, `medium`, or `low`. Judge only the change.

   If the diff is over about 1,000 lines, split it into at most three code areas, and give each area to a `reviewer` agent with the same prompt, spawning all of them in one message. If you cannot spawn subagents, as in FreeHand, review the areas one at a time.
4. Merge findings that share a root cause. A finding that depends on an unmeasured fact ("slow if the table is large") is unfinished: measure the fact with a count, a timing, or `EXPLAIN`, or report the finding at its worst-case severity.
5. When the findings are fixed, re-check each fix yourself under the lens that raised its finding. Skip the lenses that had no findings.

For a plan, review what the plan gets wrong under each lens, and skip Exercise.

# Exercise

Resolve the review findings first. Then, if the change has behavior you can run (a UI, CLI, API, or database), run adversarial scenarios that cover each angle that applies:

- empty, out-of-order, and repeated input
- boundary values, denied permissions, and double submits
- the authoritative state: inspect the database, file, or queue directly rather than the UI
- neighboring features after a reload or restart
- behavior against the spec, not against the implementation
- end to end: drive input captured from the real source through every stage, rather than input you made by hand. When the change spans stacked branches, test the merged result.

Drive web UIs with `agent-browser`. Run scenarios one after another when they share state. To run them in parallel on surfaces that share no state, give each to a separate agent (not `reviewer`, which may only inspect) with its own `agent-browser --session`. Do not fix bugs during the run.

Report each scenario as `executed` with its evidence, or `not run` with the reason. A unit test counts as `not run`. Report every bug and every untested requirement as a finding.
