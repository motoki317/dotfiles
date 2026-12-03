---
name: freehand-advise
description: Cross-model second opinion from Microsoft FreeHand, running an OpenAI model. Use at Orchestrator consult gates, on an open design choice, or when asked for a FreeHand, GPT, or second opinion.
---

# FreeHand advisor

`freehand-run` reads the brief from stdin, and stdout is the verdict. Flags: `freehand-run --help`.

```bash
freehand-run advise -C <repo> --log <scratchpad>/advise-<slug>.jsonl < brief.md
freehand-run advise --resume <id> < followup.md   # only after the run exits (its banner shows <id>)
```

FreeHand sees only the brief and the repo. In the brief, name the files to read first and the decision, and state your load-bearing reasoning. Ask numbered questions, and request findings by severity, each with file:line evidence.

FreeHand has no sandbox, so an advise run stays read-only only because its preamble asks. Do not run one while uncommitted work in the repo matters, unless you can check `git status` after it.

Act on the gated decision only after you read the verdict.
