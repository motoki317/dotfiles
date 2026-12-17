---
name: tech-writing
description: How to decide what a text says and how to structure it within the reader's time, with a fresh-reader test and a Gemini rewrite, for human-facing text in any language. Load before you write or revise a report, a doc or Slite note, a PR or issue body, or a code comment, and before you write or shorten text an agent reads (a prompt, rule, skill, or memory file). Also load it for any request to make text read less machine-written. 日本語の技術文書、報告、記事の執筆と推敲、「AIっぽさを消して」「読みやすくして」という依頼にも使用する。
---

# Technical writing

A reader opens a text with one question and a little time, and should leave with the answer without asking the author anything. Most texts fail before their first sentence: they answer two questions at once, add true facts nobody asked about, run longer than the reader will read, or follow the order in which the writer did the work. Polishing sentences cannot fix that, so decide the answer and the structure beneath it first (Barbara Minto's pyramid), and only then write.

Writers who have just done the work tend to rush and to grade their own text kindly. Each step below therefore ends in something written down that the next step checks, and the last checks come from models outside your context.

For a chat post or a short comment, do steps 1 and 2 in your head and skip step 5. For anything longer, write the reader note and the outline to files.

## 1. Find the reader's question and time

Look at what the reader will have in front of them: the thread they are in, the page they came from, the screen they will act on. Write a reader note: who they are, what they already know and see, and the question they bring, in their words. Mark what you observed and what you assume.

Add the reader's time budget and the length it allows. Estimate the time for this reader in this situation, and estimate low: writers, and language models most of all, overestimate it. A chat post gets about ten seconds, and a PR body about a minute at most. At roughly 500 Japanese characters or 200 English words a minute, write the cap down as a number.

Then establish every fact the answer will rest on by running the procedure or reading the code, above all the consequences the reader will act on, such as what a deletion loses. Run read-only commands as written; try state-changing ones with a dry run or on a local copy, never on the live target. A fact you have not checked stays a hedge.

## 2. Build the pyramid

- **Top: the answer in one sentence.** It is an assertion the reader can act on, not a topic. 「タイムアウトの調査結果」 is a topic; 「タイムアウトは接続プールの枯渇が原因で、上限を20に上げれば止まる」 is an answer.
- **Below: only what answers the questions the answer raises.** Read the top sentence as the reader would and ask what they ask next (Why? How? Is it safe? What do I do?). Each of those questions gets one group. A fact that answers no question raised above it leaves the text, however true it is.
- **Each group holds one kind of item in one order.** Items are all steps, all causes, or all options, in time, structure, or importance order. If you cannot sum up a group in one sentence that says more than its heading, it is two groups.
- **The conclusion comes first.** You worked from facts to conclusion; the reader gets the conclusion first. An opening gives only the situation the reader already accepts and the change that raises their question, and nothing new.
- **Fit the budget by cutting groups.** Keep the top and the groups the reader needs for their next action, cut the deepest and least needed groups first, and link to where the rest lives. Squeezing words to fit loses the detail the reader acts on.

Write the pyramid down as an indented outline, with the facts you dropped and why. `references/examples.md` shows the pyramid under real reports, postmortems, decisions, and concept articles.

| Text | Shape |
|---|---|
| Reply or report in a thread | The answer or the request in the first line, then one level of support. The thread already holds the situation. |
| PR or issue body | What changes for whom in one sentence, then only the groups a reviewer needs to decide (why, what to check). |
| How-to doc | Each heading is a task the reader came to do. Steps go in time order, and a precondition comes before the step that needs it. |
| Design doc | The full pyramid with an opening. Keep the rejected options and open uncertainties as their own group. |
| Reference | Mirror the structure of the product, not an argument. |
| Text an agent reads | The intent and its reasons first, then principles. A list of cases is a group nobody summed up. |

## 3. Show the structure

The layout is the first thing the reader sees, so make it the pyramid: headings name the reader's questions or tasks, and each section answers one. Where the reader must find a place on a screen or grasp a relation (what contains, flows to, or depends on what), make a screenshot or a diagram, render it, and look at it before you keep it. A figure that only restates a list is decoration. When a durable doc needs a figure you could not make, report it as missing rather than filling the gap with prose.

## 4. Write down the pyramid

- Each sentence starts from what the previous one left in the reader's mind. If a sentence needs the reader to switch topic, it belongs in another group.
- Keep one register and one form for one kind of content: all steps imperative, all list items full sentences or all phrases.
- Say each point in full: who or what does what, when, and under what condition. "Restart as needed" becomes "If memory use exceeds 90%, restart the worker."
- Use the reader's words: the names they see in the code, UI, or their vocabulary, one name per concept, and link each PR, issue, or ticket by its URL.
- Keep every cause, number, actor, and guarantee from the source. Hedges stay hedges, and code, identifiers, commands, paths, and quotes stay exact.

Read the reference for the language: `references/japanese.md` or `references/english.md`. For a book chapter or a published article, also read `references/manuscript.md`.

Then count the length. If it is over the cap, cut whole groups from the outline, not words.

## 5. Test with a fresh reader

Give a reader from another model family only the reader note and the text as the reader sees it: the Markdown plus image files for its figures, or a screenshot of the rendered page.

```bash
agy -p "$(cat $HOME/.claude/skills/tech-writing/references/reader-test.md)
Reader note: <file>
Text: <file> [<image>...]" --model gemini-4-neon-high --dangerously-skip-permissions \
  --settings '{"agentMode":"auto"}' --print-timeout 30m > <scratch>/reader.md 2> <scratch>/reader.log
```

If `agy usage` shows no Gemini quota, run the same prompt with FreeHand (`freehand -p`) and say so. Compare its one-sentence answer and its unanswered questions with your outline; where they differ, the text failed, not the reader. Fix the structure, and test again after a substantive change.

## 6. Rewrite with Gemini

Gemini writes more natural sentences than you do, and reading the sources, it also catches facts you got wrong. Run the rewrite on every human-facing text except a short acknowledgement such as 「わかった」.

1. Pass the reader note with the raw sources the text relies on, not a session summary: local files (such as a diff) by path and public pages by URL. For threads, tickets, notes, and PRs, pass their links in a session that noctiluca started so the rewriter can read them itself; otherwise export each one to a file.
2. Run the script in the background and wait for the completion notice. Never poll by process name (`pgrep -f`, `ps | grep`): the polling command matches itself and loops forever.

   ```bash
   python3 -I $HOME/.claude/skills/tech-writing/scripts/gemini-rewrite [--kind slack|pr|doc|comment] [--voice "<persona and tone>"] <draft>... [--context <file|folder|url>...]
   ```

   - Pass one draft on stdin as `-` (`--kind slack - --context src.md <<'EOF'`), or each draft as a file.
   - `--voice` takes free text, such as the first person or sentence endings. With `--kind slack`, it defaults to `$GEMINI_REWRITE_SLACK_VOICE`.
   - For code comments, pass the source files with `--edit`. The script rewrites the comments added or changed in `git diff HEAD` (all comments if clean; `--base <rev>` for committed changes), writes the results back, and prints the diff. It exits with status 3 if a target file changed during the run.
3. The output holds each rewrite (also saved to a printed path), 変えた点 (facts corrected from the sources, and content added or cut), and 確認したいこと (open questions). Check each listed change and each claim in the final text against the sources. Revert a change that invents a fact or turns a hedge into an assertion. Answer open questions from the sources, ask the author, or keep the draft's wording.
4. Keep the rewrite's wording. If it went over the cap, cut whole points again. A code comment keeps its one or two lines and takes only the rewrite's accuracy fixes.

If the script reports that no model ran, say in your reply that the rewrite did not run.

## Other modes

- **Revising someone else's text:** run the rewrite, and report only the revised text, the verified changes, and the open questions. Keep each sentence's emphasis and its distinction between done, current, and planned. If the source omits the event behind a vague label, ask the author.
- **Code comments:** the pyramid is one or two lines of WHY or WHY-NOT.
- **Shortening text an agent reads:** a model from another family finds cuts and folds that the writer misses. Ask Gemini (`/gemini`) which points to cut or fold and why, then run the rewrite with `--kind doc`.
