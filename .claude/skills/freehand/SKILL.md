---
name: freehand
description: Run Microsoft FreeHand, an OpenAI model, headless as the Implementer of one plan task or as a cross-model advisor. Use at the Implement step, at consult gates, or when asked for FreeHand, GPT, or a second opinion.
---

# FreeHand

FreeHand has no sandbox. Run it in a repo or a worktree, never in `~`. It loads a folder's AGENTS.md and project skills only if the folder is trusted, so trust each new folder first:

```bash
"$(dirname "$(readlink -f "$(command -v freehand)")")/python" -I -c 'import sys, pathlib; from freehand import session; session.set_trust(pathlib.Path(sys.argv[1]), True)' <dir>
```

Run it in the background with `timeout: 7200000`, and wait for the completion notice. Its stdout is the final report.

```bash
cd <dir> && freehand -p - < brief.md 2> <scratchpad>/freehand.log      # new session
cd <dir> && freehand -c -p - < next.md 2> <scratchpad>/freehand.log    # continue the folder's last session
```

To steer a run, stop it, then continue with the correction.

- **Work:** start the brief with "You are the Implementer. Run the Implementer loop on task <ID> of <plan file>. Begin your report with STATUS: COMPLETE, PARTIAL, or BLOCKED." Add only the decisions made in this session. After the run, check `git log` and the remote.
- **Advise:** start the brief with "You are a read-only advisor from another model family. Change no files and no git state." Name the files to read, the decision, and your reasoning. Ask numbered questions, and ask for findings by severity with file:line evidence.
