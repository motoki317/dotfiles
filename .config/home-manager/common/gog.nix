# Gmail and Calendar CLI (https://github.com/openclaw/gogcli) for the agent.
{ pkgs, ... }:
{
  home.packages = [
    # Its file keyring takes the password only from the environment, and the agent's shells and
    # systemd timers do not source shell rc files, so the wrapper loads it from a private file.
    (pkgs.writeShellScriptBin "gog" ''
      if [ -r "$HOME/.secrets/gog/env" ]; then
        set -a
        . "$HOME/.secrets/gog/env"
        set +a
      fi
      exec ${pkgs.gogcli}/bin/gog "$@"
    '')
  ];
}
