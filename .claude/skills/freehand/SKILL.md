---
name: freehand
description: Run Microsoft FreeHand, an OpenAI model, headless as the Implementer of one plan task or as a cross-model advisor. Use at the Implement step, at consult gates, or when asked for FreeHand, GPT, or a second opinion.
---

Each FreeHand run does one job: Work, as the Implementer of one plan task, or Advise. Nothing technical stops it from pushing or changing state, so the brief and your check must.

1. FreeHand has no sandbox: run it in a repo or worktree, never in `~`. Trust the directory first, or it skips `AGENTS.md` and project skills:
   ```bash
   "$(dirname "$(readlink -f "$(command -v freehand)")")/python" -I -c 'import sys, pathlib; from freehand import session; session.set_trust(pathlib.Path(sys.argv[1]), True)' <dir>
   ```
2. Start the brief with the opening for its job:
   - **Work:** "You are the Implementer. Run the Implementer loop on task <ID> of <plan file>. Begin your report with STATUS: COMPLETE, PARTIAL, or BLOCKED." Add only the decisions made in this session.
   - **Advise:** "You are a read-only advisor from another model family. Change no files, no git state, and nothing in external services." Ask for findings by severity.
3. Run `cd <dir> && freehand -p - < brief.md 2> <scratchpad>/freehand.log` in the background with `timeout: 7200000`, and read its report on stdout. Add `-c` to continue the last session. As FreeHand, run it in the foreground with `timeout_s: 7200`, only for Work.
4. After each Work run, check `git log` and the remote for anything it pushed.
