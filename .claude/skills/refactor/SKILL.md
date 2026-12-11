---
name: refactor
description: Plan and run a maintenance pass over a whole repo, one kind of change per PR. Use when asked to refactor, clean up, or maintain a whole repo, not for a refactor inside another task.
argument-hint: "[repo]"
---

# Plan

1. **Pin.** For each area, choose the strongest existing check that observes its behavior: the tests that cover it, or a diff of the built artifact between base and head (such as rendered manifests or a built site) when no tests cover it. A type check or lint is not a pin. Record each command and its result on the base commit in the plan, and list every area that no pin observes.
2. **Survey.** Spawn read-only `reviewer` subagents in parallel, one per area. Instruct each reviewer to evaluate its area against Correctness and Simplicity in `$HOME/.claude/skills/quality-review/rubric.md` and label every test, table case, export, option, branch, and layer. Require each reviewer to look beyond caller searches for three kinds of dead code: code that only tests call, state that is written and never read (such as a table, an index, or a column), and branches that handle data, config, or keys in a form that an older version wrote.
   - DELETE: for a test, name its keeper (a remaining test that catches the same bug). For code, give the evidence that nothing outside tests reaches it. For a branch that handles an older form, name the version that stopped writing that form.
   - MERGE: name the one or two cases that stay.
   - SIMPLIFY: describe the smaller form that checks or does the same thing.
   - KEEP: report the count only.

   Instruct each reviewer to state in one sentence what its area must do, mark each part not needed for that sentence to hold, and list the bugs it encounters.
3. **Plan.** Write one plan per repo with `/define`, and name the Implementer in it. Schedule one PR for each kind below that the repo needs, in the order listed under `# Kinds`. Put each question for the owner, such as a check on real data, in the plan so the owner answers it at plan approval.

# Kinds

1. **Dependency updates.**
2. **Subtraction.** Apply each survey label and mark that removes code, then delete what the cuts leave with no caller at all (helpers, fixtures, hooks). List in the plan each keeper that lives in a different package from the test it replaces, and confirm at Accept that each one still exists.
   - When you delete code that only tests call, make those tests check the same result another way, such as by reading the stored rows, and keep each of their assertions.
   - When a cut reaches past the repo (such as an endpoint, a flag, or stored data), back the cut with a CI test of the change, such as opening a database in the old shape. Leave to the owner only the check on real traffic or data, and do not hold the cut for it or for the owner's answer. A function that reads stored data is code, not data: delete it on the evidence that no code calls it.
   - A cut changes behavior when it removes a guard, a fallback, a case, or a stored field: name the input or data that now gets a different result, or show that none exists. Name each behavior change in the plan, including what an older deployment or its data now gets. List each behavior change and each check that the PR did not run under `## Known limits` in the PR, and put nothing else there.
3. **Architecture.** Name the target shape: the module layout, types, and call graph that you choose if you write this code from scratch today. Turn each gap between that shape and the existing code into a `/define` task. Consult the advisors on the shape before plan approval.
4. **Bug fixes.** Open one PR per bug, including the test that `~/.claude/CLAUDE.md` (Code) requires for a bug fix. When you encounter a bug during another kind, open a separate PR for it instead of fixing it in that PR.
5. **Docs and comments.**
   - Docs: write with `/tech-writing`. Give each topic one home and link to it from elsewhere. Keep every code block, command, and config key byte-identical to the base unless the plan names its correction. Resolve every link and anchor. Follow the quick start as a new user, and state in the PR where the run stopped and what you did not check.
   - Comments: split every tracked file that holds code comments, including SQL, build files, and CI workflows, among `reviewer` subagents as in the survey. Comments that users read as documentation, such as those in an example config, belong to Docs. Instruct each reviewer to return one verdict for every comment group, chosen by the first step that applies:
     1. Delete narration, history, duplicates, and text that a name already says.
     2. Keep a reason that a dependency, platform, or protocol forces as a comment at the code that it explains, because a test elsewhere does not show that reason to the next editor. If the reason forbids a call, replace the comment with a lint rule that forbids the call and gives the reason in its message.
     3. Encode a rule about our own code, then delete the comment. Replace a call to avoid with a lint rule that forbids it. Extract an unexplained value or block into a named constant or function. Enforce a required order or precondition with a type, a code shape that cannot break it, or a test. Move a comment in a test into an assertion message or a subtest name. A test checks an order between concurrent operations only for the timings that it runs, so encode such an order only with a type or a code shape, or keep the comment. If nothing fails when you break the guarded code, add the check. Include an encoding in this PR even when it changes production code.
     4. Keep a license header, a contract that callers or implementers in other packages rely on (such as the doc of an interface), an issue link, and a rule about our own code that no small change can enforce.

     Keep a license header verbatim. Reword each other comment that you keep to one or two lines within the file's line width.

     Before you delete a comment as encoded, break the rule once, such as by changing the guarded code or adding a forbidden call, and record the check's failure output in the plan. The output must state the rule. If it does not, add a message to the check.

# Implementer brief

Start the Implementer's brief with the Work opening of `/freehand`, name its worktree, and add:

    Never push, open a PR, or change an external service.
    Pin: {command}. Run it before your first edit and after your last. If the result differs and the task names no behavior change, stop and report.
    Treat each survey label as a claim to check. Delete a test only after you open the keeper that the survey names and confirm that it catches the same bug. Delete code only after you confirm the evidence that the survey gives for it.
    Keep what the never-simplify-away rule in ~/.claude/CLAUDE.md (Code) protects and every regression test of a fixed bug, even when another test also catches that bug. Shrink a test of protected code or of a fixed bug only if the test still fails when you remove that code or revert the fix.
    Do not fix a bug that is not part of your task.
    Report: the pin result before and after, each survey label you did not follow and why, the bugs you encountered, and lines, comment lines, test count, and suite time before and after.

# Accept

Run `/quality-review` on the whole diff of every PR, and add these lines to the Intent of each reviewer: "Name each deleted test, assertion, guard, and comment to restore: a test, assertion, or guard that Simplicity in the rubric says to keep, or a comment that these steps keep: {steps 2 to 4 of Comments above}. Check the PR body's claim of what a reader no longer has to know against the diff." If you cannot spawn reviewers, run this review as an Advise brief on `/gemini` or `/freehand` instead of reviewing it yourself. Each PR must pass these gates:

- The pin gives the same result on base and head, or `## Known limits` names each difference. If the repo has no CI, the PR body states the local run.
- Nothing that the never-simplify-away rule protects is gone.
- Every changed statement in the docs matches the code.
- The PR body (`/pr`) states what a reader no longer has to know. If you cannot state it, revert the change.
- The PR body reports the Implementer's numbers before and after, plus coverage where the toolchain prints it. Treat these numbers as readouts: do not gate on them, set targets for them, or rank by them.
- A PR that changes behavior or touches an area without a pin gets an Advise review (`/freehand` or `/gemini`) from a model family other than the Implementer's.

Merge the PRs one at a time. Before each merge, update the PR to the current base and wait for its CI: PRs that passed CI alone can break the base together. After each merge, check out the merged base branch and run the pin and the tests that CI skips. When the last PR merges, remove the run's worktrees.
