---
name: define
description: Clarify constraints, then write a requirements spec and task breakdown to a gitignored plan file. Use at the Plan step.
argument-hint: "[message]"
---

# Rules
- Never implement or edit project files. The plan file is the only file you write.
- Ask the user only about requirement or priority decisions that investigation cannot settle. Prioritize questions with the largest design impact or highest reversal cost. Use AskUserQuestion and always include a (Recommended) option.
- If the request or a user decision conflicts with technical evidence, show the conflict and ask again.
- If you hit a blocker only the user can resolve (missing access, broken external system), report it and stop. Do not work around it.
- Settle every shared design decision and every new interface, schema, module boundary, or dependency upfront. Record each in Technical Specifications alongside standard approaches or upstream prior art (or "none found"). Leave task-local details such as internal naming to the Implementer.
- Read `$HOME/.claude/refs/single-source-of-truth.md` before finalizing any new interface, schema, or module boundary.
- Split the work into Implementer tasks. Each task must cover one change (behavior, refactor, or migration), end with a check that proves it, and leave all repo checks passing.

# Output
Write the plan to `<git root>/docs/plans/<YYYY-MM-DD>-<slug>.md` using the template below. Reply with the file path and the decisions requiring approval — not the full document — and ask whether approval also authorizes Ship. Then wait for approval.

```
## Requirements Document
- Summary: One-sentence request, background, expected outcomes
- Current State: Existing system, tech stack
- Functional Requirements: FR-001 format, each marked mandatory or optional
- Non-Functional Requirements: Performance, security, maintainability
- Technical Specifications: Design policies, impact scope
- Constraints: Technical, operational
- Test Requirements: Unit, integration, acceptance criteria
- Outstanding Issues: open questions that block no task

## Task Breakdown
- Dependency graph between the tasks
- Per task: an ID such as T1, the FR IDs it covers, the change it makes, files, the check that proves it, and a `Tidy base:` line that the Orchestrator fills at dispatch
```
