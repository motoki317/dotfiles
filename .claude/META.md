# Maintaining the house assets

This file guides anyone who edits the shared rules or skills. No agent loads it. Record the incident, request, or measurement behind a change in its commit message or PR, never here.

## Placement — the tier model

- Tier 0, `CLAUDE.md`, always loaded: Claude Code loads it, and FreeHand and agy load it through the `~/.freehand/AGENTS.md` and `~/.gemini/config/AGENTS.md` symlinks. Do not create `~/.claude/rules/`: FreeHand and agy do not load it. Claude Code strips block-level HTML comments from `CLAUDE.md`, but FreeHand reads them, so keep maintainer notes in this file.
  - It holds values, role contracts, loop skeletons, and overrides whose occasion is not self-announcing (where the wrong default silently succeeds, so nothing prompts a lookup — `sed` works until it corrupts).
  - Each section holds one kind of rule: Core Values (values with the checkable rules that make them steer), Process (roles and loops), Conventions (tool choices and mechanics), Code (what code to write and avoid). Put a new rule in its section, or question whether it belongs at all.
- Tier 1, `skills/`: occasion-specific workflows. Descriptions load in every session, so keep them routing-only: one sentence of what, plus the trigger condition. Put the method in the body.
- Tier 2, `refs/` and skill `references/`: elaborations, edge cases, recovery paths, and rubrics. Agents load them only when a rule or skill points to them.
- Demotion test: move a detail down if its trigger fires before the mistake from an unmissable cue (an error message, file type, loop step, or skill invocation). Otherwise keep it in place.
- Compaction keeps Tier 0 and the first 5,000 tokens of each loaded skill body, and rereads at most five previously read files (https://code.claude.com/docs/en/context-window.md). A rule that must survive a long session belongs in Tier 0 or a `SKILL.md`.
- Give each occasion's method one home: the skill. When a `CLAUDE.md` line or another skill leads to that occasion, it must name the skill and the step or condition that calls it (`/quality-review` in Accept and Verify). It can summarize the skill in one sentence (the Ship step: "`/pr`: tidies commits, opens the PR, and runs `/address`"), but must not repeat the skill's commands or thresholds. Add a `CLAUDE.md` line only when the skill's description cannot route the request.

## Editing principles

Write each rule as a checkable test, never an aspiration: a stop condition, a named anti-pattern, or an output contract. Compress by subsuming lines into a checkable generalization ("dismissal is a claim too"), never by abstracting them into vibes ("be rigorous"). Put the guardrail that makes strict compliance safe beside the rule, and state resolved tensions, not one-sided slogans. Keep every instruction as short as it can be without turning ambiguous.

Add or keep a line in a file that agents load only for one of two reasons:
1. It states an environment fact the model cannot derive (`ax` exists, FreeHand has no subagents, who pushes), or an arbitrary choice among defensible options (`perl` not `sed`, one plan task per run). State a choice without justification.
2. A commit message or PR records the incident, the owner's request, or the measurement behind it, and no test of that reason has passed without the line (Change discipline).

Two kinds of line need neither: the guardrail of a rule that stays, and a line that guards a trust boundary or a destructive operation.

A line with no record is unmeasured. Before you call it unmeasured, search for its record with `git log -S`. Searching the current wording finds only the last rewording, so also search the wording before 4dde2b9 (a prose pass), 693e1b2 (the move from `.claude/rules/`), and a5726c2 (Codex, now FreeHand). Do not cut a line because it is unmeasured: keep it until the evidence decides.

Do not write this recurring bloat, and cut it from existing lines per Change discipline:
- Workflow narration the model performs anyway.
- Enumerated instances of a stated principle. Write one example, and add another only when a test fails without it.
- Cross-file restatements. A pointer to a skill can hold a one-sentence summary (Placement).
- Rationale that changes nothing the reader does. Write a reason only if it decides when or how the rule applies ("bare `git add -p` has no TTY and stages nothing"). Every other reason belongs in the commit message.

## Change discipline

- State the byte change of each edited file in the commit message. Size is the readout of a change, never its target.
- When a new lesson subsumes existing lines, replace them and name them in the commit message.
- Test a change before you commit it only when it cuts, weakens, or demotes a rule line (a clause such as an example or a reason counts as a line), or when the owner or an advisor doubts its effect. A new or reworded line needs no test when its commit states the reason. Test a demotion with the line in its new home, because it removes the line from every session.
  - Decide mainly by whether several models, research, and real-world results agree on the line's effect. A few runs are a signal, not a gate, because results shift between runs.
  - Run every test with and without the line on a scratch copy of the rules, never on the live `~/.claude/CLAUDE.md`, which every running session of the three agents loads. The runner in `probes.md` reads the live rules, so testing without a line requires another runner. State the models that ran and their pass counts in the commit message.
  - If a run with the line fails, the test cannot show what the line does. Fix the test or the line before deciding.
  - Test a line on a case that the line does not name, and keep a skill's examples out of the test tasks: writers copy an example from their own task word for word. When an incident backs the line, replay the incident's steps from its commit message. A single prompt that passes without the line does not refute the incident.
- `probes.md` is a spec of essential agent behavior, not a log of tests. Add a probe only when its failure is silent and occurred with its rule loaded, in a real session or in a test. Keep every other result in the commit message. Run `probes.md` once in each PR that changes `CLAUDE.md` or a skill that a probe runs (`/pr`, `/tech-writing`), because a line unrelated to a probe can shift it.
- Write house rules and skills as imperative procedures (condition before command) for a reader who cannot ask questions, and apply `/tech-writing` to the changed lines before you finish. Models imitate the prompt's style, so a writing skill teaches by example as much as by rule. Vendored text keeps its upstream style.
- In skill files, reference bundled files by absolute `$HOME/.claude/...` paths, never relative paths, because subagents do not always run from the skill's directory.
- Enable the rule check once per clone: `git -C <clone root> config core.hooksPath .claude/scripts/git-hooks`. Never add `--global`, because a global `core.hooksPath` replaces the `.git/hooks` of every other repo. The pre-commit hook runs `rule-check`, which Home Manager builds from `.config/home-manager/scripts/rule-check`. It prints what it finds and never stops a commit.

## Shared skill registry

- `~/.agents/skills/` is the cross-agent skill registry. A real directory owns a skill. A symlink only exposes it to another agent. Never mirror a symlink or replace another owner's real directory.
- `~/.config/home-manager/common/agent-skills.nix` exposes the top-level skills of `~/.claude/skills`. Adding, renaming, or deleting one there reaches FreeHand and agy at the next `home-manager switch`, which reads only files that git tracks.
- `~/.gitignore` ignores `~/.agents/skills/*` to keep those links out of git. If you add a real directory there, whitelist it.
- `~/.agents/skills/agent-browser` is a local rewrite of the upstream vercel-labs stub. `npx skills update` can overwrite it.

## Credits

- The Code section of `CLAUDE.md` and the Simplicity rubric of `skills/quality-review` adapt the "ponytail" skill by Dietrich Gebert (MIT): https://github.com/DietrichGebert/ponytail
- The single-source-of-truth rule, `refs/single-source-of-truth.md`, and `skills/refactor` adapt pstack by poteto (MIT): https://github.com/cursor/plugins/tree/main/pstack
- `skills/quality-review`'s scenario angles adapt Nexta's "7 QA personas": https://zenn.dev/nexta_/articles/be13a2395a5d2a
- `skills/tech-writing`:
  - `references/english.md` adapts AminBlg/SimpleEnglish (MIT, `LICENSE-SimpleEnglish`): https://github.com/AminBlg/SimpleEnglish
  - `references/japanese.md` and the meaning-preservation rules adapt nanaism/yomiyasu (MIT, `LICENSE-yomiyasu`): https://github.com/nanaism/yomiyasu
  - `references/manuscript.md` adapts k16shikano's Japanese writing norms: https://gist.github.com/k16shikano/fd287c3133457c4fd8f5601d34aa817d
  - The skill takes the method, not the text, of Kazuki Ota's "explain-before-shorten" (no license stated): https://zenn.dev/microsoft/articles/explain-before-shorten
  - `references/examples.md` quotes published posts: keep each quote short and linked.
- `skills/define` and the intent value in `CLAUDE.md` take the method, not the text, of gabriel's "the master prompt (fix any vibecoded project)" (no license stated): https://x.com/gabriel1/status/2130749150522114306
