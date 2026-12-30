# VRChat's main thread limits its frame rate, and builds on the same P-cores slow it down. So while
# VRChat runs, background work stays on the E-cores. VRChat itself needs no limit: the scheduler then
# keeps its main thread on the P-cores (measured).
let
  # With the leading "-", a failure in one does not leave the other limited.
  background = cpus: [
    "-/run/current-system/sw/bin/systemctl --user set-property --runtime noctiluca.service AllowedCPUs=${cpus}"
    "-/run/wrappers/bin/sudo /run/current-system/sw/bin/systemctl set-property --runtime nix-daemon.service AllowedCPUs=${cpus}"
  ];
in
{
  # Lets the user's units set AllowedCPUs.
  systemd.services."user@".serviceConfig.Delegate = "cpuset";

  # Steam starts VRChat in app-steam-app438100-<pid>.scope.
  systemd.user.units."app-steam-app438100-.scope" = {
    overrideStrategy = "asDropin";
    text = ''
      [Unit]
      Wants=background-on-e-cores.service
    '';
  };
  systemd.user.services.background-on-e-cores = {
    unitConfig.StopWhenUnneeded = true;
    serviceConfig = {
      Type = "oneshot";
      RemainAfterExit = true;
      ExecStart = background "16-23";
      ExecStop = background "";
    };
  };
}
