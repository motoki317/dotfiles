---
name: freehand
description: Run Microsoft FreeHand, an OpenAI model, headless as the Implementer of one plan task or as a cross-model advisor. Use at the Implement step, at consult gates, or when asked for FreeHand, GPT, or a second opinion.
---

# FreeHand

Each FreeHand run does one of two jobs: Work, as the Implementer of one plan task, or Advise, as a read-only advisor from another model family. Nothing technical stops FreeHand from pushing, so its brief and your check after the run must.

## 1. Prepare the directory

FreeHand has no sandbox, so run it in a repo or worktree, never in `~`. Before its first run in a directory, mark the directory as trusted, so that FreeHand loads the directory's `AGENTS.md` and project skills:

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

Run it in the background with `timeout: 7200000`, and wait for the completion notice. Stdout is the final report. To correct a run, stop it and continue the session with the correction.

When you are FreeHand, run it in the foreground with `timeout_s: 7200`, because you have no subagents. Use it only for Work: a FreeHand advisor would have your model family.

## 4. Check for pushes

After each Work run, check `git log` and the remote for anything that FreeHand pushed.
