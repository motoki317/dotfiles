# home-manager

Standalone [home-manager](https://github.com/nix-community/home-manager) flake for toki's machines — deliberately **not** integrated into nix-darwin.

- Hosts: `toki` (macOS, `hosts/macos.nix` + `hosts/common.nix`) and `moto` (WSL, `hosts/wsl.nix`).
- Apply: `home-manager switch --flake ~/.config/home-manager#<host>`.
- nix-darwin lives separately at `/etc/nix-darwin` (config attr `darwinConfigurations."toki"`; Nix via the open-source DetSys installer): it owns `/etc/zsh*`, Nix itself, and the Linux builder, and does not reference home-manager.

## Ownership

- home-manager manages `~/.bashrc`, `~/.bash_profile`, and `~/.profile` on both hosts, plus `~/.zshenv`, `~/.zprofile`, and `~/.zshrc` on macOS, as read-only nix-store symlinks. Edit the host file or `common.nix` instead.
- Non-declarative escape hatches: `~/.profile.common` (sourced from bash `bashrcExtra` on both hosts and zsh `initContent` on macOS), plus optional `~/.bashrc.local` (both hosts) and `~/.zshenv.local` (macOS).

## PATH mechanics (macOS)

Homebrew (`/opt/homebrew`, Apple Silicon) enters `PATH` via `programs.zsh.initContent` (`eval "$(/opt/homebrew/bin/brew shellenv)"` in `macos.nix`). It must live in `initContent` (`~/.zshrc`), **not** `profileExtra` (`~/.zprofile`), because tmux runs non-login shells (`common/tmux.nix`: `default-command $SHELL`) that never source `~/.zprofile`. Non-login shells are intentional — macOS `/etc/zprofile` runs `path_helper`, which reorders `PATH` and shadows nix binaries. Put anything needed on interactive `PATH` in `initContent`, and keep macOS-only settings in `macos.nix` rather than `common.nix`.

## Gotchas

### nixpkgs ≥ 26.11 dropped x86_64-darwin

`nixos-unstable` at 26.11 dropped `x86_64-darwin`: evaluating `pkgs` for that platform throws. Because this flake tracks `nixos-unstable`, any flake input whose transitive evaluation instantiates `x86_64-darwin` breaks `home-manager switch` on `aarch64-darwin`, even though no host targets `x86_64-darwin`. `flake-parts` flakes are the usual trap because they enumerate every system in their `systems` input and can strictly evaluate per-system outputs (`formatter`/`checks`) regardless of which attribute is requested (seen with `modem-dev/hunk`, whose `bun2nix` input lists `x86_64-darwin`).

**Rule:** for tools not in nixpkgs, install prebuilt release binaries instead of consuming a build-from-source flake — follow the `ax`/`hunk` pattern in `common/packages.nix` (`fetchurl` per `pkgs.system`, `stdenvNoCC.mkDerivation`). This works on both hosts and avoids `flake-parts` evaluation.

### Apple M4: nix-darwin's `nix.linux-builder` (qemu) crash-loops

On Apple Silicon M4 (confirmed on M4 Max / `Mac16,6`), `nix.linux-builder.enable` fails: the qemu darwin-builder VM aborts at vCPU init with `hvf_arch_init_vcpu: assertion failed (HV_SYS_REG_SMCR_EL1 == …)`, a qemu/Hypervisor.framework mismatch on M4 SME registers (`SMCR_EL1`, qemu 11.0.1, where `accel=hvf:tcg` aborts instead of falling back). The launchd daemon `org.nixos.linux-builder` then crash-loops (`last exit code = 134`, SIGABRT). The nixpkgs `darwin-builder` (qemu, ssh `localhost:31022`) hits the same bug.

**Fix:** use an Apple Virtualization.framework (`vfkit`/`vz`) builder, which handles M4 SME natively — for example `virby-nix-darwin` (`github:quinneden/virby-nix-darwin`, turnkey vfkit module with on-demand + Rosetta) or a Lima/vz builder wired into `nix.buildMachines`.

To diagnose a dead builder, run `sudo launchctl print system/org.nixos.linux-builder` (check `last exit code` and `runs`), then run the start script in the foreground to capture qemu's stderr.
