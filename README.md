# dotfiles

## Bootstrap

Prerequisites:
- `nix` installed

1. Clone this repository into your home directory.
2. Set up home-manager:

```shell
nix run home-manager/master -- init --switch
```

Run `home-manager switch` for subsequent package updates.

3. Once shell aliases are loaded, launch Neovim with `n`.

## ClickUp, Sentry, and Slite for coding agents

Agents reach ClickUp, Sentry, and Slite only through the noctiluca CLI in sessions that noctiluca starts (`.claude/skills/noctiluca/SKILL.md`). An agent that you start by hand cannot reach these services.

Because noctiluca logs in to each service once for all agents, do not register these services as MCP servers in Claude Code, FreeHand, or agy. For the same reason, do not connect claude.ai connectors: Claude Code loads every connected one into each session.
