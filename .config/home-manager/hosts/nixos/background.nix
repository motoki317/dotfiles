# The background work of the agent and Nix may fill 20 of the 24 threads, and gives way on them. Without this, the whole
# desktop froze at 100 % CPU. The four E-cores that stay free are for the desktop, VRChat and the rest.
{ username, ... }:
let
  service = {
    CPUAffinity = "0-19";
    CPUWeight = 20; # the default is 100
  };
in
{
  systemd.services.nix-daemon.serviceConfig = service;
  home-manager.users.${username}.systemd.user.services.noctiluca.Service = service;
}
