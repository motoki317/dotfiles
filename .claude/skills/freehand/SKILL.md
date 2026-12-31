---
name: freehand
description: Run Microsoft FreeHand, an OpenAI model, headless as the Implementer of one plan task or as a cross-model reviewer or advisor. Use at the Implement step, for a review, or when asked for FreeHand, GPT, or a second opinion.
---

Each FreeHand run does one job: Work, as the Implementer of one plan task, or Advise. Nothing technical stops it from pushing or changing state, so the brief and your check must.

1. FreeHand has no sandbox: run it in a repo or worktree, never in `~`. Trust the directory first, or it skips `AGENTS.md` and project skills:
   ```bash
   "$(dirname "$(readlink -f "$(command -v freehand)")")/python" -I -c 'import sys, pathlib; from freehand import session; session.set_trust(pathlib.Path(sys.argv[1]), True)' <dir>
   ```
2. Start the brief with the opening for its job:
   - **Work:** "You are the Implementer. Do the Implementer's job from the Process section of ~/.freehand/AGENTS.md on task <ID> of <plan file>. Begin your report with STATUS: COMPLETE, PARTIAL, or BLOCKED." Add only the decisions made in this session. Before a task's first run, write the HEAD SHA of its worktree in its plan entry as its **Tidy base**, and keep it for reruns and fixes.
   - **Advise:** "You are a read-only advisor from another model family. Change no files, no git state, and nothing in external services." Ask for findings by severity.
3. Run `cd <dir> && freehand -p - < brief.md 2> <scratchpad>/freehand.log` in the background with `timeout: 7200000`, and read its report on stdout. Add `--effort max` for a difficult question. FreeHand refuses effort `persistent` with a ChatGPT sign-in, so run that with `codex exec -m gpt-6.3-astra --effort persistent`, and state a time budget in the brief, because it otherwise plans for 24 hours. Add `-c` to continue the last session. As FreeHand, run it in the foreground with `timeout_s: 7200`, only for Work.
4. If a run takes far longer than its task needs, read the end of its log and find what it waits for. Restart a hung run without being asked.
5. After each Work run, accept or return the result:
   - Check the report and the commits since the Tidy base against the plan and the repo's rules. Check the remote for anything it pushed.
   - Before you drop a commit as out of scope, check that no repo rule requires it.
   - Take a finding that the design does not answer back to the Design step. Send each other finding back to the Implementer until it is fixed, or skipped with measured evidence that you report to the user and in the PR body.
   - After the last task, let a reviewer who did not write the change run `/quality-review`, unless the loop in `~/.claude/CLAUDE.md` lets you skip it.
