---
name: tech-writing
description: Decide what a text says and how it is structured for the reader's question and time, then test it on a fresh reader and rewrite it with Gemini. Load before you write or revise a report, a doc or Slite note, a PR or issue body, or a code comment, before you write or shorten text an agent reads (a prompt, rule, skill, or memory file), and on any request to make text read less machine-written. 日本語の技術文書、報告、記事の執筆と推敲、「AIっぽさを消して」「読みやすくして」という依頼にも使用する。
---

# Technical writing

Decide what the text says before you write a sentence: put the answer to the reader's question first, and keep only the points that answer the questions it raises (Barbara Minto's pyramid). You judge your own text too kindly, so let models outside your context test and rewrite it.

| Text | Steps |
|---|---|
| Chat post or short comment | 1 to 5 in your head, then 7 |
| Code comment | 1 to 5 in your head, then 7 with `--edit`. The pyramid is one or two lines of WHY or WHY-NOT. |
| Someone else's text, unless an agent reads it | 7, then "Revising someone else's text" |
| Text an agent reads | 1 to 6, then "Text an agent reads" |
| Any other text a person reads | All seven. Write the reader note and the outline to files in your scratch directory. |

## 1. Find the reader's question and time

Write a reader note: who the reader is, what they already know and see, and the question they bring, in their words. Mark what you observed and what you assume.

Estimate their time low: about ten seconds for a chat post, and one minute at most for a PR body. Convert it to a length cap at about 500 Japanese characters or 200 English words a minute.

## 2. Check the facts

Run the procedure or read the code for every fact the answer rests on, first the consequences the reader will act on. Try a command that changes state with a dry run or on a local copy, never on the live target. Write a fact you cannot check as a hedge.

## 3. Build the pyramid

- **Top: the answer in one sentence**, an assertion the reader can act on, not a topic. 「タイムアウトの調査結果」 is a topic. 「タイムアウトは接続プールの枯渇が原因で、上限を20に上げれば止まる」 is an answer.
- **Below: one group for each question the answer raises**, such as why, whether it is safe, or what the reader must do. Remove a fact that answers none of them.
- **One kind of item in one order per group.** If one sentence cannot sum up a group, split it.
- **Fit the cap by cutting whole groups**, the least needed first, and link to where the cut material lives.

Write the outline down with the facts you dropped and why. For a thread report on a bug fix:

```text
Top: The update check at startup works again. Please review PR #123.
  Did it really get fixed?
    - Cause: requests to the GitHub API had no User-Agent, so GitHub returned 403.
    - Proof: a new test fails before the fix and passes after it.
  A decision for the owner (its own block):
    - I also cut the timeout from 30 to 10 seconds. I can revert it.
Dropped:
  - The order of the investigation: the reader does not act on it.
```

For a postmortem, a decision, or a concept article, read `$HOME/.claude/skills/tech-writing/references/examples.md`.

| Text | Shape |
|---|---|
| Reply in a thread | The answer or the request in the first line, then only the groups under it. A question can be answered from itself alone: what it is about, what each choice changes, by when, and your recommendation. |
| PR or issue body | One sentence on what changes for whom, then only what a reviewer needs to approve or reject it. |
| How-to doc | One heading per task the reader came to do, with steps in time order. |
| Design doc | The situation and the change that raise the question, then the answer. The reader must grasp the whole in one reading: show the flow in figures, each with one line on what it shows, and leave out what the figure, the screens, or the code already show. The rejected options and open uncertainties get their own groups. |
| Decision record | The problem, the options, and why this one. No progress, and no detail that the code shows. |
| Text an agent reads | The one core idea first, with intent apart from implementation detail. Give each group a one-line parent statement, and move each line that does not explain its parent. Apply the same pyramid to the set of files. |

## 4. Show the structure

Make each heading a question or task of the reader. Add a screenshot or diagram where the reader must find a place on a screen or understand what contains, flows to, or depends on what. Draw a diagram in the existing notation for its question, and name it: an ER diagram for a data model, a sequence diagram for calls and data flow over time, a state diagram for states. Never invent shapes, arrows, or colors that need a legend. Label each arrow with what happens or what is sent. Render it and look at it before you keep it. If a doc needs a figure you could not make, say so in your reply.

## 5. Write the sentences

Read `$HOME/.claude/skills/tech-writing/references/japanese.md` or `$HOME/.claude/skills/tech-writing/references/english.md` first. For a book chapter or a published article, also read `$HOME/.claude/skills/tech-writing/references/manuscript.md`.

- Say who or what does what, when, and under what condition: "If memory use exceeds 90%, restart the worker", not "Restart as needed."
- Use the names the reader sees in the code or the UI, one name per concept. Define each other term where it first appears, and never coin one. Link each PR, issue, or ticket by URL.
- State only what holds now. Rejected ideas and the way to the result go to the commit or the PR, except the options of a design doc or a decision record.
- Keep every cause, number, actor, and guarantee from the source, hedges as hedges, and code, commands, paths, and quotes exact.

## 6. Test with a fresh reader

Give a reader from another model family only the reader note and the text as the reader sees it, with its figures:

```bash
agy -p "$(cat $HOME/.claude/skills/tech-writing/references/reader-test.md)
Reader note: <file>
Text: <file> [<image>...]" --model gemini-4-neon-high --dangerously-skip-permissions \
  --settings '{"agentMode":"auto"}' --print-timeout 30m > <scratch>/reader.md 2> <scratch>/reader.log
```

If you are Gemini, or `agy usage` shows no Gemini quota, use `freehand -p` and say so. If you are FreeHand, skip this step and say so.

Treat each item the reader reports as a fault in the text. Answer each unanswered question or remove the line that raises it, and test again after a change to the structure.

## 7. Rewrite with Gemini

Rewrite every text a person reads, except a short acknowledgement such as 「わかった」, even when your draft reads well to you.

```bash
python3 -I $HOME/.claude/skills/tech-writing/scripts/gemini-rewrite [--kind slack|pr|doc|comment] [--voice "<persona and tone>"] <draft>... [--context <file|folder|url>...]
```

1. Pass the reader note and the raw sources as `--context`, not a summary of your session. When `NOCTILUCA_HUB_URL` is set, pass threads, tickets, notes, and PRs by link. Otherwise export them to files. For code comments, pass the source files with `--edit`.
2. Run it in the background and wait for its completion notice. Never poll by process name (`pgrep -f`, `ps | grep`), because the command matches itself and loops forever.
3. Check each change under 変えた点 and each claim against the sources. Revert a change that invents a fact or turns a hedge into an assertion. Answer each question under 確認したいこと from the sources or the user, or keep the draft's wording.
4. Keep the rewrite's wording, except in a code comment: there, keep only its accuracy fixes.

If no model produced a rewrite, say so in your reply.

## Revising someone else's text

Report the revised text, the changes you verified, and the open questions. Keep each sentence's emphasis and its distinction between done, current, and planned. If the source names an event only by a vague label, ask the author what happened.

## Text an agent reads

Keep only the lines the model needs, in words it cannot misread.
- Delete each line that a strong model would follow anyway, and let it choose the means. Keep environment facts, arbitrary choices, guards for trust boundaries and destructive operations, and rules that fix a mistake the model still makes.
- Give a reason only where it decides when or how a rule applies.
- Put a fact that depends on one instance's config or one tool in that tool's description.
- Write plain English close to ASD-STE100: one instruction per sentence of about 20 words or fewer, imperative and active, common words with one meaning, the same word for the same concept, and no idioms or figures of speech.

To shorten such a text, ask Gemini (`/gemini`) which points to cut or fold, and why. Then run step 7 with `--kind doc`, and check that the rewrite still follows the rules above.
