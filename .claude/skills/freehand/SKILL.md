---
name: freehand
description: Run Microsoft FreeHand, an OpenAI model, headless as the Implementer of one plan task or as a cross-model advisor. Use at the Implement step, at consult gates, or when asked for FreeHand, GPT, or a second opinion.
---

# FreeHand

FreeHand has no sandbox — run it in a repo or worktree, never in `~`. Trust each new directory first so FreeHand loads its `AGENTS.md` and project skills:

```bash
"$(dirname "$(readlink -f "$(command -v freehand)")")/python" -I -c 'import sys, pathlib; from freehand import session; session.set_trust(pathlib.Path(sys.argv[1]), True)' <dir>
```

Run in the background with `timeout: 7200000` and wait for completion. Stdout is the final report.

Inside FreeHand, which has no subagents, run it in the foreground with `timeout_s: 7200`. Use it there only to dispatch Implementer tasks, because a FreeHand advisor shares your model family.

```bash
cd <dir> && freehand -p - < brief.md 2> <scratchpad>/freehand.log      # new session
cd <dir> && freehand -c -p - < next.md 2> <scratchpad>/freehand.log    # continue the folder's last session
```

To steer a run, stop it and continue with the correction.

- **Work:** start the brief with "You are the Implementer. Run the Implementer loop on task <ID> of <plan file>. Begin your report with STATUS: COMPLETE, PARTIAL, or BLOCKED." Include only decisions made in this session. Afterward, check `git log` and the remote.
- **Advise:** start the brief with "You are a read-only advisor from another model family. Change no files, no git state, and nothing in external services such as ClickUp, Sentry, or Slite." Name the files to read, the decision, and your reasoning. Ask numbered questions and request findings by severity with `file:line` evidence.
