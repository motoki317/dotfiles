# Every week, borg backs up /home to the hard disk, and on another day to the 1 TB SSD. Each disk has a
# repo of its own, so that damage in one never reaches the other. Neither is encrypted.
# /mnt/backups/<disk> shows the backups there as one folder per run.
#
# How to restore, and how to prepare a new disk: recovery.md.
{ config, lib, pkgs, utils, username, ... }:
let
  # A run that is late because the PC was off still counts for its own week.
  hdd = backupTo "hdd" { mountPoint = "/mnt/d"; startAt = "Thu 05:30"; };
  ssd = backupTo "ssd" { mountPoint = "/mnt/ssd"; startAt = "Mon 05:30"; };

  # The same cores as all background work (background.nix).
  inherit (config.systemd.services.nix-daemon.serviceConfig) CPUAffinity;
  borg = config.services.borgbackup.package;
  btrfs = "${pkgs.btrfs-progs}/bin/btrfs";
  # Lets a new installation, whose cache does not know the repo, use it without a question.
  environment.BORG_UNKNOWN_UNENCRYPTED_REPO_ACCESS_IS_OK = "yes";
  browseRoot = "/mnt/backups";

  backupTo = name: { mountPoint, startAt }:
    let
      job = "home-${name}";
      unit = "borgbackup-job-${job}";
      repo = "${mountPoint}/backups/moto-ws/repo";
      # A read-only snapshot of the repo after its last good run. An open folder reads this one, so that it
      # can neither lock the repo nor write to it.
      view = "${mountPoint}/backups/moto-ws/view";
      browse = "${browseRoot}/${name}";
      snapshot = "/home/.backup-${name}";
      inHome = path: "sh:${lib.removePrefix "/" snapshot}/${username}/${path}";
      # The path of the snapshot stays the same, so that borg skips the files that did not change.
      dropSnapshot = "if [ -e ${snapshot} ]; then ${btrfs} subvolume delete ${snapshot}; fi";
    in
    {
      services.borgbackup.jobs.${job} = {
        inherit repo startAt environment;
        removableDevice = true; # without it, tmpfiles creates the repo's folder also where the disk is missing
        doInit = false; # a lost repo must be noticed, not replaced by an empty one
        encryption.mode = "none";
        compression = "auto,zstd";
        persistentTimer = true;
        archiveBaseName = null; # the user sees the names as folders
        dateFormat = "+%F_%H-%M";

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
          MIN_FREE_GB = "100";
        };
        serviceConfig = {
          inherit CPUAffinity;
          Type = "oneshot"; # so that TimeoutStartSec limits the whole run
          TimeoutStartSec = "4h";
          StateDirectory = unit;
          KillSignal = "SIGINT"; # borg then writes a checkpoint, from which the next run goes on
          # The "+" takes these out of the sandbox of the job, which can write only to the repo.
          ExecStartPre = "+${pkgs.writeShellScript "snapshot-${job}" ''
        set -e
        ${pkgs.util-linux}/bin/mountpoint ${mountPoint}
        ${dropSnapshot}
        missing=$(${btrfs} subvolume list -o /home)
        # The other job may run at the same time.
        missing=$(${pkgs.gnugrep}/bin/grep -v ' path @home/\.backup-' <<<"$missing" || true)
        if [ -n "$missing" ]; then
          echo "A snapshot of /home does not contain these subvolumes: $missing" >&2
          exit 1
        fi
        ${btrfs} subvolume snapshot -r /home ${snapshot}
      ''}";
          ExecStartPost = "+${pkgs.writeShellScript "publish-${job}" ''
        set -e
        if [ -e ${view} ]; then ${btrfs} subvolume delete ${view}; fi
        ${btrfs} subvolume snapshot -r ${repo} ${view}
        ${config.systemd.package}/bin/systemctl stop ${utils.escapeSystemdPath browse}.mount # the next opening reads the new view
      ''}";
          ExecStopPost = "+${pkgs.writeShellScript "drop-snapshot-${job}" dropSnapshot}";
        };
      };

      systemd.automounts = [{
        where = browse;
        wantedBy = [ "multi-user.target" ];
        automountConfig.TimeoutIdleSec = "30min"; # each opened backup needs 0.4 GB of memory
      }];
      systemd.mounts = [{
        # Not a plain path, for which systemd would wait 90 seconds for a missing disk.
        what = "borg:${view}";
        after = [ "${utils.escapeSystemdPath mountPoint}.mount" ]; # so that a shutdown closes it first
        startLimitIntervalSec = 0; # after five failures, the folder would stay closed even with the disk back
        where = browse;
        type = "borg";
        # A folder that is still open must not stop the change to the new view.
        mountConfig = {
          LazyUnmount = true;
          ForceUnmount = true;
        };
      }];
    };
in
{
  imports = [ hdd ssd ];

  # The files in a backup keep their rights, and only their owner may enter.
  systemd.tmpfiles.settings.backups.${browseRoot}.d = {
    mode = "0700";
    user = username;
  };
  system.fsPackages = [
    (pkgs.writeShellScriptBin "mount.borg" ''
      # Without its own folder, borg would take the repo and its view for one repo that moved.
      export BORG_BASE_DIR=/run/borg-view ${lib.toShellVars environment}
      exec ${borg}/bin/borg --bypass-lock mount -o ro,allow_other "''${1#borg:}" "$2"
    '')
  ];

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
