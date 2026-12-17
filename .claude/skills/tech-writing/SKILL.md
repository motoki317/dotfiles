---
name: tech-writing
description: Decide what a text says and how it is structured for the reader's question and time, then test it on a fresh reader and rewrite it with Gemini. Load before you write or revise a report, a doc or Slite note, a PR or issue body, or a code comment, before you write or shorten text an agent reads (a prompt, rule, skill, or memory file), and on any request to make text read less machine-written. 日本語の技術文書、報告、記事の執筆と推敲、「AIっぽさを消して」「読みやすくして」という依頼にも使用する。
---

# Technical writing

Decide what the text says before you write any sentence. Find the reader's question and how long they will read, put the answer first, and under it keep only the groups of points that answer the questions the answer raises (Barbara Minto's pyramid). Then write it in full sentences, test it on a reader from another model family, and rewrite it with Gemini.

You grade your own text too kindly, so you write the reader note and the outline down where a later step can check them, and the last two checks come from models outside your context.

## Which steps a text needs

| Text | Steps |
|---|---|
| Chat post or other short comment, read in about ten seconds | Steps 1 to 5, then step 7. Do steps 1 and 3 in your head instead of writing them down. |
| Code comment | Steps 1 to 5, then step 7 with `--edit`. Do steps 1 and 3 in your head. The whole pyramid is one or two lines of WHY or WHY-NOT. |
| Someone else's text you revise, unless an agent reads it | Step 7, then "Revising someone else's text" below. |
| Text an agent reads | Steps 1 to 6. When you shorten it, also follow "Shortening text an agent reads" below, which ends with step 7. |
| Any other text a person reads | All seven steps. Write the reader note and the outline to files in your scratch directory. They are working notes, not part of the result. |

## 1. Find the reader's question and time

Look at what the reader will have in front of them: the thread they are in, the page they came from, or the screen they will act on. Write a reader note that says who they are, what they already know and see, and the question they bring, in their words. Mark which parts you observed and which you assume.

Add the reader's time budget. Estimate it low, because writers overestimate it, and models most of all: a chat post gets about ten seconds, and a PR body gets a minute at most. Convert the time to a length cap at about 500 Japanese characters or 200 English words a minute, and write the cap down as a number.

## 2. Check the facts

Establish every fact the answer rests on by running the procedure or reading the code. Check first the consequences the reader will act on, such as what a deletion loses. Run read-only commands as written. Try a command that changes state with a dry run or on a local copy, never on the live target. If you cannot check a fact, write it as a hedge.

## 3. Build the pyramid

- **Top: the answer in one sentence.** Write an assertion the reader can act on, not a topic. 「タイムアウトの調査結果」 is a topic. 「タイムアウトは接続プールの枯渇が原因で、上限を20に上げれば止まる」 is an answer.
- **Below: one group for each question the answer raises.** Read the top sentence as the reader and write down what they ask next, such as why, how, whether it is safe, or what they must do. A fact that answers none of these questions leaves the text, however true it is.
- **One kind of item in one order per group.** A group holds only steps, only causes, or only options, ordered by time, by structure, or by importance. If you cannot sum up a group in one sentence that says more than its heading, split it.
- **The answer comes first.** A design doc or an article can open before the answer with only the situation the reader already accepts and the change that raises their question, and nothing new.
- **Fit the cap by cutting groups, not words.** Keep the top and the groups the reader needs for their next action. Cut the least needed groups first, starting with those furthest below the top, and link to where the cut material lives.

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
| Design doc | Open with the situation and the change, then give the answer and its groups. Give the rejected options and the open uncertainties their own groups. |
| Reference | Follow the structure of the product, not an argument. Each entry answers its own question. |
| Text an agent reads | State the intent first, then the rules. Give a reason only where it decides when or how a rule applies. Fold a list of cases into the principle they share. |

## 4. Show the structure

Make the layout show the pyramid. Each heading names a question or task of the reader, and each section answers one.

Make a screenshot or a diagram where the reader must find a place on a screen, or must grasp a relation such as what contains, flows to, or depends on what. Render it and look at it before you keep it. Drop a figure that only repeats a list. If a doc that will stay in use needs a figure you could not make, say in your reply that the figure is missing instead of describing it in prose.

## 5. Write the sentences

Before you draft, read the reference for the language: `$HOME/.claude/skills/tech-writing/references/japanese.md` or `$HOME/.claude/skills/tech-writing/references/english.md`. For a book chapter or a published article, also read `$HOME/.claude/skills/tech-writing/references/manuscript.md`.

- Start each sentence from what the previous sentence left in the reader's mind. If the reader must switch topic, the sentence belongs in another group.
- Write one kind of content in one register and one form. For example, write all steps as imperatives, and write the items of one list either all as full sentences or all as phrases.
- Say each point in full: who or what does what, when, and under what condition. "Restart as needed" becomes "If memory use exceeds 90%, restart the worker."
- Use the reader's words: the names they see in the code or the UI, or the terms they already use. Give each concept one name.
- Link each PR, issue, or ticket by its URL.
- In the points you keep, keep every cause, number, actor, and guarantee from the source. Keep hedges as hedges, and keep code, identifiers, commands, paths, and quotes exact.

Then count the length. If the text is over the cap, cut groups as in step 3.

## 6. Test with a fresh reader

Give a reader from a model family other than yours only the reader note and the text as the reader sees it: the Markdown with the image files of its figures, or a screenshot of the rendered page. Use Gemini through agy:

```bash
agy -p "$(cat $HOME/.claude/skills/tech-writing/references/reader-test.md)
Reader note: <file>
Text: <file> [<image>...]" --model gemini-4-neon-high --dangerously-skip-permissions \
  --settings '{"agentMode":"auto"}' --print-timeout 30m > <scratch>/reader.md 2> <scratch>/reader.log
```

If you are Gemini, or `agy usage` shows no Gemini quota, send the same prompt to FreeHand (`freehand -p`) and say so in your reply. If you are FreeHand, send it to a Claude `reviewer` subagent instead.

Compare the reader's one-sentence answer with your top, and its unanswered questions with your groups. Where they differ, the text failed, not the reader. Each question the text raises and does not answer, each place where the reader had to guess, and each jump or unneeded sentence it quotes is a failure too. Answer an unanswered question, or remove the line that raises it. Fix the structure, and test again after any change to the structure.

## 7. Rewrite with Gemini

Run the rewrite on every text a person reads, except a short acknowledgement such as 「わかった」. Run it even when your draft reads well to you: Gemini writes more natural sentences than you do, and it reads the sources and catches facts you got wrong.

1. Pass the reader note, if you wrote one, and the raw sources the text relies on, not a summary of your session. Pass local files such as a diff by path and public pages by URL. When noctiluca started your session (`NOCTILUCA_HUB_URL` is set), pass threads, tickets, notes, and PRs by link, because the rewriter can then read them itself. Otherwise export each one to a file and pass the file.
2. Run the script as a background task and wait for its completion notice. Never poll for it by process name (`pgrep -f`, `ps | grep`), because the polling command matches itself and loops forever.

   ```bash
   python3 -I $HOME/.claude/skills/tech-writing/scripts/gemini-rewrite [--kind slack|pr|doc|comment] [--voice "<persona and tone>"] <draft>... [--context <file|folder|url>...]
   ```

   - Pass each draft as a file, or pass one draft on stdin as `-` (`--kind slack - --context src.md <<'EOF'`).
   - `--voice` takes free text, such as the first person to use or the sentence endings. With `--kind slack`, it defaults to `$GEMINI_REWRITE_SLACK_VOICE`.
   - For code comments, pass the source files with `--edit`. The script rewrites the comments that `git diff HEAD` adds or changes, or every comment in a file without changes. Add `--base <rev>` to target committed changes. It writes the rewrites into the files and prints the diff. If a target file changed during the run, it exits with status 3, writes nothing, and prints the directory that holds the rewrites.
3. The output has up to three parts, each under its own heading:
   - The rewrite of each draft, also saved to a path the script prints. With `--edit`, the rewrite is in the files instead.
   - 変えた点: the facts it corrected from the sources, and the content it added or cut.
   - 確認したいこと: its open questions.
4. Check each listed change and each claim in the final text against the sources. Revert a change that invents a fact or turns a hedge into an assertion. Answer each open question from the sources or by asking the user. If neither settles it, keep the draft's wording there.
5. Keep the rewrite's wording everywhere else, except in a code comment. For a code comment, the rewrite is only a fact check: in the printed diff, keep the accuracy fixes and revert every other change.
6. If the final text is over the cap, cut groups as in step 3.

If the script reports that no model produced a rewrite, say in your reply that the rewrite did not run.

## Revising someone else's text

Report only the revised text, the changes you verified, and the open questions. Keep each sentence's emphasis and its distinction between what is done, what is current, and what is planned. If the source names an event only by a vague label, ask the author what happened.

## Shortening text an agent reads

Ask Gemini (`/gemini`) which points to cut and which to fold into the principle they share, and why. Apply the ones you accept, and then run step 7 with `--kind doc`.
