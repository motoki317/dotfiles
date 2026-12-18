---
name: quality-review
description: Review a change or plan against its intent, then exercise its runnable behavior. Use after a change, to pressure-test a plan, or on any request for a review, critique, QA, or quality check.
---

Find where a change fails its intent: first read it under the review lenses, then run its behavior. For a plan, review what the plan gets wrong under each lens, and skip Exercise.

# Review

1. Set the target and the intent.
   - The target is the argument, or else `git diff $(git merge-base HEAD <base>)` plus any untracked files. `<base>` is the task's Tidy base when you run as the Implementer, and `origin/main` otherwise.
   - The intent is the plan task, its acceptance criteria, or the user's request.
2. Choose the lenses. Each lens is a section of `$HOME/.claude/skills/quality-review/rubric.md`. Always use Correctness and Simplicity. Add Risk when the change matches a trigger in the Risk section.
3. Read the whole target, not your memory of it. Review it under this brief, which also sets the output format:

       Read-only: do not edit files or change state. Read only your lenses in the rubric.
       Target: {diff command, or paths}
       Intent: {intent}
       Lens: {lens names} in $HOME/.claude/skills/quality-review/rubric.md
       Return one line per finding — `severity · file:line · failure scenario · fix` — or `No findings`. Severity is `high`, `medium`, or `low`. Judge only the change.

   If the diff is over about 1,000 lines, split it into at most three code areas. Give each area to a `reviewer` agent with the same brief, and spawn all of them in one message. If you cannot spawn subagents, as in FreeHand, review the areas one at a time.
4. Merge findings that share a root cause. If a finding depends on a fact you did not measure ("slow if the table is large"), measure it with a count, a timing, or `EXPLAIN`, or report the finding at its worst-case severity.
5. After the findings are fixed, check each fix again yourself under the lens that raised its finding.

# Exercise

After the review findings are fixed, run the change's behavior if it has a UI, CLI, API, or database. Run adversarial scenarios that cover each angle that applies:

- empty, out-of-order, and repeated input
- boundary values, denied permissions, and double submits
- the authoritative state: inspect the database, file, or queue directly, not the UI
- neighboring features after a reload or restart
- behavior against the spec, not against the implementation
- end to end: drive input captured from the real source through every stage, not input you made by hand. When the change spans stacked branches, test the merged result.

Drive web UIs with `agent-browser`. Run scenarios one after another when they share state. To run scenarios in parallel on surfaces that share no state, give each to a separate agent (not `reviewer`, which may only inspect) with its own `agent-browser --session`. Do not fix bugs during the run.

Report each scenario as `executed` with its evidence, or `not run` with the reason. A unit test counts as `not run`. Report each bug and each untested requirement as a finding.
