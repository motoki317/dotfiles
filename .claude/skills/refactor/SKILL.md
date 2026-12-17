---
name: refactor
description: Preserve behavior during whole-repo maintenance and fix bugs separately. Use when asked to refactor or maintain a whole repo, not for a refactor inside another task.
argument-hint: "[repo]"
---

Run a maintenance pass over a whole repo without changing its behavior. Plan the pass with `/define`, then ship the work in separate PRs by kind: dependency updates, subtraction, bug fixes, and docs and comments. Only a bug-fix PR can change behavior, and each bug-fix PR fixes one bug.

# 1. Pin each area's behavior

A pin is an existing check that shows whether an area's behavior changed. For each area of the repo, choose the strongest pin: the tests that cover the area, or, when no tests cover it, a diff of a built artifact between the base and the head (such as rendered manifests or a built site). A type check or a lint is not a pin. In the plan, record each pin's command and its result on the base commit, and list every area that no pin observes.

# 2. Survey each area

Spawn one read-only `reviewer` subagent per area, all in parallel, and instruct each one to:

- Review its area under Correctness and Simplicity in `$HOME/.claude/skills/quality-review/rubric.md`.
- State in one sentence what the area must do, and mark each part that is not needed for that sentence to hold.
- Look beyond caller searches for three kinds of dead code: code that only tests call, state that is written and never read (such as a table, an index, or a column), and branches that handle data, config, or keys in a form that an older version wrote.
- Label every test, table case, export, option, branch, and layer:
  - DELETE: for a test, name its keeper, a remaining test that catches the same bug. For code, give the evidence that nothing outside tests reaches it. For a branch that handles an older form, name the version that stopped writing that form.
  - MERGE: name the one or two cases that stay.
  - SIMPLIFY: describe the smaller form that checks or does the same thing.
  - KEEP: report only the count.
- List the bugs it finds.

From the survey, schedule only changes that keep the result the same for every input and stored record, including records from older deployments. Bug fixes are the only exception. If you cannot show that a change keeps the result, list it in the plan as a redesign proposal for the owner instead.

# 3. Write the plan

Write one plan per repo with `/define`, and name the Implementer in it. Schedule a PR for each kind in step 4 that the repo needs, and one per bug for bug fixes, in the order listed there.

# 4. Implement the PRs kind by kind

1. **Dependency updates.**
2. **Subtraction.** Apply each scheduled survey label and mark that removes code. Then delete what the cuts leave with no caller at all, such as helpers, fixtures, and hooks.
   - List in the plan each keeper that lives in a different package from the test it replaces, and confirm at Accept that each one still exists.
   - When you delete code that only tests call, make those tests check the same result another way, such as by reading the stored rows, and keep each of their assertions.
   - A function that reads stored data is code, not data: delete it on the evidence that no code calls it.
3. **Bug fixes.** Open one PR per bug, with the test that `~/.claude/CLAUDE.md` (Code) requires for a bug fix. When you find a bug while working on another kind, open a separate PR for it instead of fixing it in that PR.
4. **Docs and comments.**
   - Docs: write them with `/tech-writing`. Give each topic one home and link to it from elsewhere. Keep every code block, command, and config key byte-identical to the base unless the plan names its correction. Check that every link and anchor resolves. Follow the quick start as a new user does, and state in the PR where the run stopped and what you did not check.
   - Comments: split every tracked file that holds code comments, including SQL, build files, and CI workflows, among `reviewer` subagents as in the survey. Treat comments that users read as documentation, such as those in an example config, as docs. Instruct each reviewer to give every group of comments one verdict under Comments in `$HOME/.claude/skills/quality-review/rubric.md`: delete it, encode it (replace it with a check that enforces what it says), or keep it. Include every encoding in this PR, even when it changes production code. Keep license headers verbatim, and reword every other kept comment to fit the file's line width.
   - Before you delete a comment as encoded, break its rule once, such as by changing the guarded code or adding a forbidden call, and record the check's failure output in the plan. The output must state the rule. If it does not, add a message to the check.

## Implementer brief

If you make the edits yourself, apply the checks in this brief yourself. Otherwise, start the Implementer's brief with the Work opening of `/freehand`, name its worktree, and add:

    Never push, open a PR, or change an external service.
    For a cut that reaches beyond the repo, add a CI test of the affected contract, such as opening an old database. Leave to the owner only the checks that need real traffic or data, and do not wait for them.
    Pin: {command, or the area no pin covers}. Run each available pin before your first edit and after your last. Stop and report any difference that the task's approved behavior changes do not explain.
    Treat each survey label as a claim to check. Delete a test only after you open the keeper that the survey names and confirm that it catches the same bug. Delete code only after you confirm the evidence that the survey gives for it.
    Keep what the never-simplify-away rule in ~/.claude/CLAUDE.md (Code) protects, and keep every regression test of a fixed bug, even when another test also catches that bug. Shrink a test of protected code or of a fixed bug only if the test still fails when you remove that code or revert the fix.
    Do not fix a bug that is not part of your task.
    Report: the pin results before and after, each survey label you did not follow and why, the bugs you found, and the lines, comment lines, test count, and suite time before and after.

# 5. Accept each PR

Run `/quality-review` on the whole diff of every PR, and add these lines to each reviewer's Intent:

    Name each deleted test, assertion, guard, and comment to restore: a test, assertion, or guard that Simplicity in the rubric says to keep, or a comment that Comments in the rubric keeps. For subtraction and redesign, check the PR body's claim of what a reader no longer has to know against the diff.

If you cannot spawn reviewers, send this review as an Advise brief to `/freehand` (or `/gemini` on user request) instead of reviewing it yourself.

Each PR must pass these gates:

- Each available pin gives the same result on the base and the head. A bug-fix PR can differ only in the fixed bug, and a redesign that the owner approved can differ only in what its approved behavior changes cause.
- Under `## Known limits`, the PR body lists every behavior change (the affected inputs, the old and new results, and the effects on older deployments or their data), every pin difference, and every skipped check, and nothing else. If the repo has no CI, the body states the local run elsewhere.
- Nothing that the never-simplify-away rule protects is gone.
- Every changed statement in the docs matches the code.
- For subtraction and redesign, the PR body (`/pr`) states what a reader no longer has to know. If you cannot state it, revert the change.
- The PR body reports the Implementer's numbers before and after, plus coverage where the toolchain prints it. These numbers are readouts: do not gate on them, set targets for them, or rank by them.
- Any behavior change, redesign, or area without a pin has an Advise review from a model family other than the Implementer's.

# 6. Merge

Once you are authorized to merge, merge the PRs one at a time. Before each merge, update the PR to the current base and wait for its CI, because PRs that passed CI alone can break the base together. After each merge, check out the merged base branch and run the available pins and the tests that CI skips. When the last PR merges, remove the run's worktrees.
