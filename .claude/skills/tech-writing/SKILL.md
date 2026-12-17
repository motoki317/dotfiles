---
name: tech-writing
description: Writing principles and a Gemini rewrite pass for human-facing text in any language. Load before you write or revise a report, a doc or Slite note, a PR or issue body, or a code comment, and before you write or shorten text an agent reads (a prompt, rule, skill, or memory file). Also load it for any request to make text read less machine-written. 日本語の技術文書、報告、記事の執筆と推敲、「AIっぽさを消して」「読みやすくして」という依頼にも使用する。
---

# Technical writing

Draft by the three principles below, then run the Rewrite.

Read the reference matching the language and format:

- Japanese: `$HOME/.claude/skills/tech-writing/references/japanese.md`
- English: `$HOME/.claude/skills/tech-writing/references/english.md`
- Japanese book chapters and published articles (blogs, Zenn): also `$HOME/.claude/skills/tech-writing/references/manuscript.md`
- Human-executed procedures (runbooks, release/migration steps, deploy steps in a PR): also `$HOME/.claude/skills/tech-writing/references/runbook.md`

## 1. Choose what to say, then say it in full

Identify the reader, their reading time budget (set by the task or medium), and what they need to understand or do afterward. Keep a point only if the reader would understand or act differently without it. Agent-written prose can often say the same in about a third of its length. Cut mostly how the writer got the result, reasons that change nothing the reader does, steps the reader takes anyway, and restatements. Fold points that share one principle into that principle, worded so that the reader still acts about the same. Explain each remaining point in full, as if speaking aloud to a colleague (who or what does what, when, and under what condition). Rewording and dropping words save length by losing the detail the reader acts on.

State what is true and what to do. Keep a contrast ("not X") only where the reader is likely to assume X: "This is not a breaking change. Existing configs keep working." → "Existing configs keep working."

| Shortened to a label | Written in full |
|---|---|
| Cache invalidation is eventual. | After an update, other servers can return the old value for up to 60 seconds. |
| Restart as needed. | If memory use exceeds 90%, restart the worker. |
| 権限を一元管理する | 権限はIAMグループにだけ付与し、個人には付与しない |

## 2. Use the reader's words

Use the names already in the code, UI, or the reader's vocabulary, and stick to one name per concept. Name each thing by what the reader sees, such as a screen or dashboard with its environment, not by an internal ID. Link each PR, issue, or ticket by its URL.

## 3. Preserve source meaning

The source is the notes, data, code, or text you are working from. Take every cause, number, actor, and guarantee from the source. Keep hedges as hedges and assertions as assertions. Keep code, identifiers, commands, paths, quotes, and names exact.

- Source: 「原因はキャッシュの期限切れだと思われます」 → 「原因はキャッシュの期限切れと考えられます」, not 「原因はキャッシュの期限切れです」.
- Source: "no timeouts in a one-hour load test on staging" → "A one-hour load test on staging had no timeouts", not "This fixes the timeouts."

When revising someone else's text, also preserve each sentence's emphasis and its distinction between completed changes, current behavior, and future plans. If the source omits the event behind a vague label, keep the label and ask the author.

## Rewrite

Run the rewrite on every human-facing text (Slack posts, reports, docs, Slite notes, PR/issue bodies, code comments). Skip it only for a short acknowledgement such as 「わかった」.

1. Write what you know about the reader (who they are and what they have seen) to a file. Pass that file with the raw sources that the text relies on, not a session summary. Pass local files (such as a diff) by path and public pages by URL. For threads, tickets, notes, and PRs, pass their links in a session that noctiluca started so the rewriter can read them itself. Otherwise, export each one to a file and pass it.
2. Run the script in the background and wait for the completion notice (usually under a minute). Never poll by process name (`pgrep -f`, `ps | grep`) — the polling command matches itself and loops forever.

   ```bash
   python3 -I $HOME/.claude/skills/tech-writing/scripts/gemini-rewrite [--kind slack|pr|doc|comment] [--voice "<persona and tone>"] <draft>... [--context <file|folder|url>...]
   ```

   - Pass one draft on stdin as `-` (`--kind slack - --context src.md <<'EOF'`), or each draft as a file. Batch several short texts into one run.
   - `--voice` accepts free text (for example, first person or sentence endings). With `--kind slack`, it defaults to `$GEMINI_REWRITE_SLACK_VOICE`.
   - For code comments, pass source files with `--edit`. The script rewrites comments added or changed in `git diff HEAD` (or all comments if clean, and use `--base <rev>` for committed changes), writes results back, and prints the diff. It aborts with exit status 3 if a target file changed during the run.
   - `--print-prompt` prints the assembled prompt without running a model.
3. Read the output: each text returns a rewrite (also saved to a printed path), the changes to its content (変えた点: facts corrected from the sources, and content added or cut), and open questions (確認したいこと).
4. Verify each listed change against the sources and revert any that violate principle 3 (invented facts or hedges turned into assertions).
5. Resolve open questions from the sources. If the sources do not answer a question, ask the author or keep the draft's wording.
6. Keep the rewrite's length — clear prose is usually longer than a compressed draft. Exception: a format with a length cap keeps its cap, such as code comments (`CLAUDE.md`: WHY/WHY-NOT in 1–2 lines) or one-line list items; take only the rewrite's accuracy fixes there.

If the script reports that no model ran, apply the three principles yourself and note in your reply that the rewrite did not run.

When reviewing or revising another writer's text, run the rewrite and report only the revised text, the verified changes, and the open questions.

When you shorten or restructure text an agent reads, a model from another family finds cuts and folds that its writer misses. Ask Gemini (`/gemini`) which points to cut or fold and why, then run the rewrite with `--kind doc` on the result.
