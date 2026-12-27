# Maintaining the shared rules and skills

This file guides anyone who edits the agents' shared rules (`CLAUDE.md`) or skills. No agent loads it. Record the reason for a change in the commit message or PR, not here.

## Where a rule belongs

Put each detail at the lowest level that still reaches the agent before it makes the mistake.

- **`CLAUDE.md` is always loaded**, by Claude Code and, through the symlinks `~/.freehand/AGENTS.md`, `~/.codex/AGENTS.md`, and `~/.gemini/config/AGENTS.md`, by FreeHand, Codex, and agy. Do not create `~/.claude/rules/`, because FreeHand and agy do not load it. Keep maintainer notes here, not in HTML comments: Claude Code strips them, but FreeHand reads them.
  - It holds the purposes, the roles, the outline of the process, and overrides of defaults that fail silently (`sed` works until it corrupts a file).
  - It is a pyramid: the core idea first, then one section for each thing the owner wants from agents, opened by the purpose or reason from which a model can derive most rules. The pyramid section says how to think in every step, Goal what to work for, Evidence when a claim holds, Code and text what to leave behind, Process the loop of the work and which model does each step, Memory where to record what outlasts the session, and Tools the environment facts. Each line below serves its section's purpose. When two rules conflict, write the purpose of each instead of adding an exception.
- **A skill loads when its occasion comes up.** Every session loads each skill's `description`, so keep it to routing: what the skill does and when to use it.
- **`refs/` and a skill's `references/` load only when a rule or skill points to them.**

Move a detail down a level only if something the agent cannot miss leads it there before the mistake, such as an error message, a loop step, or a skill invocation.

Compaction keeps `CLAUDE.md` and the first 5,000 tokens of each loaded skill body, and rereads at most five files (https://code.claude.com/docs/en/context-window.md). A rule that must hold for a whole session belongs in `CLAUDE.md` or a `SKILL.md`.

Give each occasion's method one home: its skill. A line that leads to the skill names it and the step that calls it, and can summarize it in one sentence, but does not repeat its commands or thresholds.

## Which lines to write

Delete a line when a strong model would act the same way without it. Keep only:
- a fact about the environment that the model cannot derive (`ax` exists, FreeHand has no subagents),
- an arbitrary choice among defensible options (`perl`, not `sed`), stated without a justification,
- a guard for a trust boundary or a destructive operation, and the exception that makes a kept rule safe,
- a rule that fixes a mistake the model still makes. Its commit message records the mistake.

So delete narration of a workflow the model follows anyway, lists of instances (keep one example), restatements of another file, and reasons that do not decide when or how a rule applies. A recorded reason alone does not keep a line: the mistake must still happen without it. When you doubt that, test it (below).

Write each kept rule as something a reader can check: a condition to stop at, a named anti-pattern, or an output contract. When two rules conflict, say which one wins.

Write in plain English for a reader who cannot ask questions, as `/tech-writing` says for text an agent reads. Models imitate the style of their prompt. Vendored text keeps its upstream style.

## Changing and testing a rule

- In the commit message, state how many bytes or words each file gained or lost, and name each deleted rule by kind.
- Test a cut when the owner or an advisor doubts it, or when the line guarded a mistake that you saw in a real session. Run the test with and without the line on a scratch copy of the rules (a scratch `CLAUDE_CONFIG_DIR`), never on the live `~/.claude`, which running sessions load. Test on a case that the line does not name, because models copy examples. State the models and their pass counts in the commit message.
- `probes.md` specifies essential agent behavior. Add a probe only for a silent failure that happened while its rule was loaded. Run `probes.md` once in each PR that changes `CLAUDE.md` or a skill that a probe runs (`/pr`, `/tech-writing`).
- In skill files, refer to bundled files by absolute `$HOME/.claude/...` paths, because subagents do not always run from the skill's directory.
- Turn on the rule check once in each clone: `git -C <clone root> config core.hooksPath .claude/scripts/git-hooks`. Never add `--global`, because it replaces the `.git/hooks` of every other repo. The hook runs `rule-check` (built from `.config/home-manager/scripts/rule-check`), which prints what it finds and never stops a commit.

## Shared skill registry

- `~/.agents/skills/` is the skill registry that all agents share. A real directory owns a skill, and a symlink only exposes it. Never copy a symlinked skill into a real directory, and never replace a real directory that another owner keeps there.
- `~/.config/home-manager/common/agent-skills.nix` links each top-level skill of `~/.claude/skills` into the registry, except its `claudeOnly` list (`gemini`). A new, renamed, or deleted skill reaches FreeHand and agy at the next `home-manager switch`, which sees only files that git tracks.
- `~/.gitignore` ignores `~/.agents/skills/*`. If you add a real directory there, whitelist it.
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
