---
name: freehand
description: Run Microsoft FreeHand, an OpenAI model, headless as the Implementer of one plan task or as a cross-model advisor. Use at the Implement step, at consult gates, or when asked for FreeHand, GPT, or a second opinion.
---

# FreeHand

FreeHand is a headless agent on an OpenAI model. It does one of two jobs per run: Work, as the Implementer of one plan task, or Advise, as a read-only advisor from another model family.

## 1. Prepare the directory

FreeHand has no sandbox, so run it in a repo or worktree, never in `~`. Before its first run in a directory, trust the directory so that FreeHand loads the directory's `AGENTS.md` and project skills:

```bash
"$(dirname "$(readlink -f "$(command -v freehand)")")/python" -I -c 'import sys, pathlib; from freehand import session; session.set_trust(pathlib.Path(sys.argv[1]), True)' <dir>
```

## 2. Write the brief

Start the brief with the opening for its job:

- **Work:** "You are the Implementer. Run the Implementer loop on task <ID> of <plan file>. Begin your report with STATUS: COMPLETE, PARTIAL, or BLOCKED." After the opening, add only the decisions made in this session.
- **Advise:** "You are a read-only advisor from another model family. Change no files, no git state, and nothing in external services such as ClickUp, Sentry, or Slite." Then name the files to read, the decision, and your reasoning. Ask numbered questions, and ask for findings by severity with `file:line` evidence.

## 3. Run it

```bash
cd <dir> && freehand -p - < brief.md 2> <scratchpad>/freehand.log      # new session
cd <dir> && freehand -c -p - < next.md 2> <scratchpad>/freehand.log    # continue the folder's last session
```

Run it in the background with `timeout: 7200000` and wait for the completion notice. Stdout is the final report. To steer a run, stop it and continue the session with the correction.

Inside FreeHand, which has no subagents, run it in the foreground with `timeout_s: 7200`. Use it there only for Work: a FreeHand advisor would share your model family.

Only its instructions keep FreeHand from pushing, so after each Work run, check `git log` and the remote for anything it pushed.
