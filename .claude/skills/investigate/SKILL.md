---
name: investigate
description: Enumerate competing hypotheses and confirm the cause with evidence. Use to diagnose an error, failing test, or anomaly before any fix is written.
argument-hint: "<error-or-symptom>"
---

Make no edits until one hypothesis is Confirmed.

1. Rank competing hypotheses, each with its evidence. Include one that does not blame the latest change, and one outside this repo, such as a known upstream issue.
2. Test the top one first, and mark it Confirmed, Refuted, or Inconclusive with the evidence.
3. Mark a cause Confirmed only if it explains every reported symptom under the reported conditions.
4. If the user perceives a fault that your measurement does not show, you measure at the wrong place. Run the same input through a path that is known to be good, and split the chain there.
5. If the user must check each try by hand, stop after the second one. Record one real input and its expected result, and iterate alone until they agree.
6. If none is Confirmed, trace the logs and reproduce the symptom locally. If still none is, report "inconclusive" with the missing observation, the check that can make it, and what blocks that check.

Report the root cause, the evidence chain, and your confidence. Add the suggested fix, its risks, other code with the same defect, and each rejected hypothesis with the reason.
