---
name: gemini
description: Run Gemini 4 Carbon High through agy, headless, as a read-only cross-model advisor. Use for a second opinion, when the user asks for Gemini, Carbon, or Neon, or when a skill such as tech-writing calls for it.
---

Run agy in the background in the repo in question:

```bash
cd <dir> && agy -p "$(cat brief.md)" --model gemini-4-carbon-high --dangerously-skip-permissions \
  --settings '{"agentMode":"auto"}' --print-timeout 30m > <scratchpad>/gemini.md 2> <scratchpad>/gemini.log
```

- If the user asks for Neon, use `gemini-4-neon-high`.
- `-p -` does not read stdin.
- With `"agentMode":"strict"`, a headless run ends after its first file read.
- Start the brief with "You are a read-only advisor from another model family. Change no files, no git state, and nothing in external services." Ask for findings by severity.
- If `agy usage` shows no quota left, say that Gemini did not run.
