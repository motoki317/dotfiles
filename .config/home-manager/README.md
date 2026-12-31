# home-manager

The [home-manager](https://github.com/nix-community/home-manager) flake for toki's machines. All hosts share `hosts/common.nix`.

| Host | Files | Apply |
|---|---|---|
| `toki` (macOS) | `hosts/macos.nix` | `home-manager switch --flake ~/.config/home-manager#toki` |
| `moto-ws` (NixOS, the whole system) | `hosts/nixos/` | `sudo nixos-rebuild switch --flake ~/.config/home-manager#moto-ws` |

- On `moto-ws`, the desktops are niri (default) and Plasma, and the login screen offers both. `hosts/nixos/plasma.nix` holds everything that belongs to Plasma. The settings of niri and its bar are plain files that apply when you save them: `~/.config/niri/config.kdl` and `~/.config/noctalia/config.toml`.
- `hosts/nixos/install.sh` installs `moto-ws` from WSL on an empty disk. Delete it and `installer.nix` when the PC no longer has Windows.
- nix-darwin lives separately in `/etc/nix-darwin` as `darwinConfigurations."toki"`, and the open-source DetSys installer installs Nix. nix-darwin owns `/etc/zsh*`, Nix itself, and the Linux builder, and it takes only its ssh server from this repo: `hosts/macos-sshd.nix`. After a change there: `nix flake update dotfiles --flake /etc/nix-darwin`, then `sudo darwin-rebuild switch --flake /etc/nix-darwin#toki` on the Mac. To go back to a system without it, also run `sudo launchctl enable system/com.openssh.sshd` and `sudo launchctl bootstrap system /System/Library/LaunchDaemons/ssh.plist`: Apple's server stays off otherwise.

## Which files home-manager owns

home-manager writes these files as read-only symlinks into the Nix store, so edit the host file or `common.nix` instead of the files:
- `~/.bashrc`, `~/.bash_profile`, and `~/.profile` on all hosts.
- `~/.zshenv`, `~/.zprofile`, and `~/.zshrc` on macOS.

For settings you do not want in the flake, the shells source these files if they exist:
- `~/.profile.common`: from bash `bashrcExtra` on all hosts, and from zsh `initContent` on macOS.
- `~/.bashrc.local` on all hosts, and `~/.zshenv.local` on macOS, which `~/.zshrc` sources despite its name.

## Putting a command on PATH on macOS

Put anything that interactive shells need on `PATH` in `programs.zsh.initContent` (`~/.zshrc`), not in `profileExtra` (`~/.zprofile`). tmux starts non-login shells (`default-command $SHELL` in `common/tmux.nix`), and non-login shells never source `~/.zprofile`. The non-login shells are intentional: macOS `/etc/zprofile` runs `path_helper`, which reorders `PATH` so that system binaries shadow Nix binaries.

Homebrew follows this rule: `macos.nix` runs `eval "$(/opt/homebrew/bin/brew shellenv)"` in `initContent`. Keep macOS-only settings in `macos.nix`, not in `common.nix`.

## GUI apps on macOS

Install them with `brew install --cask <name>`, which puts them in `/Applications`. Home Manager links its apps only in `~/Applications/Home Manager Apps`, where they are hard to find.

## Known problems

### A flake input breaks `home-manager switch` on macOS (nixpkgs 26.11 and later)

To install a tool that nixpkgs lacks, use its prebuilt release binary, not its build-from-source flake: add it to `common/prebuilt.json`. This works on all hosts.

The reason: `nixos-unstable` dropped `x86_64-darwin` at 26.11, and evaluating `pkgs` for that platform now throws. This flake tracks `nixos-unstable`, so any input whose evaluation instantiates `x86_64-darwin` breaks the switch on `aarch64-darwin`, even though no host targets `x86_64-darwin`. Flakes built on `flake-parts` are the usual cause: they enumerate every system in their `systems` input and can evaluate per-system outputs such as `formatter` or `checks` whatever attribute you request. `yusukebe/ax` hits this through its `bun2nix` input, which lists `x86_64-darwin`.
