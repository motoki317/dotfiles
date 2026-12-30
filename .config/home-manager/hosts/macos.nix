{ config, pkgs, inputs, username, homeDirectory, ... }:

let
  # CLI for agents that noctiluca on WSL starts here over ssh, while their tools stay on the WSL hub.
  # WSL runs the service's own binary instead. Update with ../common/fetch-prebuilt-hashes.sh noctiluca <ver>.
  noctiluca = pkgs.stdenvNoCC.mkDerivation (finalAttrs: {
    pname = "noctiluca";
    version = "0.67.0";
    src = pkgs.fetchurl {
      url = "https://github.com/motoki317/noctiluca/releases/download/v${finalAttrs.version}/noctiluca_darwin_arm64.tar.gz";
      hash = "sha256-tAEv0Eis1tMT/3p7+RKKvQBQApKAdHfaN9R17FoMdZk=";
    };
    sourceRoot = ".";
    installPhase = ''
      runHook preInstall
      install -Dm755 noctiluca $out/bin/noctiluca
      runHook postInstall
    '';
  });
in
{
  home.username = username;
  home.homeDirectory = homeDirectory;
  home.stateVersion = "25.05";

  # tmux clipboard tool consumed by common/tmux.nix
  _module.args.clipboardCommand = "pbcopy";

  home.packages = import ../common/packages.nix { inherit pkgs inputs; } ++ [
    noctiluca
    pkgs.moonlight-qt # the desktop of moto-ws: hosts/nixos/remote.nix
  ];

  # For commands over ssh, which read no ~/.zshrc: Claude Code and FreeHand install themselves here.
  home.sessionPath = [ "$HOME/.local/bin" ];

  home.file = {
    # Not needed with Docker Desktop
    # ".docker/cli-plugins/docker-buildx".source = "${pkgs.docker-buildx}/bin/docker-buildx";
    # ".docker/cli-plugins/docker-compose".source = "${pkgs.docker-compose}/bin/docker-compose";
  };
  # Let Home Manager install and manage itself.
  programs.home-manager.enable = true;

  programs.zsh = {
    enable = true;
    initContent = ''
      # Re-add Homebrew to PATH. home-manager owns the zsh dotfiles, dropping the
      # `brew shellenv` line the Homebrew installer wrote to ~/.zprofile on Apple
      # Silicon. It lives in initContent (~/.zshrc), NOT profileExtra (~/.zprofile),
      # because tmux here runs non-login shells (common/tmux.nix: default-command
      # $SHELL) that never source ~/.zprofile; ~/.zshrc is sourced by every
      # interactive shell. Prefix is fixed at /opt/homebrew on Apple Silicon.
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
