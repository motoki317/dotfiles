---
name: tech-writing
description: Decide what a text says and how it is structured for the reader's question and time, then test it on a fresh reader and rewrite it with Gemini. Load before you write or revise a report, a doc or Slite note, a PR or issue body, or a code comment, before you write or shorten text an agent reads (a prompt, rule, skill, or memory file), and on any request to make text read less machine-written. 日本語の技術文書、報告、記事の執筆と推敲、「AIっぽさを消して」「読みやすくして」という依頼にも使用する。
---

# Technical writing

Decide what the text says before you write a sentence. Find the reader's question and reading time, and put the answer first. Keep only the points that answer the questions the answer raises (Barbara Minto's pyramid). Write the reader note and the outline down, because you judge your own text too kindly. Let models outside your context test and rewrite the text.

## Which steps a text needs

| Text | Steps |
|---|---|
| Chat post or other short comment | Steps 1 to 5, then step 7. Do steps 1 and 3 in your head. |
| Code comment | Steps 1 to 5, then step 7 with `--edit`. Do steps 1 and 3 in your head. The whole pyramid is one or two lines of WHY or WHY-NOT. |
| Someone else's text you revise, unless an agent reads it | Step 7, then "Revising someone else's text" below. |
| Text an agent reads | Steps 1 to 6, then "Text an agent reads" below. |
| Any other text a person reads | All seven steps. Write the reader note and the outline to files in your scratch directory. |

## 1. Find the reader's question and time

Look at what the reader sees: the thread they are in, the page they came from, or the screen they will act on. Write a reader note: who they are, what they already know and see, and the question they bring, in their words. Mark which parts you observed and which you assume.

Estimate the reader's time budget low: about ten seconds for a chat post, and at most one minute for a PR body. Convert the time to a length cap at about 500 Japanese characters or 200 English words a minute. Write the cap down as a number.

## 2. Check the facts

Establish every fact the answer rests on by running the procedure or reading the code. Check the consequences the reader will act on first, such as what a deletion loses. Try a command that changes state with a dry run or on a local copy, never on the live target. If you cannot check a fact, write it as a hedge.

## 3. Build the pyramid

- **Top: the answer in one sentence.** Write an assertion the reader can act on, not a topic. 「タイムアウトの調査結果」 is a topic. 「タイムアウトは接続プールの枯渇が原因で、上限を20に上げれば止まる」 is an answer.
- **Below: one group for each question the answer raises.** Read the answer as the reader, and list what they ask next: why, how, whether it is safe, or what they must do. Remove any fact that answers none of those questions, however true it is.
- **One kind of item in one order per group.** Put only steps, only causes, or only options in a group, ordered by time, by structure, or by importance. Split any group that you cannot sum up in one sentence beyond its heading.
- **Fit the cap by cutting groups, not words.** Keep the answer and the groups the reader needs for their next action. Cut the least needed groups first, from the bottom up, and link to where the cut material lives.

Write the pyramid down as an indented outline, and list the facts you dropped with the reason for each. A thread report on a bug fix looks like this:

```text
Top: The update check at startup works again. Please review PR #123.
  Did it really get fixed?
    - Cause: requests to the GitHub API had no User-Agent, so GitHub returned 403.
    - Proof: a new test fails before the fix and passes after it. A real startup finds the latest version.
  A decision for the owner (its own block):
    - I also cut the timeout from 30 to 10 seconds. I can revert it.
Dropped:
  - The order of the investigation: the reader does not act on it.
  - "No retry yet": it raises a question the text does not answer.
```

`$HOME/.claude/skills/tech-writing/references/examples.md` shows this report before and after, and the pyramid under published postmortems, decisions, and concept articles. Read it when you write one of those.

Each kind of text takes this shape:

| Text | Shape |
|---|---|
| Reply or report in a thread | Put the answer or the request in the first line, then only the groups directly under it. Leave out the situation, because the thread already shows it. |
| PR or issue body | Say in one sentence what changes for whom. Then give only the groups a reviewer needs to approve or reject it, such as why and what to check. |
| How-to doc | Make each heading a task the reader came to do. Put the steps in time order, and put a precondition before the step that needs it. |
| Design doc | Before the answer, state only the situation the reader already accepts and the change that raises their question. Then give the answer and its groups. Give the rejected options and the open uncertainties their own groups. |
| Reference | Follow the structure of the product, not an argument. Each entry answers its own question. |
| Text an agent reads | Start from the one core idea, and keep the intent apart from the implementation details. Give each group a one-line parent statement. Check that each line explains its parent. If it does not, move it to the parent it explains, or make it its own group. Apply the same pyramid to the set of files: which file exists, what it holds, and how the files link. |

## 4. Show the structure

Make the layout show the pyramid. Each heading names a question or task of the reader, and each section answers one.

Make a screenshot or a diagram where the reader must find a place on a screen, or must understand a relation such as containment, flow, or dependency. Render it and look at it before you keep it. Drop a figure that only repeats a list. If a doc that will stay in use needs a figure you could not make, say in your reply that the figure is missing.

## 5. Write the sentences

Before you draft, read the reference for the language: `$HOME/.claude/skills/tech-writing/references/japanese.md` or `$HOME/.claude/skills/tech-writing/references/english.md`. For a book chapter or a published article, also read `$HOME/.claude/skills/tech-writing/references/manuscript.md`.

- Connect each sentence to the sentence before it. If the reader must change topic, the sentence belongs in another group.
- Write one kind of content in one register and one form. For example, write all steps as imperatives, and write the items of one list either all as full sentences or all as phrases.
- Say each point in full: who or what does what, when, and under what condition. "Restart as needed" becomes "If memory use exceeds 90%, restart the worker."
- Use the reader's words: the names they see in the code or the UI, or the terms they already use. Give each concept one name.
- Link each PR, issue, or ticket by its URL.
- In the points you keep, keep every cause, number, actor, and guarantee from the source. Keep hedges as hedges, and keep code, identifiers, commands, paths, and quotes exact.

Then count the length. If the text is over the cap, cut groups as in step 3.

## 6. Test with a fresh reader

Give a reader from another model family only the reader note and the text as the reader sees it: the Markdown with figure images, or a screenshot of the rendered page. Use Gemini through agy:

```bash
agy -p "$(cat $HOME/.claude/skills/tech-writing/references/reader-test.md)
Reader note: <file>
Text: <file> [<image>...]" --model gemini-4-neon-high --dangerously-skip-permissions \
  --settings '{"agentMode":"auto"}' --print-timeout 30m > <scratch>/reader.md 2> <scratch>/reader.log
```

If you are Gemini, or `agy usage` shows no Gemini quota, send the same prompt to FreeHand (`freehand -p`) and say so in your reply. If you are FreeHand, skip this step and say so in your report.

Each item the reader reports is a fault in the text, not in the reader. Compare the reader's one-sentence answer with your answer, and its unanswered questions with your groups. Answer each unanswered question, or remove the line that raises it. Fix each place where the reader had to guess, each jump, and each unneeded sentence it quotes. After a change to the structure, test again.

## 7. Rewrite with Gemini

Run the rewrite on every text a person reads, except a short acknowledgement such as 「わかった」. Run it even when your draft reads well to you.

1. Pass the reader note, if you wrote one, and the raw sources the text relies on, not a session summary. Pass local files such as a diff by path and public pages by URL. When noctiluca started your session (`NOCTILUCA_HUB_URL` is set), pass threads, tickets, notes, and PRs by link, so that the rewriter reads them itself. Otherwise export each one to a file and pass the file.
2. Run the script as a background task and wait for its completion notice. Never poll for it by process name (`pgrep -f`, `ps | grep`), because the polling command matches itself and loops forever.

   ```bash
   python3 -I $HOME/.claude/skills/tech-writing/scripts/gemini-rewrite [--kind slack|pr|doc|comment] [--voice "<persona and tone>"] <draft>... [--context <file|folder|url>...]
   ```

   For code comments, pass the source files with `--edit`. `--help` gives the other options.
3. Check each change that the output lists under 変えた点, and each claim in the final text, against the sources. Revert a change that invents a fact or turns a hedge into an assertion. Answer each question under 確認したいこと from the sources or by asking the user. If neither settles it, keep the draft's wording there.
4. Keep the rewrite's wording everywhere else, except in a code comment. For a code comment, use the rewrite only to check facts: in the printed diff, keep the accuracy fixes and revert every other change.
5. If the final text is over the cap, cut groups as in step 3.

If the script reports that no model produced a rewrite, say in your reply that the rewrite did not run.

## Revising someone else's text

Report only the revised text, the changes you verified, and the open questions. Keep each sentence's emphasis and its distinction between what is done, what is current, and what is planned. If the source names an event only by a vague label, ask the author what happened.

## Text an agent reads

The model reads every line, so keep only the lines it needs, in words it cannot misread.
- Delete each line that the model can infer, and trust its reasoning to choose the means. Keep a fact about the environment, an arbitrary choice, and a guard for a trust boundary or a destructive operation.
- Give a reason only where it decides when or how a rule applies. Fold a list of cases into the principle they share.
- Put a fact that depends on one instance's config or on one tool in the description of that tool, not in shared text.
- Write plain English close to ASD-STE100: one instruction per sentence, about 20 words or fewer, in the imperative and the active voice. Use common words with one meaning each, use the same word for the same concept, and use no idioms or figures of speech. Say who does what, and when.

When you shorten such a text, ask Gemini (`/gemini`) which points to cut and which to fold into the principle they share, and why. Apply the ones you accept. Then run step 7 with `--kind doc`, and check that the rewrite still follows the rules above.
