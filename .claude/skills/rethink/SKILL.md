---
name: rethink
description: Question intent and design to simplify a target, even if behavior changes. Use for large tasks or when asked to clean up, simplify, redesign, or rethink something (「きれいにして」「シンプルにして」「見直して」).
argument-hint: "[target]"
---

# Intent

Read the available original requests and transcripts. For conflicting past requests, prefer the latest unless it was a one-off. Treat history as evidence, not authority to override current requirements.

State in two to four sentences, in the requester's words, who needs what outcome. Flag requests that work against it and goals worth challenging. Explain why.

# Options

Rank up to five decisions by their impact on that outcome. Check whether the measure of success actually tests it. For each disputed decision, compare distinct alternatives from conservative to radical. Include one that eliminates the work. Choose the simplest design that meets the requirements.

Describe what you would build from scratch today. For code, specify the module layout, types, and call graph. For a failure, check whether the structure or instructions cause it.

# Cuts

Treat each of these as a cut, and keep it only with a stated reason:

- A cache, retry, fallback, queue, or job: remove it and measure. If nothing breaks or slows down, it stays removed.
- Two formats or paths for one thing: keep one.
- A setting that nobody changes: hardcode the value in use.
- A layer for a future that did not come: replace it with the direct version.
- State kept in several places: give it one home.
- A workaround for one example: fix the general case.
- A rule, section, or handoff that changes no decision. For house assets, apply `$HOME/.claude/META.md` before you cut.

Count a cut only if a reader needs to know less across the whole target, not if it moves complexity elsewhere. For each cut, name the failure or slowdown to test for. Keep protections required by `CLAUDE.md` (Code).

# Report and plan

Before editing the target, run the simplest applicable checks: try a known good and bad input or reconcile a total. Inspect the full output. Investigate failures first.

Report the intent, ranked decisions, gaps between expected and observed outcomes, alternatives, recommendation, and proposed cuts. Cite the source or command for checked claims. Mark inferences and missing evidence. Report current size and estimated size after cuts. Number unresolved user decisions in one batch, and end with one line that asks whether to proceed on your judgment for all of them. A yes also approves the plan that follows. Continue independent read-only checks while waiting.

For analysis only, stop here. For whole-repo maintenance that must preserve behavior, continue with `/refactor`. For other tasks outside redesign or simplification, return the findings to the normal Plan step without repeating `/rethink`.

For a simplification or other redesign, consult the advisors on the target design before plan approval. In `/define`, make each gap from the current design a task. For each behavior change, name the affected inputs or stored data and the old and new results, including effects on older deployments. For repo PRs, name the Implementer and include the Pin step of `/refactor` in this plan.

# Execute

After plan approval, test one small slice end to end as a first-time user before applying it everywhere. Compare behavior and performance before and after removal. For prose, use `/tech-writing`.

For repo PRs, follow the Implementer brief and Accept steps of `/refactor`. Supply cut evidence and test keepers in place of survey labels.
