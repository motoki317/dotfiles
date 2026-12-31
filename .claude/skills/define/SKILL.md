---
name: define
description: Question a request's intent and design, then write a requirements spec and task breakdown to a gitignored plan file. Use at the Design step, or when asked to clean up, simplify, redesign, or rethink something (「きれいにして」「シンプルにして」「見直して」).
argument-hint: "[target or message]"
---

Question the request's intent and design, then write a plan file for the user to approve. For whole-repo maintenance that must keep behavior, start with `/refactor`.

Write only the plan file. If only the user can resolve a blocker, report it and stop. Do not work around it.

# 1. Intent

Write the intent in two to four sentences, in the requester's words. Check whether the stated measure of success would show that the intent is met. Write beside it what the work leaves out on purpose.

# 2. Options

Rank the decisions the work needs, at most five, by effect on the intent.
- For each decision that is not obvious, compare across the whole system one option that follows the existing design, one that changes it, and one that removes the work.
- For a redesign or a new component, describe what you would build from the start today.
- For a failure, check whether the structure or the instructions cause it.

Decide here each question that more than one task shares, and each new interface, schema, module boundary, or dependency. Record each beside the standard approach or upstream prior art, or "none found". Leave details inside one task to the Implementer.

# 3. Cuts

Keep each of these only with a stated reason, and name the failure or slowdown to test for:

- A cache, retry, fallback, queue, or job: remove it and measure. If nothing breaks or slows down, it stays removed.
- Two formats, paths, or copies of one thing, including a special case for one example: keep one general version.
- A feature that needs repair or migration: check in logs or data that somebody uses it.
- A setting nobody changes, or a layer for a future that did not come: use the value or direct code.
- A rule, section, or handoff that changes no decision. For the rules and skills in `~/.claude`, apply `$HOME/.claude/META.md`.

# 4. Check

Run the simplest checks that apply, such as a known good and bad input. Cite the source or command behind each checked claim, and mark inferences. If the user asked only for analysis, report sections 1 to 4 and stop.

# 5. Plan

Split the work into Implementer tasks, each one change that ends with a check that proves it. For a redesign:
- Make T1 one small change that proves the design from end to end, used as a first-time user uses it.
- For each behavior change, name the affected inputs or data, the old and new results, and the effects on older deployments.
- For a whole repo, take the pins, the Implementer brief, and the Accept gates from `/refactor`.

Write the plan to `<git root>/docs/plans/<YYYY-MM-DD>-<slug>.md`, and omit empty sections:

```
## Requirements Document
- Summary: intent, background, expected outcomes
- Current State: the system, and the checks you ran with results
- Functional Requirements: FR-001 format, each mandatory or optional
- Non-Functional Requirements: the targets for performance and cost, and how the design meets them
- Technical Specifications: the ranked decisions, options, recommendation, impact
- Cuts: with current and estimated size
- Constraints
- Test Requirements: acceptance criteria
- Outstanding Issues: open questions that block no task

## Task Breakdown
- Dependency graph
- Per task: ID (T1), FR IDs, change, files, proving check, and a `Tidy base:` line that the Orchestrator fills at dispatch
```

# 6. Ask for approval

First review the design as step 2 of the loop in `~/.claude/CLAUDE.md` says.

Reply with the file path, not the document. In one numbered list, give the decisions that investigation cannot settle, each with your recommendation, the costliest to reverse first. End with one line that asks whether to proceed on all your recommendations, and whether that also authorizes Ship. A yes approves the plan.
