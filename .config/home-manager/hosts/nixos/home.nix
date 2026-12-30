{ config, pkgs, inputs, ... }:
{
  home.stateVersion = "26.11";
  home.packages = import ../../common/packages.nix { inherit pkgs inputs; };

  xdg.userDirs = {
    enable = true;
    createDirectories = true;
  };

  # tmux clipboard tool consumed by common/tmux.nix
  _module.args.clipboardCommand = "${pkgs.wl-clipboard}/bin/wl-copy";
  programs.tmux.shell = "${config.home.profileDirectory}/bin/bash";
}
