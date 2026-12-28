# dotfiles

## Bootstrap

You need `nix` installed.

1. Clone this repository into your home directory.
2. Set up home-manager:

   ```shell
   nix run home-manager/master -- init --switch
   ```

   Later, run `home-manager switch` to update packages.
3. Install FreeHand, which then updates itself:

   ```shell
   curl -LsSf https://raw.githubusercontent.com/microsoft/FreeHand/main/install.sh | sh
   ```

   On Ubuntu, first run `sudo apt install git`: FreeHand's updater looks for git only in `/usr/bin` and `/bin`, not in the Nix profile.
4. Open a new shell so that it loads the aliases, and launch Neovim with `n`.

## ClickUp, Sentry, and Slite for coding agents

Agents reach ClickUp, Sentry, and Slite only through the noctiluca CLI, in sessions that noctiluca starts (`.claude/skills/noctiluca/SKILL.md`). An agent that you start by hand cannot reach these services.

noctiluca logs in to each service once for all agents. So do not register these services as MCP servers in Claude Code, FreeHand, or agy, and do not connect them as claude.ai connectors either: Claude Code loads every connected connector into each session.
