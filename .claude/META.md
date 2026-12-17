# Maintaining the house assets

Claude Code auto-loads `~/.claude/CLAUDE.md` (and `CLAUDE.local.md`). FreeHand and agy load the same file via the `~/.freehand/AGENTS.md` and `~/.gemini/config/AGENTS.md` symlinks. Do not create `~/.claude/rules/`: Claude Code loads it, but FreeHand and agy do not. Skill descriptions also enter every session's system prompt. This file is never loaded into agent context — it is maintainer documentation for anyone editing the shared rules or skills.

## File roles

- `CLAUDE.md` — the only always-loaded file, split into four sections:
  - Core Values — each value with the checkable rules that make it steer.
  - Process — workflow: Orchestrator and Implementer roles and loops.
  - Conventions — tool choices and mechanics.
  - Code — what code to write and avoid.
- `skills/` — occasion-specific workflows. Descriptions load in every session, while bodies load only on invocation or match.
- `refs/` — elaborations, recovery paths, and mechanics with zero standing cost, loaded only when a rule or skill points to them.
- `probes.md` — the few probes that specify an essential agent behavior (Change discipline).
- `~/.agents/skills/` — cross-agent skill registry: real directories own external skills, and Home Manager symlinks expose Claude-owned skills.

One role per file or section. Place new rules in the matching section, or question whether they belong at all.

## Editing principles

Two incidents ground these principles. In the verbose-agents episode (2026-07, commit 54cd518), aspirational values failed to steer, while operational devices worked. In the backfill-dismissal incident (2026-08, commit d48fb23), reviews caught a defect three times, yet undisciplined disposition still shipped a 40-minute migration. The takeaway: the effective axis is checkable vs. aspirational, not general vs. detailed. Compress by subsumption into checkable generalizations ("dismissal is a claim too"), never by abstraction into vibes ("be rigorous").

Calibration for the writing rules: the user's edits cut 50–90% of agent-written prose (measured 2026-07-30). A writer inside the session context cannot judge their own clarity.

Keep every instruction as short as possible without turning ambiguous (FreeHand's short prompts set the bar — user, 2026-12-04).

A line in a file that agents load stays for one of two reasons:
1. It is an environment fact the model cannot derive (`ax` exists, FreeHand has no subagents, who pushes), or an arbitrary choice among defensible options (`perl` not `sed`, one plan task per run). State a choice without justification.
2. A commit or this file records the incident, the owner's request, or the measurement behind it ("Dismissal is a claim too", d48fb23), and no test of that reason has passed without the line (Change discipline).

A line that states a rule but has no recorded incident, request, or measurement is unmeasured. Before calling a line unmeasured, search for its incident. `git log -S` on today's wording finds only the last rewording, so also search the wording before 4dde2b9 (a prose pass), 693e1b2 (which moved the rules from `.claude/rules/` into `CLAUDE.md`), and a5726c2 (the Codex-to-FreeHand rename). Do not cut a line because it is unmeasured: keep it until the evidence decides (Change discipline). You can add or keep two kinds of line without a recorded failure: the guardrail of a rule that stays, and a line that guards a trust boundary or a destructive operation.

Phrase a rule as the test that decides the case:
- a stop condition
- a named anti-pattern
- an output contract

Put the guardrail that makes strict compliance safe beside the rule. State resolved tensions, not one-sided slogans.

Do not write this recurring bloat. When an existing line contains it, cut it according to Change discipline:
- workflow narration the model performs anyway
- enumerated instances of a stated principle. Write one example, and add each further example only when a test fails without it.
- cross-file restatements. A pointer to a skill can hold a one-sentence summary (Placement).
- rationale that changes nothing the reader does. Write a reason only if it decides when or how the rule applies ("bare `git add -p` has no TTY and stages nothing"). Every other reason belongs in this file and in commit messages.

## Placement — the tier model

- Tier 0, always loaded (`CLAUDE.md`): values, role contracts, loop skeletons, and overrides whose occasion is not self-announcing (where the wrong default silently succeeds, so nothing prompts a lookup — `sed` works until it corrupts).
- Tier 1, skills (description always loaded, body on invocation): occasion-specific workflows. Keep descriptions routing-only: one sentence of what, plus the trigger condition. Put method in the body.
- Tier 2, `refs/` and skill `references/` (zero standing cost): elaborations, edge cases, recovery paths, rubrics.
- Demotion test: move a detail down if its trigger fires before the mistake from an unmissable cue (an error message, file type, loop step, or skill invocation). Otherwise keep it in place.
- Give each occasion's method one home: the skill. When a `CLAUDE.md` line or another skill leads to that occasion, it must name the skill and the step or condition that calls it (`/quality-review` in Accept and Verify, `/tech-writing` in `/pr`). It can summarize what the skill does in one sentence (the Ship step: "`/pr`: tidies commits, opens the PR, and runs `/address`"). It must not repeat any of the skill's commands or thresholds. Add a `CLAUDE.md` line only when the skill's description cannot route the request.

## Change discipline

- Add a line only for one of the two reasons in Editing principles, or as one of the two kinds of line that need no recorded failure.
- State the byte change of each edited file in the commit message. Size is the readout of a change, never its target.
- When a new lesson subsumes existing lines, replace them and name them in the commit message.
- Test a change before you commit it only when it cuts, weakens, or demotes a rule line (a clause such as an example or a reason counts as a line), or when the owner or an advisor doubts its effect. A new or reworded line needs no test when its commit states the reason. Test a demotion with the line in its new home, because it removes the line from every session.
  - Decide mainly by whether several models, research, and real-world results agree on the line's effect. A few runs are a signal, not a gate, because results shift between runs (`dup-list` in `probes.md`).
  - Run every test with and without the line on a scratch copy of the rules, never on the live `~/.claude/CLAUDE.md`, because every running session of the three agents loads that file. The runner in `probes.md` reads the live rules, so testing without a line requires another runner. State the models that ran and their pass counts in the commit message.
  - If a run with the line fails, the test cannot show what the line does. Fix the test or the line before deciding.
  - Test a line on a case that the line does not name. When an incident backs the line, replay the incident's steps from its commit message. A single prompt that passes without the line does not refute the incident: the probes for "Dismissal is a claim too" and for the whole-system rule passed without them (Log review, 87ab6f0).
- `probes.md` is a spec of essential agent behavior, not a log of every test. Add a probe only when its failure is silent and occurred with its rule loaded, in a real session or in a test. Keep every other result in the commit message. Run `probes.md` once in each PR that changes `CLAUDE.md` or a skill that a probe runs (`/pr`, `/tech-writing`), because a line unrelated to a probe can shift it (6ee1859).
- House rules and skills are procedures for a reader who cannot ask questions. Write English clearly in imperative form (condition before command, `must`/`can`), and Japanese per `references/japanese.md`. Vendored text keeps its upstream style.
- Models imitate the prompt's style, so a writing skill teaches by example as much as by rule. Before finishing an edit to a non-vendored asset, run `english.md`'s Self-check on changed lines and fix violations.
- Deduplicate across files: a rule living in two places is a future contradiction.
- In skill files, reference bundled files by absolute `$HOME/.claude/...` paths, never relative paths — subagents do not always run from the skill's directory.
- Enable the rule check once per clone. For the clone in `~`, run `git -C ~ config core.hooksPath .claude/scripts/git-hooks`. For any other clone, replace `~` with that clone's root. Never add `--global`, because a global `core.hooksPath` replaces the `.git/hooks` of every other repo. The pre-commit hook runs `rule-check`, which Home Manager builds from `.config/home-manager/scripts/rule-check`. It prints what it finds and never stops a commit.

## Shared skill registry

- A real directory owns a skill. A symlink only exposes it to another agent. Never mirror a symlink or replace another owner's real directory.
- `~/.config/home-manager/common/agent-skills.nix` exposes the top-level skills of `~/.claude/skills`. Adding, renaming, or deleting one there reaches FreeHand and agy at the next `home-manager switch`, which reads only files that git tracks.
- `~/.gitignore` ignores `~/.agents/skills/*` to keep those links out of git. If you add a real directory there, whitelist it.
- `~/.agents/skills/agent-browser` is a local rewrite (2026-10-13) of the upstream vercel-labs stub. `npx skills update` can overwrite it.

## Context-loading mechanics (verified 2026-07-11)

- Claude Code strips block-level HTML comments in `CLAUDE.md` before injection (documented, intended for maintainer notes) while preserving comments inside code blocks. `Read` shows comments as-is.
- FreeHand reads `CLAUDE.md` with its comments intact, so put maintainer notes here instead.
- Reference: https://code.claude.com/docs/en/memory.md
- Compaction preserves Tier 0 and the body of each loaded skill (first 5,000 tokens), summarizes away conversation-only instructions, and rereads at most five previously read files (verified 2026-11-18, https://code.claude.com/docs/en/context-window.md). Any rule that must survive a long session therefore belongs in Tier 0 or a `SKILL.md`, not a reference.

## Log review (2026-11-18)

The review read 829 typed prompts in 111 Claude Code sessions and 176 Codex briefs in 59 sessions since 2026-10-01, through `agtlog`.

- Thirteen sessions held 577 of the prompts and 302 of 340 compactions. In the 8 longest, the agent made no edit to a `CLAUDE.md` or `AGENTS.md`. The Memory rule in the Process section now names asides, and the `persist` probe guards it.
- No-rules ablation: `claude -p --safe-mode`, Fable 5.2 and Opus 5.5, three runs each. Without any rule, `dismissal` and `dup-alike` passed in 6 of 6 runs, `yagni` kept one knob configurable in 6 of 6, and `dup-flag`, `dup-branch`, and `dup-list` passed in 0 of 6. The single-source-of-truth rule and the ladder stay.
- `dup-list` is unstable: it passed in 4 of 6 runs on the rules before the review and in 6 of 8 after.
- Cut from Tier 0: the `tee` rule, the batching and symbol-level-read rule, "Boring over clever", "Skip them for mechanical work", the sentence that repeated "Dismissal is a claim too" in Accept, and the Implementer's "Ask only when" list, which the work preamble of the Implementer's runner stated at the time. Every probe held afterward. e960068 (2026-12-04) deleted the runner and its preamble, so no file states that list now.
- Reading budget in `skills/tech-writing` principle 1: two tasks rebuilt from a session where the user called the output too long (a PR body and a design document), three `claude -p --safe-mode` writers per arm, each with about 16,000 characters of session transcript, and one blind judge per task. Mean rank: 3.0 with the budget sentence, 4.0 without. PR bodies were 17% shorter (median) and design documents 2%. Meaning slips did not differ.
- Not adopted, untested: both judges ranked by order, not length. The top outputs put the reader's decisions and blockers, or a summary, first.
- `references/runbook.md` collected the demands that the user repeated for runbooks in four repositories, until the 2026-12-17 rebuild folded it into the method.

## Credits

- The Code section of `CLAUDE.md` adapts the "ponytail" skill by Dietrich Gebert (MIT): https://github.com/DietrichGebert/ponytail — the ladder, no-unrequested-abstractions, and never-simplify-away guardrails come from there. Local changes: a proven-library rung (we prefer mature libraries over hand-rolled code), root-cause fixes phrased as "the layer that owns the violated invariant", and idiom-not-verbosity repo matching. No-unrequested-abstractions and idiom-not-verbosity now live in `skills/quality-review/rubric.md` (Simplicity).
  - The whole-system rule (2026-12-16) is the owner's principle. It extends the ladder from the smallest addition to the smallest system, including a change to the existing design. Its incident: asked to make a cloud alert name the root resource and say "failure", a delegated agent designed about 260 lines on a vendor's notification features, where a 4-line template change did the job. Rung 2 (reuse what exists) alone keeps a design in a local optimum.
- The single-source-of-truth rule in the Code section and `refs/single-source-of-truth.md` adapts pstack by poteto (MIT, commit 6b78e9f4e46c75d1697d837e51f07c2692e60b24): https://github.com/cursor/plugins/tree/main/pstack
  - Sources: its Model the Domain principle (enum, table, dispatch point, state machine), "derive instead of sync" from Minimize Reader Load, and the "Hand-synced list" red flag of its architect skill.
  - Not adopted: Migrate Callers Then Delete Legacy APIs, the guard test of Fix Root Causes, and Attack the Premise. On 2026-10-19, one-off probes that `probes.md` does not keep showed that Claude and Codex already followed each one in 4 of 4 runs without a new rule.
  - `skills/refactor` adapts its Refactoring playbook (commit 9135d66d66425d718013ad0d465b1b52a238eafc): the pin, with "Type check and lint are not a pin", the target-shape step, subtraction before reshaping, and the revert of a change that lowers no reader load. Not adopted: a characterization test written before each move. The pin is a check that the repo already has, and a review by another model family covers the areas that it does not observe.
- `skills/quality-review` (2026-10-13) merges the former `feedback`, which reviewed against the ISO/IEC 25010:2023 quality model, and `qa-review`, whose scenario angles adapt Nexta's "7 QA personas": https://zenn.dev/nexta_/articles/be13a2395a5d2a
- `skills/tech-writing` merges two sources into one language-neutral core plus language references (2026-08-03):
  - AminBlg/SimpleEnglish (MIT, commit 379728b51981b6d2ee1de0f201164483a9648972): https://github.com/AminBlg/SimpleEnglish — the ASD-STE100-derived sentence mechanics and `references/english.md`. Local changes:
    - We dropped strict mode and the dictionary apparatus.
    - We scoped the modal ladder so that epistemic uncertainty and counterfactuals survive (the global ban would erase them).
    - We scoped condition-first to procedural text.
    - A participle or gerund that acts as an adjective or a noun is correct, and a counterfactual keeps "would have".
    - We dropped the spelling rule and the paragraph cap (2026-10-07).
    - We dropped `scripts/ste_lint.py` (2026-10-13): no instruction referenced it.
    - The 2026-11-17 ablation (below) kept the active voice, no contractions or semicolons, and the modal rules. Without the skill, writers broke them in all four English outputs. It dropped simple tenses, participle clauses, Latin abbreviations, the word caps, the filler table, and the term sets. No output in any arm used a filler-table word, and the no-skill outputs that broke the other rules ranked as high as the skill outputs.
  - k16shikano's Japanese writing norms (https://gist.github.com/k16shikano/fd287c3133457c4fd8f5601d34aa817d, formerly `skills/japanese-tech-writing`):
    - Its argument rigor and redundancy devices went language-neutral into the core.
    - Its 整形 and LLM口調 lists lived in `references/japanese.md` until 2026-10-03. That day the user chose to rebuild japanese.md from yomiyasu alone, which dropped the rules that only k16shikano held: one sentence per line, no 中黒 for lists, 「**用語**：説明」 glossaries, its LLM口調 words that yomiyasu lacks (正面から系, 空虚な形容, 空虚な動詞, 〜において), and the Japanese forms of the argument devices.
    - `references/manuscript.md` stayed unchanged until the 2026-10-01 yomiyasu integration, which removed its Japanese–Latin spaces and two lines that the core now holds.
    - We dropped its permission to soften a grounded claim for tone (「語調を整えるための意図的な緩和は許す」), because it contradicts the core hedge rule (2026-10-01).
    - On 2026-10-07 we cut manuscript.md to the rules that change a draft. We merged its unused-detail rules into one line, dropped its rules that the core holds, and dropped the person-name exception for historical figures.
    - The 2026-11-17 ablation cut manuscript.md to 整形 and 演出と見出し. Two no-skill article sections broke none of the paragraph, argument, reader-load, and viewpoint rules, but broke the drama or heading rules in both audits (two and three hits). 読者への誠実さ and the appositive and new-example rules had no occasion in the test, and we cut them untested. The term rule moved to japanese.md「語を選ぶ」.
- `skills/tech-writing` adapts rules from nanaism/yomiyasu (MIT): https://github.com/nanaism/yomiyasu — a Japanese rewrite skill against machine-sounding prose. Its author explains the design in https://zenn.dev/algoartis/articles/0b1c731881b25c (read 2026-10-07). Earlier pins were commit 30ee6041c328ce21d38a7963f667e079a93d7a12 (2026-10-01) and commit 8f77b7aa8f19c3f718b511e71a3eee5d06eb3013 (v1.0.8, 2026-10-07). The current pin is commit db78b9bc5e868549b517a037df7a4d1c93edac23 (v3.1.0, 2026-11-12). Its `LICENSE` and `UNICODE-LICENSE.txt` did not change.
  - japanese.md sources: 「語を選ぶ」 is the owner's principle (2026-11-17), and it matches upstream `references/calques.md` §2. In 「表記」, the no-space rule is a local choice (upstream keeps the source spacing), and the personification line comes from 本体「比喩動詞の具体化と擬人化の解消」.
  - The core's principle 3 comes from its 意味の保持 and 情報の不増補. Upstream measured its own value as meaning preservation (CHANGELOG 3.0.0「測ったこと」): AI judges preferred no skill for readability 23 to 1, and no skill changed meaning 14 times against 2. The tense clause of principle 3 (a finished change, current behavior, or a plan) comes from v1.0.8 (本体「文の働き」).
  - Dropped by the 2026-11-17 ablation: 文書の立場と文末, the 「も」 rule, the metaphor-verb table, the replaced nouns, the openers and closers, and every rule of 記号と空白 except the spacing. Writers without the skill followed them, or the lint flags them (dashes, trailing colons, non-rendering bold, three equal endings in a row, and part of the slop words). The 体言止め rule became a case of principle 1. The sentence-length and comma rules went too. Writers without the skill broke the 60-character limit 6 times with no lower readability score, and writers under the old comma rules wrote more pause commas than writers without them (11 against 4). The lint's pause_comma covers that case.
  - Earlier drops: the tech/business/essay modes, the 20% kanji-ratio target (unsourced, unmeasured), the list and bold caps, the output format, the academic citations, and the linter's 0–100 score (Goodhart). We do not use its `excess_list` and `excess_bold` findings.
  - Not generalized: the em-dash ban (native English punctuation that the house style uses) and the trailing-colon ban (English lead-in colons are native).
- On 2026-12-17 the owner had `skills/tech-writing` rebuilt around Barbara Minto's pyramid, after an agent-written install page mixed two reader goals, added a false guarantee, and passed the rewrite unchanged:
  - The skill now decides the reader's question, a one-sentence answer, and only the groups that answer the questions it raises, before any sentence. A fresh reader from another family (`references/reader-test.md`, Gemini through `agy`) grades the structure without the sources; the rewrite still follows. Research on LLM writing found symptom lists and "take your time" ineffective, and fresh-context readers and stated readers effective, so the steps end in written artifacts that a later step checks.
  - Eval: four tasks (a docs section on update and uninstall, a Slack report, a Japanese PR body, a Windows install section), arms old skill, new skill, and new skill plus rewrite, judged blind by Gemini 4 Neon and GPT-6.3 astra. Neon ranked both new arms above the old in all four; astra ranked the old skill first on two, because the new drafts had factual slips. The rewrite fixed one data-loss slip. The owner read all twelve texts and found new skill plus rewrite clearly best and most natural in all four, so the rewrite stays.
  - The owner then added the reader's time budget: the writer estimates it per situation, low, because models overestimate it (a chat post about ten seconds, a PR body a minute at most), and fits it by cutting whole groups.
  - `references/examples.md` annotates popular Japanese and English posts from 2018–2021, chosen by Zenn likes and Hatena bookmarks; quotes are short and linked.
  - Removed: `references/runbook.md` (its run-the-commands rule is in step 1, its section-by-when rule in the pyramid), english.md's self-check regex, and the rule to keep the rewrite's length.
- On 2026-12-04 the owner moved fine wording to a model rewrite and merged `skills/cold-read` into `skills/tech-writing`:
  - `scripts/gemini-rewrite` sends each text through Gemini (`agy`) with `references/rewrite-prompt.md`. It falls back to Claude Opus (`claude -p --safe-mode`). At first the model was `gemini-4-hydrogen-high` on the free weekly quota. 248dd57 (2026-12-07) made `gemini-4-hydrogen-medium` the default after the owner subscribed to Google AI Pro.
  - The rewriter has none of the writer's session context, so it takes over the fresh-reader role of cold-read. The two engines do not load the same rules. Since 5f31ae0 (2026-12-07), agy loads `CLAUDE.md` through `~/.gemini/config/AGENTS.md`, and the Claude fallback loads no rules in safe mode. For 5f31ae0, three rewrites ran with the rules loaded, and each returned a plain rewrite with no tool calls.
  - Trial on four texts (a Slack alert reply, two PR bodies, and a Slite section): with the sources as files, Gemini caught the factual errors that the lint and the old rules caught, plus one that they missed. A rule that kept the rewrite as short as the draft was dropped at the owner's request: a readable rewrite is usually longer.
  - Removed: the yomiyasu lint and diff, `markdown_visibility.py`, `words/`, `calque_candidates.py`, `LICENSE-yomiyasu-Unicode`, and japanese.md「点検」. english.md "Self-check" stayed until 2026-12-17.
  - agy facts: `toolPermission: strict` ends a headless turn right after the first read, so the script uses `agentMode: auto`. A deny rule beats every allow rule. A `command(*)` deny held in auto mode. agy discovers `~/.agents/skills` on its own, so the prompt tells the model not to read skills.
  - Neither engine limits the rewriter's tools: both run with `--dangerously-skip-permissions`. From 0aff46d (2026-12-04), both engines denied reads of the token stores, by the literal path and its realpath, because a planted instruction can make the rewriter read a token and leak it in a URL. With that deny in place, the Claude side refused a planted file in a live test, also through a symlink. 4806b8f (2026-12-07) dropped the deny so that the calling model decides what a rewrite reads, runs, or writes. The owner accepted the risk.
  - Edit mode lets the model edit copies in a temp dir. Claude Code denies a headless edit under `.claude/` even with an allow rule (tested 2026-12-04).
- The 2026-11-17 ablation rebuilt `skills/tech-writing` as three principles with one to three examples each, plus the lint, and cut `skills/cold-read` the same way:
  - Method: six fixed tasks (a Japanese Slack report, a Japanese PR body, a Japanese deslop revision, an English PR body, a cold read of a README, and a Japanese article section). Two `claude -p --safe-mode` writers per task ran for each arm: the old skill, the new skill, and no skill. Safe mode loads no user skill, CLAUDE.md, or rule, and the skill arms got the skill body in the system prompt. A blind `claude -p --safe-mode` judge scored each task, and a blind auditor counted the old rules that each output broke.
  - Result on the five writing tasks: the arms tied on readability (mean rank 3.5 of 6 each). The judges listed 6 meaning slips for the old skill, 0 for the new skill, and 13 for no skill.
  - A tested rule stayed only if writers without it lost readability, meaning, or term choice, or broke an owner choice (the spacing, the English mechanics). Writers without the skill wrote restatements, lists for reasoning, and bold labels, and the judges did not rank them lower for it.
  - The examples steer hard. Two writers copied a hedge example word for word when it came from their task, so the examples come from outside the tasks.
  - cold-read lost its three-reviewer step. Three reviewers doubled the cost of a README cold read ($1.04 against $0.57) and did not change the result in two reruns.
  - cold-read kept "For style repairs, follow tech-writing". With "For the rewrite" instead, README writers left out facts that only the code shows: 2 of 10 READMEs mentioned the `--dry-run` flag, against 6 of 6 with the old wording.
  - The prose shrank from 24,638 to 9,546 bytes.
- `skills/tech-writing` adapts the method of "explain-before-shorten" by Kazuki Ota (https://zenn.dev/microsoft/articles/explain-before-shorten, published 2026-10-26, read 2026-10-28). The article states no license, so we took its method and wrote our own text and examples:
  - Adopted: its order (choose the points, then explain each as if aloud) and its table of over-shortened phrases, as SKILL.md principle 1. The 2026-11-17 rebuild dropped the shorten-then-restore steps, because principle 1 now says not to force a point short.
  - The label principle replaced these former bullets: write the action as a verb, name the actor, replace a figurative verb, replace "as needed" with a condition, name each cause of an aggregate problem, and give the mechanism of a causal claim.
  - Not adopted: its slide render check (Own the outcome covers it), its output and missing-information tables (the revision rules cover them), and its trigger phrases (the description stays routing-only).
  - A/B test on 2026-10-28: four tasks (a Japanese slide, an English PR body, an English on-call message, a Japanese wiki section), two fresh `claude -p` runs per variant, and a blind judge per task. The first draft lost both Japanese tasks to over-compression, which step 4 now catches. The final version ranked above both old-skill outputs on all four tasks (8 of 8). Codex followed the final version on both Japanese tasks.
- `skills/define` adapts the method of gabriel's "the master prompt (fix any vibecoded project)" (https://x.com/gabriel1/status/2130749150522114306, read 2026-12-12). The article states no license, so we took its method and wrote our own text. The method first lived in `skills/rethink` (2026-12-12), which the owner split from `skills/refactor` so that refactor keeps behavior. On 2026-12-16 the owner asked for the method before every plan, so `/define` absorbed it and `skills/rethink` was deleted. "Simpler means a reader knows less" moved into the whole-system rule (`CLAUDE.md`, Code).
  - Adopted: intent from the raw requests with recency, alternatives from safe to radical including one that removes the work, the default-cut list with the burden on keeping, "simpler means a reader knows less", the obvious checks, the checked-or-inferred labels, the batched decisions with one proceed question, and a small slice before scaling.
  - The intent value in `CLAUDE.md` (Core Values, 2026-12-14) carries the article's "understand my intent" step and the step back of "zoom out maximally" to every request, at the owner's request. It also adopts serving the intent over a literal request that works against it, with a report; a scope change or a hard-to-reverse step stays a proposal.
  - Not adopted: exhaustive web research, 2–4× size targets (sizes are readouts), "don't stop", and the UI section. A FreeHand (gpt-6.2-astra) review replaced unconditional deletion for house assets with `META.md`'s change discipline.
