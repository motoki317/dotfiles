# dotfiles

## Bootstrap

You need `nix` installed.

1. Clone this repository into your home directory.
2. Build this host with its command from [`.config/home-manager/README.md`](.config/home-manager/README.md). On macOS, run it the first time as `nix run home-manager/master -- switch …`.
3. Install FreeHand, which then updates itself:

   ```shell
   curl -LsSf https://raw.githubusercontent.com/microsoft/FreeHand/main/install.sh | sh
   ```
4. Open a new shell so that it loads the aliases, and launch Neovim with `n`.

## ClickUp, Sentry, and Slite for coding agents

Agents reach ClickUp, Sentry, and Slite only through the noctiluca CLI, in sessions that noctiluca starts (`.claude/skills/noctiluca/SKILL.md`). An agent that you start by hand cannot reach these services.

noctiluca logs in to each service once for all agents. So do not register these services as MCP servers in Claude Code, FreeHand, or agy, and do not connect them as claude.ai connectors either: Claude Code loads every connected connector into each session.
