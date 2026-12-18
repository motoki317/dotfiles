---
name: refactor
description: Preserve behavior during whole-repo maintenance and fix bugs separately. Use when asked to refactor or maintain a whole repo, not for a refactor inside another task.
argument-hint: "[repo]"
---

Run a maintenance pass over a whole repo without changing its behavior. Ship each kind of change in its own PR. Only a bug-fix PR, or a redesign that the owner approved, can change behavior, and each bug-fix PR fixes one bug.

# 1. Pin each area's behavior

A pin is an existing check that shows whether an area's behavior changed. For each area, choose the strongest pin:
- the tests that cover the area, or
- when no tests cover it, a diff of a built artifact between the base and the head, such as rendered manifests or a built site.

A type check or a lint is not a pin. In the plan, record each pin's command and its result on the base commit, and list each area that no pin observes.

# 2. Survey each area

Spawn one read-only `reviewer` subagent per area, all in parallel. Tell each one to:

- Review its area under Correctness and Simplicity in `$HOME/.claude/skills/quality-review/rubric.md`.
- State in one sentence what the area must do, and mark each part that this sentence does not need.
- Look past caller searches for three kinds of dead code: code that only tests call, state that is written and never read (such as a table, an index, or a column), and branches for data, config, or keys in a form that an older version wrote.
- Label each test, table case, export, option, branch, and layer:
  - DELETE: for a test, name its keeper, a remaining test that catches the same bug. For code, give the evidence that nothing outside tests reaches it. For a branch for an older form, name the version that stopped writing that form.
  - MERGE: name the one or two cases that stay.
  - SIMPLIFY: describe the smaller form that checks or does the same thing.
  - KEEP: report only the count.
- List the bugs it finds.

From the survey, schedule only changes that keep the result the same for every input and stored record, including records from older deployments. Bug fixes are the only exception. If you cannot show that a change keeps the result, list it in the plan as a redesign proposal for the owner.

# 3. Write the plan

Write one plan per repo with `/define`, and name the Implementer in it. Schedule one PR for each kind in step 4 that the repo needs, and one PR per bug, in the order of step 4.

# 4. Implement the PRs kind by kind

1. **Dependency updates.**
2. **Subtraction.** Apply each scheduled survey label that removes code. Then delete what the cuts leave with no caller, such as helpers, fixtures, and hooks.
   - In the plan, list each keeper that is in a different package from the test it replaces. At Accept, confirm that each one still exists.
   - When you delete code that only tests call, make those tests check the same result another way, such as by reading the stored rows. Keep each of their assertions.
   - A function that reads stored data is code, not data: delete it when the evidence shows that no code calls it.
3. **Bug fixes.** Open one PR per bug, with the test that `~/.claude/CLAUDE.md` (Code) requires for a bug fix.
4. **Docs and comments.**
   - Docs: write them with `/tech-writing`. Give each topic one home, and link to it from other places. Keep each code block, command, and config key byte-identical to the base, unless the plan names its correction. Check that each link and anchor resolves. Follow the quick start as a new user does, and state in the PR where the run stopped and what you did not check.
   - Comments: split all tracked files that hold code comments, including SQL, build files, and CI workflows, among `reviewer` subagents as in the survey. Treat comments that users read, such as those in an example config, as docs. Tell each reviewer to give each group of comments one verdict under Comments in `$HOME/.claude/skills/quality-review/rubric.md`:
     - delete it,
     - encode it: replace it with a check that enforces what it says, or
     - keep it.
   - Include each encoding in this PR, even when it changes production code. Keep license headers unchanged.
   - Before you delete a comment as encoded, break its rule once, such as by changing the guarded code or adding a forbidden call. Record the check's failure output in the plan. The output must state the rule. If it does not, add a message to the check.

## Implementer brief

If you make the edits yourself, follow this brief yourself. Otherwise, start the Implementer's brief with the Work opening of `/freehand`, name its worktree, and add:

    Never push, open a PR, or change an external service.
    For a cut that affects code outside the repo, add a CI test of the affected contract, such as opening an old database. Leave to the owner only the checks that need real traffic or data, and do not wait for them.
    Pin: {command, or the area no pin covers}. Run each available pin before your first edit and after your last edit. Stop and report each difference that the approved behavior changes of the task do not explain.
    Treat each survey label as a claim to check. Delete a test only after you open the keeper that the survey names and confirm that it catches the same bug. Delete code only after you confirm the evidence that the survey gives for it.
    Keep what ~/.claude/CLAUDE.md (Code) says never to remove, and keep each regression test of a fixed bug, even when another test also catches that bug. Make such a test smaller only if it still fails when you remove the protected code or revert the fix.
    Do not fix a bug that is not part of your task.
    Report: the pin results before and after, each survey label you did not follow and why, the bugs you found, and the lines, comment lines, test count, and suite time before and after.

# 5. Accept each PR

Run `/quality-review` on the whole diff of each PR, and add these lines to the Intent of each reviewer:

    Name each deleted test, assertion, guard, and comment that must come back: a test, assertion, or guard that Simplicity in the rubric says to keep, or a comment that Comments in the rubric keeps. For subtraction and redesign, compare the claim in the PR body of what a reader no longer has to know with the diff.

If you cannot spawn reviewers, send this review as an Advise brief to `/freehand` (or `/gemini` on user request). Do not review it yourself.

Each PR must pass these gates:

- Each available pin gives the same result on the base and the head. A bug-fix PR can differ only in the fixed bug. An approved redesign can differ only in what its approved behavior changes cause.
- Under `## Known limits`, the PR body lists each behavior change, each pin difference, and each skipped check, and nothing else. For a behavior change, give the affected inputs, the old and new results, and the effects on older deployments or their data. If the repo has no CI, state the local run in another part of the body.
- Nothing is gone that `~/.claude/CLAUDE.md` (Code) says never to remove.
- Each changed statement in the docs matches the code.
- For subtraction and redesign, the PR body (`/pr`) states what a reader no longer has to know. If you cannot state it, revert the change.
- The PR body reports the Implementer's numbers before and after, plus coverage where the toolchain prints it. Only report these numbers: do not use them as a gate, a target, or a ranking.
- Each behavior change, redesign, or area without a pin has an Advise review from a model family other than the Implementer's.

# 6. Merge

When you are authorized to merge, merge the PRs one at a time. Before each merge, update the PR to the current base and wait for its CI, because PRs that passed CI alone can break the base together. After each merge, check out the merged base branch, and run the available pins and the tests that CI skips. When the last PR merges, remove the worktrees of the pass.
