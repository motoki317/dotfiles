{ config, pkgs, inputs, username, homeDirectory, ... }:

{
  home.username = username;
  home.homeDirectory = homeDirectory;
  home.stateVersion = "25.05";

  # tmux clipboard tool consumed by common/tmux.nix
  _module.args.clipboardCommand = "pbcopy";

  home.packages = import ../common/packages.nix { inherit pkgs inputs; } ++ [
    # For agents that noctiluca on moto-ws starts here over ssh. moto-ws runs the service's own binary.
    (import ../common/prebuilt.nix { inherit pkgs; } "noctiluca")
    (import ../common/openssh.nix pkgs) # Apple's has no ML-DSA keys
  ];

  # For commands over ssh, which read no ~/.zshrc: Claude Code and FreeHand install themselves here.
  home.sessionPath = [ "$HOME/.local/bin" ];

  # Let Home Manager install and manage itself.
  programs.home-manager.enable = true;

  programs.zsh = {
    enable = true;
    initContent = ''
      # Why here: ../README.md, "Putting a command on PATH on macOS"
      eval "$(/opt/homebrew/bin/brew shellenv)"

      # Load common
      if [ -f ~/.profile.common ]; then
        . ~/.profile.common
      fi

      # Load local
      if [ -f ~/.zshenv.local ]; then
        . ~/.zshenv.local
      fi
    '';
  };
  programs.tmux.shell = "${config.home.profileDirectory}/bin/zsh";
}
