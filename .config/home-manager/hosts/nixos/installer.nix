# The script that installs this system from WSL. Its closure holds the built system.
{ config, pkgs, username, ... }:
{
  system.build.installer = pkgs.writeShellApplication {
    name = "install-moto-ws";
    runtimeInputs = with pkgs; [
      diffutils
      git
      gptfdisk
      mkpasswd
      nix
      nixos-enter
      nixos-install
      util-linux
    ];
    runtimeEnv = {
      user = username;
      system = config.system.build.toplevel;
      format_mount = "${config.system.build.formatMount}/bin/disko-format-mount";
      root = config.disko.rootMountPoint;
      target = config.disko.devices.disk.main.device;
    };
    excludeShellChecks = [ "SC2154" ]; # runtimeEnv sets these variables
    text = builtins.readFile ./install.sh;
  };
}
