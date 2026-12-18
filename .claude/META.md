# Maintaining the shared rules and skills

This file guides anyone who edits the agents' shared rules (`CLAUDE.md`) or skills. No agent loads it. Record the incident, request, or measurement behind a change in the commit message or PR, never here.

## Where a rule belongs

Agents load the files at three levels. Put each detail at the lowest level that still reaches the agent before it makes the mistake.

- **`CLAUDE.md` is always loaded.** Claude Code loads it, and FreeHand and agy load it through the symlinks `~/.freehand/AGENTS.md` and `~/.gemini/config/AGENTS.md`. Do not create `~/.claude/rules/`, because FreeHand and agy do not load it. Keep maintainer notes in this file, not in HTML comments in `CLAUDE.md`: Claude Code strips block-level HTML comments, but FreeHand reads them.
  - `CLAUDE.md` holds values, the roles and what each must do, the outline of each loop, and the overrides that nothing else would prompt an agent to look up: cases where the wrong default succeeds silently (`sed` works until it corrupts a file).
  - The file is a pyramid. It opens with the core idea, each section and group opens with a one-line parent statement, and each line under it explains that parent.
  - Each section holds one kind of rule. Core Values holds the values, each with the checkable rules that make them steer behavior. Process holds the roles, the loops, and the advisors. Memory says where to write down what must outlast the session. Code holds what code to write and what to avoid. Tools holds tool choices and how to use them. Put a new rule in its section, or ask whether it belongs at all.
- **A skill (`skills/`) loads when its occasion comes up.** Every session loads each skill's `description`, so keep the description to routing: one sentence on what the skill does, plus when to use it. Put the method in the body.
- **`refs/` and a skill's `references/` load only when a rule or skill points to them.** They hold elaborations, edge cases, recovery paths, and rubrics.

Move a detail down a level only if something the agent cannot miss comes up before the mistake and leads it there: an error message, a file type, a loop step, or a skill invocation. Otherwise keep it where it is.

A long session survives compaction only partly. Compaction keeps `CLAUDE.md` and the first 5,000 tokens of each loaded skill body, and rereads at most five files that the session had read (https://code.claude.com/docs/en/context-window.md). So a rule that must hold for a whole long session belongs in `CLAUDE.md` or a `SKILL.md`.

Give each occasion's method one home: its skill. When a `CLAUDE.md` line or another skill leads to that occasion, it must name the skill and the step or condition that calls it (`/quality-review` in Accept and Verify). It can summarize the skill in one sentence, as the Ship step does ("`/pr`, which tidies the commits, opens the PR, and runs `/address`"), but it must not repeat the skill's commands or thresholds. Add a `CLAUDE.md` line only when the skill's description cannot route the request by itself.

## Which lines to write

Write each rule as something a reader can check, not as an aspiration: a condition to stop at, a named anti-pattern, or an output contract. To shorten, fold several lines into one checkable generalization ("dismissal is a claim too"), never into a vague one ("be rigorous"). Beside a rule, state the exception that keeps strict compliance from doing harm. When two rules pull in opposite directions, say which one wins and when, instead of stating either one alone. Keep each instruction as short as it can be without becoming ambiguous.

A file that agents load can hold a line only for one of two reasons:
1. The line states a fact about the environment that the model cannot derive (`ax` exists, FreeHand has no subagents, who pushes), or an arbitrary choice among defensible options (`perl` not `sed`, or one plan task per run). State such a choice without a justification.
2. A commit message or PR records the incident, the owner's request, or the measurement behind the line, and no test of that reason has passed without the line (see "Changing and testing a rule").

Two kinds of line need neither reason: the exception that makes a kept rule safe, and a line that guards a trust boundary or a destructive operation.

A line with no such record is unmeasured. Before you call it unmeasured, search for its record with `git log -S`. Searching the current wording finds only the latest rewording, so also search the wording from before commit 4dde2b9 (a prose pass), commit 693e1b2 (the move from `.claude/rules/`), and commit a5726c2 (Codex, now FreeHand). Do not cut a line only because it is unmeasured: keep it until evidence decides.

Do not write these kinds of bloat, and when you change an existing line that has them, cut them under the rules of "Changing and testing a rule":
- Narration of a workflow the model follows anyway.
- A list of instances of a principle that the line already states. Give one example, and add another only when a test fails without it.
- A restatement of another file. A pointer to a skill can carry a one-sentence summary (see "Where a rule belongs").
- A reason that changes nothing the reader does. Give a reason only when it decides when or how the rule applies ("bare `git add -p` has no TTY and stages nothing"). Every other reason belongs in the commit message.

## Changing and testing a rule

- In the commit message, state how many bytes each edited file gained or lost. Size shows what a change did. Never make it the goal.
- When a new lesson covers existing lines, replace those lines and name them in the commit message.
- Test a change before you commit it only when it cuts, weakens, or moves down a rule line, or when the owner or an advisor doubts its effect. A clause such as an example or a reason counts as a line. A new or reworded line needs no test when its commit states the reason. Test a line you move down in its new home, because the move removes it from every session.
  - Decide mainly by whether several models, research, and real-world results agree on the line's effect. A few runs are a signal, not a gate, because results vary between runs.
  - Run every test with and without the line on a scratch copy of the rules, never on the live `~/.claude/CLAUDE.md`, which every running session of the three agents loads. The script in `probes.md` reads the live rules, so testing without a line needs another runner. State the models that ran and their pass counts in the commit message.
  - If a run with the line fails, the test cannot show what the line does. Fix the test or the line before deciding.
  - Test a line on a case that the line does not name, and keep a skill's own examples out of the test tasks, because models copy an example from their own task word for word. When an incident backs the line, replay the incident's steps from its commit message. One prompt that passes without the line does not refute the incident.
- `probes.md` specifies essential agent behavior, not a log of tests. Add a probe only when its failure is silent and occurred while its rule was loaded, in a real session or in a test. Keep every other result in the commit message. Run `probes.md` once in each PR that changes `CLAUDE.md` or a skill that a probe runs (`/pr`, `/tech-writing`), because even an unrelated line can shift a probe's result.
- Write the rules and skills as imperative procedures, each condition before its command, for a reader who cannot ask questions. Apply `/tech-writing` to the changed lines before you finish. Models imitate the style of their prompt, so a writing skill teaches by example as much as by its rules. Vendored text keeps its upstream style.
- In skill files, refer to bundled files by absolute `$HOME/.claude/...` paths, never by relative paths, because subagents do not always run from the skill's directory.
- Turn on the rule check once in each clone: `git -C <clone root> config core.hooksPath .claude/scripts/git-hooks`. Never add `--global`, because a global `core.hooksPath` replaces the `.git/hooks` of every other repo. The pre-commit hook runs `rule-check`, which Home Manager builds from `.config/home-manager/scripts/rule-check`. It prints what it finds and never stops a commit.

## Shared skill registry

- `~/.agents/skills/` is the skill registry that all agents share. A real directory owns a skill, and a symlink only exposes it to another agent. Never copy a symlinked skill into a real directory, and never replace a real directory that another owner keeps there.
- `~/.config/home-manager/common/agent-skills.nix` links each top-level skill of `~/.claude/skills` into the registry, except those in its `claudeOnly` list (`gemini`). When you add, rename, or delete a skill, the change reaches FreeHand and agy at the next `home-manager switch`, which sees only files that git tracks.
- `~/.gitignore` ignores `~/.agents/skills/*` to keep the links out of git. If you add a real directory there, whitelist it.
- `~/.agents/skills/agent-browser` is a local rewrite of the upstream vercel-labs stub, so `npx skills update` can overwrite it.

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
