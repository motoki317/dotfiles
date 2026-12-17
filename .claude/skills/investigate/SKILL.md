---
name: investigate
description: Enumerate competing hypotheses and confirm the cause with evidence. Use to diagnose an error, failing test, or anomaly before any fix is written.
argument-hint: "<error-or-symptom>"
---

Find the cause of an error, a failing test, or an anomaly by testing competing hypotheses, and confirm it with evidence before anyone writes a fix. Make no edits until one hypothesis is Confirmed.

# Steps

1. List the competing hypotheses, ranked, each with the evidence that supports it. Include at least one that does not blame the most recent change, and at least one that looks outside this repo, such as a known issue in an upstream dependency (search its issues).
2. Test the top hypothesis first. Mark it Confirmed, Refuted, or Inconclusive with the evidence, and rank the list again after every test.
3. Mark a cause Confirmed only if it explains every reported symptom under the reported conditions.
4. If no hypothesis is Confirmed, trace the available logs and try to reproduce the symptom locally. If none is Confirmed after that, report "inconclusive" with the missing observation, the next check that can make it, and what stops you from running that check.

# Report

- The root cause, the chain of evidence, and your confidence.
- Any reported symptom that the cause leaves unexplained.
- The suggested fix, its risks, and other code at the same risk.
- The rejected hypotheses, and why you rejected each.
