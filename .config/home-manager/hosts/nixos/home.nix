{ config, pkgs, inputs, ... }:
{
  imports = [ ./noctiluca.nix ];

  home.stateVersion = "26.11";
  home.packages = import ../../common/packages.nix { inherit pkgs inputs; };

  xdg.userDirs = {
    enable = true;
    createDirectories = true;
    projects = "${config.home.homeDirectory}/projects";
  };

  # The client writes this file itself when an account is added, but with the store path of its
  # unwrapped binary, which stays at the old version and which a garbage collection deletes. It
  # leaves a file alone that it cannot write.
  xdg.configFile."autostart/OpenCloud.desktop".text = ''
    [Desktop Entry]
    Type=Application
    Name=OpenCloud
    Exec=opencloud
  '';

  # tmux clipboard tool consumed by common/tmux.nix
  _module.args.clipboardCommand = "${pkgs.wl-clipboard}/bin/wl-copy";
  programs.tmux.shell = "${config.home.profileDirectory}/bin/bash";
}
