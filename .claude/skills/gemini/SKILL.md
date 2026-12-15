---
name: gemini
description: Run Gemini 4 Neon High through agy, headless, as a read-only cross-model advisor. Use only when the user explicitly asks for Gemini or Neon, or a skill such as tech-writing calls for it.
---

# Gemini

Run it in the repo or worktree that the question is about, in the background, and wait for completion. Stdout is the answer.

```bash
cd <dir> && agy -p "$(cat brief.md)" --model gemini-4-neon-high --dangerously-skip-permissions \
  --settings '{"agentMode":"auto"}' --print-timeout 30m > <scratchpad>/gemini.md 2> <scratchpad>/gemini.log
```

- agy takes the prompt as an argument. `-p -` does not read stdin.
- `agentMode` `auto` keeps the turn going: with `strict`, a headless turn ends right after the first file read.
- Start the brief with "You are a read-only advisor from another model family. Change no files, no git state, and nothing in external services such as ClickUp, Sentry, or Slite." Name the files to read, the decision, and your reasoning. Ask numbered questions and request findings by severity with `file:line` evidence.
- `agy usage` shows the Gemini quota left. If it is used up, consult the other advisors and say that Gemini did not run.
