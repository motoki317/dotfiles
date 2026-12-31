---
name: refactor
description: Preserve behavior during whole-repo maintenance and fix bugs separately. Use when asked to refactor or maintain a whole repo, not for a refactor inside another task.
argument-hint: "[repo]"
---

Run a maintenance pass over a whole repo without changing its behavior. Ship each kind of change in its own PR. Only a bug-fix PR, which fixes one bug, or a redesign that the owner approved can change behavior.

# 1. Pin each area's behavior

A pin is an existing check that shows whether an area's behavior changed: the tests that cover it, or else a diff of a built artifact between base and head. A type check or a lint is not a pin. In the plan, record each pin's command and its result on the base commit, and list each area without a pin.

# 2. Survey each area

Spawn one `reviewer` subagent per area, in parallel. Tell each one to:

- Review its area under Correctness and Simplicity in `$HOME/.claude/skills/quality-review/rubric.md`.
- State in one sentence what the area must do, and mark each part that this sentence does not need.
- Look beyond caller searches for dead code: code only tests call, state never read, and branches for a form only an older version wrote.
- Label each test, table case, export, option, branch, and layer:
  - DELETE: for a test, name its keeper, a remaining test that catches the same bug. For code, give the evidence that nothing outside tests reaches it. For an old-form branch, name the version that stopped writing that form.
  - MERGE: name the cases that stay.
  - SIMPLIFY: describe the smaller form.
  - KEEP: report only the count.
- List the bugs it finds.

Schedule only bug fixes and changes that keep the result for every input and stored record, including older deployments' records. List other changes as redesign proposals for the owner.

# 3. Write the plan

Write one plan per repo with `/define`, and name the Implementer. Schedule one PR per kind in step 4 that the repo needs, one per bug, in that order.

# 4. Implement the PRs kind by kind

1. **Dependency updates.**
2. **Subtraction.** Apply the survey labels that remove code, then delete what the cuts leave with no caller.
   - List each keeper that is in another package than its test, and confirm at Accept that it still exists.
   - When you delete code that only tests call, keep those tests' assertions and check them another way, such as by reading the stored rows.
   - A function that reads stored data is code: delete it when nothing calls it.
3. **Bug fixes.** One PR per bug, with the test that `~/.claude/CLAUDE.md` (Code and text) requires.
4. **Docs and comments.**
   - Docs: write them with `/tech-writing`. Keep each code block, command, and config key byte-identical to the base, unless the plan names its correction. Follow the quick start as a new user, and state in the PR where the run stopped.
   - Comments: split all tracked files with comments, including SQL and CI files, among `reviewer` subagents. Treat comments that users read, such as in an example config, as docs. Each group of comments gets one verdict under Comments in the rubric: delete, encode (replace it with a check that enforces it), or keep. Include each encoding, even in production code. Keep license headers unchanged.
   - Before you delete a comment as encoded, break its rule once and record the check's failure output in the plan. If the output does not state the rule, add a message to the check.

## Implementer brief

If you make the edits yourself, follow this brief yourself. Otherwise, start the brief with the Work opening of `/freehand`, name the worktree, and add:

    Never push, open a PR, or change an external service.
    For a cut that affects code outside the repo, add a CI test of that contract, such as opening an old database.
    Pin: {command, or the area no pin covers}. Run each pin before your first edit and after your last. Stop and report each difference that the task's approved behavior changes do not explain.
    Treat each survey label as a claim: confirm the keeper or the evidence before you delete a test or code.
    Keep what ~/.claude/CLAUDE.md (Code and text) says never to remove, and each regression test of a fixed bug. Shrink such a test only if it still fails when you remove the protected code or revert the fix.
    Do not fix a bug outside your task.
    Report: pin results, survey labels you did not follow and why, bugs found, and the lines, comment lines, test count, and suite time, each before and after.

# 5. Accept each PR

Run `/quality-review` on the whole diff of each PR, and add to each reviewer's Intent:

    Name each deleted test, assertion, guard, and comment that the rubric says to keep. For subtraction and redesign, check the PR body's "no longer has to know" claim against the diff.

Each PR must pass these gates:

- Each pin gives the same result on base and head, except for the fixed bug or approved behavior changes.
- Under `## Known limits`, the PR body lists only each behavior change (affected inputs, old and new results, effects on older deployments), each pin difference, and each skipped check.
- Nothing is gone that `~/.claude/CLAUDE.md` (Code and text) says never to remove, and each changed doc statement matches the code.
- For subtraction and redesign, the PR body states what a reader no longer has to know. If you cannot state it, revert the change.
- The PR body reports the Implementer's numbers, but they are not a gate, a target, or a ranking.
- Each behavior change, redesign, or area without a pin has an Advise review from a model family other than the Implementer's.

# 6. Merge

When you are authorized to merge, merge the PRs one at a time. Before each, update the PR to the current base and wait for its CI. After each merge, run the pins and the tests that CI skips on the merged base. After the last merge, remove the worktrees of the pass.
