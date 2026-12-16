---
name: define
description: Question a request's intent and design, then write a requirements spec and task breakdown to a gitignored plan file. Use at the Plan step, or when asked to clean up, simplify, redesign, or rethink something (「きれいにして」「シンプルにして」「見直して」).
argument-hint: "[target or message]"
---

Write only the plan file. Do not implement or edit project files. If you hit a blocker that only the user can resolve (missing access, a broken external system), report it and stop without working around it.

# 1. Intent

Write the intent (`CLAUDE.md`, Core Values) in two to four sentences, in the requester's words. Check whether the measure of success actually tests it.

# 2. Options

Rank up to five decisions by their impact on the intent. For each decision that is not obvious, compare options from conservative to radical across the whole system (`CLAUDE.md`, Code), including one that follows the existing design, one that changes it, and one that removes the work. For a redesign or a new component, describe what you would build from scratch today (for code: the module layout, types, and call graph). For a failure, check whether the structure or instructions cause it.

Settle every shared design decision and every new interface, schema, module boundary, or dependency here, and record each in Technical Specifications beside standard approaches or upstream prior art (or "none found"). Read `$HOME/.claude/refs/single-source-of-truth.md` before you settle a new interface, schema, or module boundary. Leave task-local details such as internal naming to the Implementer.

# 3. Cuts

Treat each of these in the target as a cut, and keep it only with a stated reason:

- A cache, retry, fallback, queue, or job: plan to remove it and measure. If nothing breaks or slows down, it stays removed.
- Two formats, paths, or copies of one thing, including a special case for one example: keep one general version.
- A setting that nobody changes, or a layer for a future that did not come: replace it with the value or the direct code in use.
- A rule, section, or handoff that changes no decision. For house assets, apply `$HOME/.claude/META.md` before you cut.

A change that moves complexity elsewhere is not a cut. For each cut, name the failure or slowdown to test for. Keep what `CLAUDE.md` (Code) says never to simplify away.

# 4. Check

Before you plan any edit, run the simplest checks that apply, such as a known good and bad input or a reconciled total. Inspect the full output, and investigate failures first. Cite the source or command for each checked claim, and mark inferences and missing evidence.

For analysis only, report sections 1 to 4 and stop. For whole-repo maintenance that must preserve behavior, use `/refactor`, whose Plan step returns here.

# 5. Plan

Split the work into Implementer tasks. Each task must cover one change (behavior, refactor, or migration), end with a check that proves it, and leave all repo checks passing. For a redesign or simplification:

- Make each gap from the current design a task. Make T1 one small slice that proves the design end to end, used as a first-time user uses it, before the tasks that apply it everywhere.
- For each behavior change, name the affected inputs or stored data and the old and new results, including effects on older deployments.
- For a repo, take the Pin step, Implementer brief, and Accept gates from `/refactor`, with cut evidence and test keepers in place of survey labels.
- Consult an advisor (`CLAUDE.md`, Advisors) on the target design before you ask for approval.

Write the plan to `<git root>/docs/plans/<YYYY-MM-DD>-<slug>.md`:

```
## Requirements Document
- Summary: the intent, background, and expected outcomes
- Current State: existing system, tech stack, and the checks you ran with their results
- Functional Requirements: FR-001 format, each marked mandatory or optional
- Non-Functional Requirements: performance, security, maintainability
- Technical Specifications: the ranked decisions with the options compared, the recommendation, and the impact scope
- Cuts: from section 3, with the current and estimated size
- Constraints: technical, operational
- Test Requirements: unit, integration, acceptance criteria
- Outstanding Issues: open questions that block no task

## Task Breakdown
- Dependency graph between the tasks
- Per task: an ID such as T1, the FR IDs it covers, the change it makes, files, the check that proves it, and a `Tidy base:` line that the Orchestrator fills at dispatch
```

Reply with the file path, not the full document. List the decisions that investigation cannot settle in one numbered batch, largest design impact or reversal cost first, each with your recommendation. End with one line that asks whether to proceed on your recommendations for all of them, and whether that approval also authorizes Ship. A yes approves the plan. Continue independent read-only checks while you wait.
