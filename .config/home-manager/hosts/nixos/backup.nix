# A nightly copy of /home on the hard disk /mnt/d, not encrypted.
#
# Restore as root, so that the files keep their owners:
#   borg-job-home list
#   mkdir /home/restore && cd /home/restore
#   borg-job-home extract --numeric-ids --progress ::<archive> moto/Documents   # without a path: everything
# From the installer, after nixos-install:
#   mount --mkdir -o ro LABEL=data /mnt/nixos/mnt/d
#   nixos-enter --root /mnt/nixos -c "cd /home && borg-job-home --bypass-lock extract --numeric-ids ::<archive>"
#
# A new disk needs once: mkdir -p -m 700 /mnt/d/backups/moto-ws && borg-job-home init --encryption none
{ config, lib, pkgs, username, ... }:
let
  repo = "/mnt/d/backups/moto-ws";
  unit = "borgbackup-job-home";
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

    startAt = "05:30";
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
      quota=$(printf '%s\n' "$MAX_GB" $((used + MAX_ADD_GB)) $((used + free - MIN_FREE_GB)) | sort -n | head -1)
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
      # prune would count them, and could keep one instead of a good archive of the same day.
      borg delete --glob-archives '*.failed'
    '';
    prune.keep = {
      daily = 7;
      weekly = 4;
      monthly = 6;
    };
    # The check reads the whole repo, which is slow on a hard disk. Its faster forms miss lost data.
    postPrune = ''
      if [ -z "$(find "$STATE_DIRECTORY" -name last-check -mtime -7)" ]; then
        borg check
        touch "$STATE_DIRECTORY/last-check"
      fi
      touch "$STATE_DIRECTORY/last-success"
    '';
  };

  systemd.services.${unit} = {
    onFailure = [ "backup-failed.service" ];
    restartIfChanged = false;
    path = [ pkgs.jq ];
    environment = {
      MAX_GB = "500";
      MAX_ADD_GB = "100";
      MIN_FREE_GB = "300";
    };
    serviceConfig = {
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
      ExecStopPost = "+${pkgs.writeShellScript "drop-snapshot-home" dropSnapshot}";
    };
  };

  # Tells the noctiluca agent, which writes to the user, and the desktop, in case the agent is down.
  # The agent also looks at the age of last-success, in case this job never starts.
  systemd.services.backup-failed = {
    path = [ pkgs.curl pkgs.libnotify ];
    environment.DBUS_SESSION_BUS_ADDRESS = "unix:path=/run/user/${toString config.users.users.${username}.uid}/bus";
    serviceConfig = {
      Type = "oneshot";
      User = username;
    };
    script = ''
      timeout 10 notify-send --urgency=critical "The backup of /home failed" "journalctl -u ${unit}" || true
      curl -fsS --max-time 30 --retry 20 --retry-delay 30 --retry-all-errors \
        -H @<(printf 'Authorization: Bearer %s' "$(cat ~/.config/noctiluca/events-token)") \
        -H "Idempotency-Key: $INVOCATION_ID" \
        --data "The backup of /home stopped or failed. Read journalctl -u ${unit} and tell the user why." \
        http://127.0.0.1:8790/events/backup
    '';
  };
}
