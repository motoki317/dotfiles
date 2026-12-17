---
name: define
description: Question a request's intent and design, then write a requirements spec and task breakdown to a gitignored plan file. Use at the Plan step, or when asked to clean up, simplify, redesign, or rethink something (「きれいにして」「シンプルにして」「見直して」).
argument-hint: "[target or message]"
---

Question the request's intent and design, check the facts the plan rests on, and write a requirements spec and a task breakdown to a plan file for the user to approve. For whole-repo maintenance that must keep behavior, start with `/refactor`, whose plan step calls this skill.

Write only the plan file: do not implement anything or edit project files. If you hit a blocker that only the user can resolve, such as missing access or a broken external system, report it and stop without working around it.

# 1. Intent

Write the intent (`~/.claude/CLAUDE.md`, Core Values) in two to four sentences, in the requester's words. Check whether the stated measure of success would actually show that the intent is met.

# 2. Options

List the decisions the work needs, at most five, ranked by their impact on the intent. For each decision that is not obvious, compare options from conservative to radical across the whole system (`~/.claude/CLAUDE.md`, Code): one that follows the existing design, one that changes it, and one that removes the work. For a redesign or a new component, describe what you would build from scratch today, which for code means the module layout, the types, and the call graph. If the request is about a failure, check whether the structure or the instructions cause it.

Settle here every design decision that more than one task shares, and every new interface, schema, module boundary, or dependency. Record each in Technical Specifications beside the standard approaches or upstream prior art, or "none found". Read `$HOME/.claude/refs/single-source-of-truth.md` before you settle a new interface, schema, or module boundary. Leave details inside one task, such as internal naming, to the Implementer.

# 3. Cuts

Treat each of these in the target as a cut, and keep it only with a stated reason:

- A cache, retry, fallback, queue, or job: plan to remove it and measure. If nothing breaks or slows down, it stays removed.
- Two formats, paths, or copies of one thing, including a special case for one example: keep one general version.
- A setting that nobody changes, or a layer for a future that did not come: replace it with the value or the direct code in use.
- A rule, section, or handoff that changes no decision. For the shared rules and skills in `~/.claude`, apply `$HOME/.claude/META.md` before you cut.

A change that moves complexity elsewhere is not a cut. For each cut, name the failure or slowdown to test for. Keep what `~/.claude/CLAUDE.md` (Code) says never to simplify away.

# 4. Check

Before you split the work into tasks, run the simplest checks that apply, such as a known good and a known bad input, or a total reconciled against its source. Read the full output, and investigate failures first. Cite the source or command behind each checked claim, and mark inferences and missing evidence.

If the user asked only for analysis, report sections 1 to 4 and stop.

# 5. Plan

Split the work into tasks for the Implementer. Each task makes one change (a behavior change, a refactor, or a migration), ends with a check that proves it, and leaves all repo checks passing. For a redesign or a simplification:

- Make each gap between the current and the target design a task. Make T1 one small slice that proves the design end to end, used as a first-time user uses it, before the tasks that apply it everywhere.
- For each behavior change, name the affected inputs or stored data, the old and new results, and the effects on older deployments.
- For a whole repo, take from `/refactor` its pins (step 1), its Implementer brief, and its Accept gates (step 5). In place of its survey labels, use the evidence for each cut and the keeper of each deleted test, a remaining test that catches the same bug.
- Consult an advisor (`~/.claude/CLAUDE.md`, Advisors) on the target design before you ask for approval.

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

# 6. Ask for approval

Reply with the file path, not the full document. List the decisions that investigation cannot settle in one numbered batch, largest design impact or reversal cost first, each with your recommendation. End with one line that asks whether to proceed on your recommendations for all of them, and whether that approval also authorizes Ship. A yes approves the plan. Continue independent read-only checks while you wait.
