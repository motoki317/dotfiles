# scripts

Small Go helpers, one module per directory. Home Manager builds each one and puts it on `PATH` (see the `goBin` helper in [`../common/packages.nix`](../common/packages.nix)).

| Directory            | Binary              | Used by                                                                                                                   |
| -------------------- | ------------------- | ------------------------------------------------------------------------------------------------------------------------- |
| `claude-statusline/` | `claude-statusline` | The Claude Code status line (`~/.claude/settings.json`). With `--usage`, it prints fresh usage as JSON for scripts.       |
| `rule-check/`        | `rule-check`        | The pre-commit hook in `.claude/scripts/git-hooks`. It warns about broken skill names, paths, and commit hashes in the agent rules and skills. |

## Editing these

`home-manager switch` compiles these binaries, so saving a file changes nothing until you switch:

```sh
cd claude-statusline && go test ./...                        # the same tests the build runs
home-manager switch --flake ~/.config/home-manager#<host>   # <host>: toki (macOS) or moto (WSL)
```

`buildGoModule` runs each module's tests during the build, so a failing test fails the switch. Each host builds its own binaries: switch on every machine you use.
