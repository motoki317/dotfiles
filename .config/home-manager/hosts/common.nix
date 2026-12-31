{ config, pkgs, lib, username, homeDirectory, inputs, ... }:
{
  nixpkgs.config.allowUnfreePredicate = pkg: builtins.elem (lib.getName pkg) [
    "1password-cli"
    "ngrok"
  ];

  imports = [
    ../common/tmux.nix
    ../common/agent-skills.nix
  ];

  programs.starship = {
    enable = true;
    settings = {
      gcloud.disabled = true;
      directory = {
        truncation_length = 0;
      };
      git_status = {
        modified = "~";
      };
    };
  };

  programs.fzf = {
    enable = true;
  };

  programs.zoxide = {
    enable = true;
    enableZshIntegration = true;
    enableBashIntegration = true;
  };

  programs.direnv = {
    enable = true;
    enableZshIntegration = true;
    enableBashIntegration = true;
    nix-direnv.enable = true;
    silent = true;
  };

  home.packages = [ (import ../common/gh.nix { inherit pkgs lib; }) ];

  # People read the screenshots that agents take, and dark-theme ones are hard to read.
  home.file.".agent-browser/config.json".text = builtins.toJSON { colorScheme = "light"; };

  programs.bash = {
    enable = true;
    # Load for both non-interactive and login shells
    bashrcExtra = ''
      # Load common
      if [ -f ~/.profile.common ]; then
        . ~/.profile.common
      fi

      # Load local
      if [ -f ~/.bashrc.local ]; then
        . ~/.bashrc.local
      fi
    '';
    historyControl = [ "ignoreboth" ];
    shellAliases = {
      ll = "ls -alF";
      la = "ls -A";
      l = "ls -CF";
    };
    initExtra = ''
      # ha - git worktree manager (sourced as shell functions)
      source ${inputs.ha}/ha.sh
    '';
  };

  # Without this, Claude Code runs its commands in $SHELL (zsh on macOS, a
  # system bash on NixOS); this gives every host the same nix bash.
  # Session variables load once per login and live on in tmux, so point at the
  # profile, not a store path that an update and GC would remove.
  home.sessionVariables.CLAUDE_CODE_SHELL = "${config.home.profileDirectory}/bin/bash";

  # ha - git worktree manager (sourced as shell functions)
  programs.zsh.initContent = ''
    source ${inputs.ha}/ha.sh
    compdef _ha ha
  '';
}
