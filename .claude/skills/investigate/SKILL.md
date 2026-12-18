---
name: investigate
description: Enumerate competing hypotheses and confirm the cause with evidence. Use to diagnose an error, failing test, or anomaly before any fix is written.
argument-hint: "<error-or-symptom>"
---

Make no edits until one hypothesis is Confirmed.

# Steps

1. List the competing hypotheses, ranked, each with the evidence that supports it. Include at least one that does not blame the most recent change. Include at least one outside this repo, such as a known issue in an upstream dependency (search its issues).
2. Test the top hypothesis first. Mark it Confirmed, Refuted, or Inconclusive with the evidence.
3. Mark a cause Confirmed only if it explains every reported symptom under the reported conditions.
4. If no hypothesis is Confirmed, trace the available logs and try to reproduce the symptom locally. If none is Confirmed after that, report "inconclusive". Name the missing observation, the next check that can make it, and what stops you from running that check.

# Report

- The root cause, the chain of evidence, and your confidence.
- The suggested fix, its risks, and other code that has the same defect.
- The rejected hypotheses, and why you rejected each.
