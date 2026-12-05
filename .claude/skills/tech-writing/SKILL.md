---
name: tech-writing
description: Writing principles and a Gemini rewrite pass for human-facing text in any language. Load before you write or revise a report, a doc or Slite note, a PR or issue body, or a code comment. Also load it for any request to make text read less machine-written. 日本語の技術文書、報告、記事の執筆と推敲、「AIっぽさを消して」「読みやすくして」という依頼にも使用する。
---

# Technical writing

Hold the three principles below while you write a draft. Then a model without your context rewrites the draft, and you check its rewrite against the sources.

Read the reference for the text's language and form:

- Japanese: `$HOME/.claude/skills/tech-writing/references/japanese.md`
- English: `$HOME/.claude/skills/tech-writing/references/english.md`
- Japanese book chapters and published articles (a blog, Zenn): also `$HOME/.claude/skills/tech-writing/references/manuscript.md`
- Steps that a person follows (a runbook, a release or migration procedure, deploy steps in a PR body): also `$HOME/.claude/skills/tech-writing/references/runbook.md`

## 1. Choose what to say, then say it in full

Name the reader and the time that this reader gives the text; the task or tool that asks for the text sets that time. List what the reader must do or believe after that time. Cut every other point whole, such as the story of how you found the result. Do not force the kept points short. Write each one as you explain it aloud to a colleague: who or what does what, when, and under which condition.

| Shortened to a label | Written in full |
|---|---|
| Cache invalidation is eventual. | After an update, other servers can return the old value for up to 60 seconds. |
| Restart as needed. | If memory use exceeds 90%, restart the worker. |
| 権限を一元管理する | 権限はIAMグループにだけ付与し、個人には付与しない |

## 2. Use the words that the reader uses

Use the name that the code, the UI, or the reader already uses, and one name for each concept.

## 3. Keep the meaning of the source

The source is the notes, the data, the code, or the text that you revise. Add no cause, number, actor, or guarantee that the source does not state. Keep a hedge as a hedge and an assertion as an assertion. Keep code, identifiers, commands, paths, quoted errors, and names exact.

- Source: 「原因はキャッシュの期限切れだと思われます」 → 「原因はキャッシュの期限切れと考えられます」, not 「原因はキャッシュの期限切れです」.
- Source: "no timeouts in a one-hour load test on staging" → "A one-hour load test on staging had no timeouts", not "This fixes the timeouts."

When you revise another writer's text, also keep what each sentence stresses or plays down, and whether it states a finished change, current behavior, or a plan. If the source does not state the event behind a label, keep the label and ask the writer. These revision rules do not bind your own earlier draft.

## Rewrite

Run the rewrite on every human-facing text: a report, a doc, a Slite note, a PR or issue body, and a code comment. Skip it only for a quick reply that a person reads in about 10 seconds.

1. Write each draft to its own file. If you have several short texts, pass them all in one run.
2. Save the sources to files. The rewriter cannot reach Slack, Slite, or private GitHub, so export each thread, note, ticket, or diff that the text relies on. Pass a file in a local repository by its path, and a public page by its URL. Pass sources, not a summary of your session: the rewriter must read the text as a reader without your context.
3. Run the script in the background, and wait for it to finish. A run takes 2 to 5 minutes. Wait for your tool's completion notice. Do not poll for the process by name (`pgrep -f`, `ps | grep`): the polling command's own line holds the name, so the loop never ends.

   ```bash
   python3 -I $HOME/.claude/skills/tech-writing/scripts/gemini-rewrite [--kind slack|pr|doc|comment] [--voice "<persona and tone>"] [--context <file|folder|url>]... <draft>...
   ```

   - Repeat `--context` for each source (`--context a.md --context b.md`). A second file after one `--context` becomes a text to rewrite.
   - `--voice` takes free text, such as the first person and the sentence endings.
   - For code comments, pass the source files with `--edit`. The rewriter changes the comments that `git diff HEAD` adds or changes, or every comment of a file without a diff. Use `--base <rev>` for a committed change. The script writes the result back and prints the diff. If any other file changed during the run, it writes nothing back and exits with status 3.
   - `--print-prompt` prints the prompt and runs nothing.
4. Read the output. For each text, it holds the rewrite, the changes (変えた点), and the questions (確認したいこと). The script saves each rewrite alone to a file and prints the path.
5. Check each change against the sources. Revert a change that adds a cause, a number, an actor, or a guarantee that the sources do not state. Also revert a change that turns a hedge into an assertion.
6. Settle each question from the sources. If the sources do not settle it, ask the writer, or keep the wording of the draft.
7. Keep the length of the rewrite. A rewrite that reads well is usually longer than the draft. A code comment is the exception: keep the comment rules of CLAUDE.md (only WHY and WHY-NOT, in one or two lines).

The script uses Gemini through `agy` first. If Gemini has no quota left or `agy` fails, the script runs the same prompt with Claude Opus through `claude -p`. It prints which model wrote the result, and why it fell back. If both fail, apply the three principles yourself and continue. Say in your report that the rewrite did not run.

To check or revise another writer's text, run the rewrite on it. Report the rewrite, the changes that pass step 5, and the questions. Write no praise and no summary.
