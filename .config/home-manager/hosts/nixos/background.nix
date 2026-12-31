# The background work of the agent and Nix may fill 20 of the 24 threads, and gives way on them. Without this, the whole
# desktop froze at 100 % CPU. The four E-cores that stay free are for the desktop, VRChat and the rest.
{ pkgs, username, ... }:
let
  service = {
    CPUAffinity = "0-19";
    CPUWeight = 20; # the default is 100
  };
in
{
  systemd.services.nix-daemon.serviceConfig = service;
  home-manager.users.${username}.systemd.user.services = {
    noctiluca.Service = service;
    # At 100 % the desktop in WayVR froze.
    gpu-limit = {
      Unit.Description = "Keep the agent's work on the graphics card at 80 %";
      Service = {
        Environment = "PATH=/run/current-system/sw/bin";
        ExecStart = "${pkgs.python3}/bin/python3 -I ${./gpu-limit.py}";
        Restart = "always";
        RestartSec = 10;
      };
      Install.WantedBy = [ "default.target" ];
    };
  };
}
