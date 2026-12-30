# The noctiluca agent (https://github.com/motoki317/noctiluca) and the poller that sends it new mail.
# Its binary, config and secrets are not here: the agent upgrades itself in ~/.local/bin.
{ pkgs, ... }:
{
  imports = [ ../../common/gog.nix ];
  # Its scripts use them.
  home.packages = with pkgs; [ file lsof python3 ];

  systemd.user.services.noctiluca = {
    Unit = {
      Description = "noctiluca agent";
      # The database moves with the agent between hosts, and two running agents would share one Slack app.
      ConditionPathExists = "%h/.local/state/noctiluca/noctiluca.db";
      Wants = [ "gmail-poll@work.timer" "gmail-poll@personal.timer" ];
    };
    Service = {
      ExecStart = "%h/.local/bin/noctiluca run --config %h/.config/noctiluca/config.yaml";
      Environment = [ "PATH=%h/.local/bin:/run/wrappers/bin:%h/.nix-profile/bin:/run/current-system/sw/bin" ];
      EnvironmentFile = "-%h/.config/noctiluca/environment";
      Restart = "on-failure";
      RestartSec = 5;
    };
    Install.WantedBy = [ "default.target" ];
  };

  systemd.user.services."gmail-poll@" = {
    Unit.Description = "Post new Gmail of account %i to noctiluca";
    Service = {
      Type = "oneshot";
      ExecStart = "%h/.local/state/noctiluca/work/scratch/bin/gmail-poll.sh %i";
      Environment = [ "PATH=%h/.nix-profile/bin:/run/current-system/sw/bin" ];
      EnvironmentFile = "%h/.secrets/gmail-poll/env";
      StateDirectory = "gmail-poll";
      # oneshot units have no start timeout by default; a hung request would stop the timer.
      TimeoutStartSec = "5min";
    };
  };
  systemd.user.timers."gmail-poll@" = {
    Unit = {
      Description = "Poll Gmail of account %i every 30 seconds";
      BindsTo = [ "noctiluca.service" ];
      After = [ "noctiluca.service" ];
      # Timers start before the services by default. After= then makes a cycle, which systemd breaks by
      # not stopping the agent at shutdown.
      DefaultDependencies = false;
    };
    Timer = {
      OnCalendar = "*:*:0/30";
      AccuracySec = "1s";
    };
  };
}
