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

## MCP servers for coding agents

Claude Code, FreeHand, and agy must each log in separately to the remote MCP servers that noctiluca uses: ClickUp, Sentry, and Slite. Do not copy tokens between these clients, because a client that refreshes a shared token can sign the others out.

- agy reads `.gemini/config/mcp_config.json`. Run `/mcp` in `agy` to log in.
- Claude Code gets Slite from the claude.ai connector. Add ClickUp and Sentry:

  ```shell
  claude mcp add -s user -t http clickup https://mcp.clickup.com/mcp
  claude mcp add -s user -t http sentry https://mcp.sentry.dev/mcp
  ```

  Then log in to each server with `claude mcp login <name>`.
- FreeHand cannot log in to an MCP server, so it connects to each server through `mcp-remote`. Add each server from `.gemini/config/mcp_config.json`, then log in once per URL:

  ```shell
  freehand mcp add --persistent <name> -- npx -y mcp-remote@0.17.4 <url>
  npx -y -p mcp-remote@0.17.4 mcp-remote-client <url>
  ```

  Until you log in for a URL, calling that server opens a login page in the browser.
