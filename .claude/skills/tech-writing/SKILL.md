---
name: tech-writing
description: Writing principles and a Gemini rewrite pass for human-facing text in any language. Load before you write or revise a report, a doc or Slite note, a PR or issue body, or a code comment. Also load it for any request to make text read less machine-written. 日本語の技術文書、報告、記事の執筆と推敲、「AIっぽさを消して」「読みやすくして」という依頼にも使用する。
---

# Technical writing

Follow the three principles below when drafting. Then run the rewrite script so a model without your session context polishes the draft, and check its output against the sources.

Read the reference matching the language and format:

- Japanese: `$HOME/.claude/skills/tech-writing/references/japanese.md`
- English: `$HOME/.claude/skills/tech-writing/references/english.md`
- Japanese book chapters and published articles (blogs, Zenn): also `$HOME/.claude/skills/tech-writing/references/manuscript.md`
- Human-executed procedures (runbooks, release/migration steps, deploy steps in a PR): also `$HOME/.claude/skills/tech-writing/references/runbook.md`

## 1. Choose what to say, then say it in full

Identify the reader, their reading time budget (set by the task or medium), and what they need to understand or do afterward. Cut everything else — including how you arrived at the result. Do not compress the remaining points into vague labels: explain each one as if speaking aloud to a colleague (who or what does what, when, and under what condition).

| Shortened to a label | Written in full |
|---|---|
| Cache invalidation is eventual. | After an update, other servers can return the old value for up to 60 seconds. |
| Restart as needed. | If memory use exceeds 90%, restart the worker. |
| 権限を一元管理する | 権限はIAMグループにだけ付与し、個人には付与しない |

## 2. Use the reader's words

Use the names already in the code, UI, or the reader's vocabulary, and stick to one name per concept. Link each PR, issue, or ticket by its URL, never by a bare number.

## 3. Preserve source meaning

The source is the notes, data, code, or text you are working from. Do not invent causes, numbers, actors, or guarantees absent from the source. Keep hedges as hedges and assertions as assertions. Keep code, identifiers, commands, paths, quoted errors, and names exact.

- Source: 「原因はキャッシュの期限切れだと思われます」 → 「原因はキャッシュの期限切れと考えられます」, not 「原因はキャッシュの期限切れです」.
- Source: "no timeouts in a one-hour load test on staging" → "A one-hour load test on staging had no timeouts", not "This fixes the timeouts."

When revising someone else's text, also preserve each sentence's emphasis and its distinction between completed changes, current behavior, and future plans. If the source omits the event behind a vague label, keep the label and ask the author. (These extra revision constraints do not apply to your own earlier draft.)

## Rewrite

Run the rewrite on every human-facing text (Slack posts, reports, docs, Slite notes, PR/issue bodies, code comments). Skip it only for a short acknowledgement such as 「わかった」.

1. Save sources to files. Because the rewriter cannot access Slack or Slite, export any thread, note, ticket, or diff the text relies on. Pass local files by path and public pages by URL. Always pass raw sources rather than a session summary so the rewriter reads with fresh eyes.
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

The script runs Gemini via `agy` first and falls back to FreeHand (gpt-6.3-astra) via `freehand -p`, reporting which model ran and why any fallback happened. If both fail, apply the three principles yourself and note in your reply that the rewrite did not run.

When reviewing or revising another writer's text, run the rewrite and report the revised text, the verified changes, and the open questions — no praise and no summary.
