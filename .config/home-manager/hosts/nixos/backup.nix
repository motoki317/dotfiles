# Every week, borg backs up /home to the hard disk /mnt/d, and then rsync copies the data that is only
# on the hard disk to the SSD /mnt/ssd. Neither is encrypted.
#
# How to restore, and how to prepare a new disk: recovery.md.
{ config, lib, pkgs, username, ... }:
let
  repo = "/mnt/d/backups/moto-ws";
  unit = "borgbackup-job-home";
  copyUnit = "hdd-copy";
  # The same cores as all background work (background.nix).
  inherit (config.systemd.services.nix-daemon.serviceConfig) CPUAffinity;
  snapshot = "/home/.backup";
  inHome = path: "sh:${lib.removePrefix "/" snapshot}/${username}/${path}";
  # The path of the snapshot stays the same, so that borg skips the files that did not change.
  dropSnapshot = "if [ -e ${snapshot} ]; then ${pkgs.btrfs-progs}/bin/btrfs subvolume delete ${snapshot}; fi";
in
{
  services.borgbackup.jobs.home = {
    inherit repo;
    removableDevice = true; # without it, tmpfiles creates the repo's folder also where the disk is missing
    doInit = false; # a lost repo must be noticed, not replaced by an empty one
    encryption.mode = "none";
    # Lets a new installation, whose cache does not know the repo, use it without a question.
    environment.BORG_UNKNOWN_UNENCRYPTED_REPO_ACCESS_IS_OK = "yes";
    compression = "auto,zstd";

    # In the middle of the week, a run that is late because the PC was off still counts for its own week.
    startAt = "Thu 05:30";
    persistentTimer = true;

    paths = [ "${snapshot}/./${username}" ]; # the archive starts at the "./"
    extraCreateArgs = [ "--stats" "--exclude-caches" ];
    # Only what can be downloaded or built again.
    exclude =
      map inHome [
        ".codex/packages"
        ".config/google-chrome/*/Service Worker/CacheStorage"
        ".config/unity3d/cache"
        ".freehand/trace"
        ".local/share/Steam/appcache"
        ".local/share/Steam/package"
        ".local/share/Steam/steamrt*"
        ".local/share/Steam/ubuntu12_*"
        ".local/share/Steam/steamapps/downloading"
        ".local/share/Steam/steamapps/shadercache"
        ".local/share/Steam/steamapps/temp"
        ".local/share/Steam/steamapps/compatdata/438100/**/*Cache-WindowsPlayer"
        ".local/share/Trash"
        ".local/share/claude/versions"
        ".local/share/nvim/lazy"
        ".local/share/nvim/mason"
        ".local/share/unity3d/cache"
        ".local/share/uv/python"
        ".npm"
        "Unity/Hub/Editor"
        "go/pkg"
        "unity/*/Library"
        "unity/*/Temp"
      ]
      ++ [
        "sh:**/.cache"
        "sh:**/.venv"
        "sh:**/node_modules"
      ];
    # These games write their saves beside the program. The first pattern that matches decides.
    patterns =
      let
        games = ".local/share/Steam/steamapps/common";
      in
      map (path: "+ ${inHome "${games}/${path}"}") [
        "Kerbal Space Program/Missions"
        "Kerbal Space Program/Ships"
        "Kerbal Space Program/saves"
        "Kerbal Space Program/settings.cfg"
        "Risk of Rain 2/Risk of Rain 2_Data/Config"
        "Risk of Rain 2/Risk of Rain 2_Data/RunReports"
        "SlayTheSpire/betaPreferences"
        "SlayTheSpire/preferences"
        "SlayTheSpire/runs"
        "SlayTheSpire/saves"
        "イカスミポーション/*.sav"
      ]
      ++ [ "- ${inHome games}" ];

    # borg stops when it reaches its quota, so one number enforces all limits.
    preHook = ''
      set -o pipefail
      trap 'exit 0' INT # "systemctl stop" is no failure; a timeout still is one for systemd
      borg compact # deletes what a stopped run has left
      used=$(du -sB1GB "$BORG_REPO" | cut -f1)
      free=$(df -B1GB --output=avail "$BORG_REPO" | tail -1)
      max_add=$MAX_ADD_GB
      if [ -z "$(borg list --short --last 1)" ]; then max_add=$MAX_GB; fi # the first backup is large
      quota=$(printf '%s\n' "$MAX_GB" $((used + max_add)) $((used + free - MIN_FREE_GB)) | sort -n | head -1)
      echo "The backup uses $used GB and may grow to $quota GB; $free GB are free."
      if ((quota <= used)); then exit 1; fi
      borg config "$BORG_REPO" storage_quota "''${quota}G"
    '';
    postCreate = ''
      # A mistake in the paths or the excludes would leave a small archive without an error.
      if ! borg info --json "::$archiveName" | jq -e '.archives[0].stats | .nfiles >= 200000 and .original_size >= 100e9'; then
        borg rename "::$archiveName" "$archiveName.failed"
        exit 1
      fi
      # prune would count them, and could keep one instead of a good archive of the same week.
      borg delete --glob-archives '*.failed'
    '';
    prune.keep = {
      weekly = 4;
      monthly = 6;
    };
    # The check reads the whole repo, so it runs only every four weeks. Its faster forms miss lost data.
    postPrune = ''
      if [ -z "$(find "$STATE_DIRECTORY" -name last-check -mtime -27)" ]; then
        borg check
        touch "$STATE_DIRECTORY/last-check"
      fi
      touch "$STATE_DIRECTORY/last-success"
    '';
  };

  systemd.services.${unit} = {
    onFailure = [ "backup-failed@%N.service" ];
    restartIfChanged = false;
    path = [ pkgs.jq ];
    environment = {
      MAX_GB = "500";
      MAX_ADD_GB = "100";
      MIN_FREE_GB = "300";
    };
    serviceConfig = {
      inherit CPUAffinity;
      Type = "oneshot"; # so that TimeoutStartSec limits the whole run
      TimeoutStartSec = "4h";
      StateDirectory = unit;
      KillSignal = "SIGINT"; # borg then writes a checkpoint, from which the next run goes on
      # The "+" takes these out of the sandbox of the job, which cannot write to /home.
      ExecStartPre = "+${pkgs.writeShellScript "snapshot-home" ''
        set -e
        ${pkgs.util-linux}/bin/mountpoint /mnt/d
        ${dropSnapshot}
        missing=$(${pkgs.btrfs-progs}/bin/btrfs subvolume list -o /home)
        if [ -n "$missing" ]; then
          echo "A snapshot of /home does not contain these subvolumes: $missing" >&2
          exit 1
        fi
        ${pkgs.btrfs-progs}/bin/btrfs subvolume snapshot -r /home ${snapshot}
      ''}";
      # Not onSuccess, which would also start the copy after a "systemctl stop".
      ExecStartPost = "${config.systemd.package}/bin/systemctl start --no-block ${copyUnit}.service";
      ExecStopPost = "+${pkgs.writeShellScript "drop-snapshot-home" dropSnapshot}";
    };
  };

  systemd.services.${copyUnit} = {
    description = "Copy the hard disk to the SSD";
    onFailure = [ "backup-failed@%N.service" ];
    after = [ "${unit}.service" ]; # so that the copy waits for the end of a running backup
    restartIfChanged = false;
    path = [ pkgs.rsync pkgs.util-linux ];
    environment.MAX_GB = "200";
    serviceConfig = {
      inherit CPUAffinity;
      Type = "oneshot";
      TimeoutStartSec = "4h";
      StateDirectory = copyUnit;
      CPUSchedulingPolicy = "idle";
      IOSchedulingClass = "idle";
    };
    script =
      let
        # The backup of /home is itself a copy, and it holds the repos of the world bundles.
        # A file that goes to the trash counts as deleted.
        excludes = [ "/backups/moto-ws" "/backups/vrc-worlds" "/.Trash-*" ];
        excludeArgs = root: lib.escapeShellArgs (map (path: "--exclude=${root}${path}") excludes);
      in
      ''
        set -o pipefail
        mountpoint /mnt/d
        mountpoint /mnt/ssd
        cd /mnt/ssd/backups/hdd # not created here, because a lost copy must be noticed
        mkdir -p current deleted
        # What was deleted or replaced on the hard disk stays half a year in deleted/<time of the run>.
        find deleted -mindepth 1 -maxdepth 1 -mtime +180 -exec rm -r {} +
        used=$(du -scB1GB ${excludeArgs "/mnt/d"} /mnt/d deleted | tail -1 | cut -f1)
        echo "The copy and its deleted files need $used GB of at most $MAX_GB GB."
        if ((used > MAX_GB)); then exit 1; fi
        rsync -aHAX --numeric-ids --stats ${excludeArgs ""} \
          --delete --backup --backup-dir="$PWD/deleted/$(date +%FT%T)" /mnt/d/ current/
        touch "$STATE_DIRECTORY/last-success"
      '';
  };

  # Tells the noctiluca agent, which writes to the user, and the desktop, in case the agent is down.
  # The agent also looks at the age of last-success, in case a backup never starts.
  systemd.services."backup-failed@" = {
    path = [ pkgs.curl pkgs.libnotify ];
    environment.DBUS_SESSION_BUS_ADDRESS = "unix:path=/run/user/${toString config.users.users.${username}.uid}/bus";
    serviceConfig = {
      Type = "oneshot";
      User = username;
    };
    scriptArgs = "%i";
    script = ''
      timeout 10 notify-send --urgency=critical "A backup failed" "journalctl -u $1" || true
      curl -fsS --max-time 30 --retry 20 --retry-delay 30 --retry-all-errors \
        -H @<(printf 'Authorization: Bearer %s' "$(cat ~/.config/noctiluca/events-token)") \
        -H "Idempotency-Key: $INVOCATION_ID" \
        --data "The backup $1 stopped or failed. Read journalctl -u $1 and tell the user why." \
        http://127.0.0.1:8790/events/backup
    '';
  };
}
