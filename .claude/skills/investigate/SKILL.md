---
name: investigate
description: Enumerate competing hypotheses and confirm the cause with evidence. Use to diagnose an error, failing test, or anomaly before any fix is written.
argument-hint: "<error-or-symptom>"
---

# Rules
- Make no edits until one hypothesis is Confirmed. If none can be confirmed, report the findings and open questions.
- Before testing, list at least 3 ranked hypotheses with supporting evidence. At least one must not blame the most recent change, and at least one must look outside this repo (search upstream dependency issues).
- Test the top hypothesis first. Mark each Confirmed, Refuted, or Inconclusive with evidence, and re-rank after every test.
- A Confirmed cause must explain all reported symptoms under the reported conditions.

# Report
- root cause, evidence chain, and confidence
- any reported symptoms left unexplained
- suggested fix, its risks, and similar at-risk code
- rejected hypotheses and why
