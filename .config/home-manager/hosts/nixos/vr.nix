{
  config,
  lib,
  pkgs,
  username,
  ...
}:
let
  # The editor takes fonts only from its FHS environment, and of a variable font it finds no regular weight.
  # Without this one, the panel of the VRChat SDK shows boxes for Japanese.
  unityFont = pkgs.noto-fonts-cjk-sans-static;
  unityhub = pkgs.unityhub.override { extraPkgs = _: [ unityFont ]; };

  # ALCOM looks for the Hub only at the paths of other distributions, and it starts the editor itself, which
  # needs the FHS environment of the Hub. Inside that environment, both work. Delete this when nixpkgs starts
  # the editor there (https://github.com/NixOS/nixpkgs/pull/592312) and ALCOM searches PATH for the Hub
  # (https://github.com/vrc-get/vrc-get/issues/1926).
  hubInFhs = pkgs.unityhub.override {
    extraPkgs = _: [
      unityFont
      (pkgs.runCommand "unity-hub" { } ''
        mkdir -p $out/bin
        ln -s ${lib.getExe' unityhub "unityhub"} $out/bin/unity-hub
      '')
    ];
  };
  # Without the override, the editor would close together with what started ALCOM.
  fhsEnv = hubInFhs.fhsEnv.override { dieWithParent = false; };
  alcom = pkgs.symlinkJoin {
    name = "alcom";
    paths = [ pkgs.alcom ];
    nativeBuildInputs = [ pkgs.makeBinaryWrapper ];
    postBuild = ''
      rm $out/bin/ALCOM
      makeWrapper ${lib.getExe fhsEnv} $out/bin/ALCOM --add-flags ${lib.getExe pkgs.alcom}
    '';
  };
in
{
  programs.steam = {
    enable = true;
    extraCompatPackages = [
      pkgs.proton-ge-bin
      # The video players in VRChat worlds need it.
      (pkgs.proton-ge-bin.overrideAttrs (old: rec {
        pname = "proton-rtsp-bin";
        version = "proton-rtsp-11.0-20260609-4";
        toolName = version;
        steamDisplayName = "Proton-RTSP";
        src = pkgs.fetchzip {
          url = "https://github.com/SpookySkeletons/proton-rtsp/releases/download/${version}/${version}.tar.gz";
          hash = "sha256-ENLAPkz6PhqBpGibwjnWJE8NEnUnmoM81IuPQB9Ufoc=";
        };
      }))
    ];
  };

  # WiVRn's virtual devices rank at 1700 (output) and 2700 (microphone). Bluetooth earphones worn under the
  # headset keep the sound, but never become the microphone by themselves: that would switch them to the
  # low sound quality of a call.
  services.pipewire.wireplumber.extraConfig."50-bluetooth-output-first" = {
    "monitor.bluez.rules" = [
      {
        matches = [ { "node.name" = "~bluez_output\\..*"; } ];
        actions.update-props."priority.session" = 1800;
      }
      {
        matches = [ { "node.name" = "~bluez_input\\..*"; } ];
        actions.update-props."priority.session" = 1900;
      }
    ];
  };

  nixpkgs.overlays = [
    (_: prev: {
      wayvr = prev.wayvr.overrideAttrs (old: {
        patches = (old.patches or [ ]) ++ [
          # Ask for supersampling only on WayVR layers, not on games it starts.
          # Drop when https://github.com/wayvr-org/wayvr supports XR_FB_composition_layer_settings.
          ./wayvr-sampling.patch
          # Dim individual windows without making them transparent. Drop when
          # https://github.com/wayvr-org/wayvr has a brightness slider.
          ./wayvr-brightness.patch
          # What the panels below need: a button that moves a panel between the watch and its own place, both
          # remembered after a restart; opacity together with the fade by angle; batteries, "…" and line height
          # in custom panels; their icons on the watch. Upstream takes no code written by an LLM.
          ./wayvr-panels.patch
        ];
      });
    })
  ];

  services.wivrn = {
    enable = true;
    openFirewall = true;
    package =
      (pkgs.wivrn.override {
        cudaSupport = true; # NVENC
        xrizer = pkgs.xrizer.overrideAttrs {
          patches = [
            # Lets the WayVR panel below change VRChat's resolution while it runs. Delete it when WiVRn
            # has Monado's own way: https://gitlab.freedesktop.org/monado/monado/-/merge_requests/2882
            ./xrizer-resolution.patch
            # Games took the tracker on the headset, which only motoc needs, for a body part.
            ./xrizer-head-tracker.patch
          ];
        };
      }).overrideAttrs
        (old: {
          # Pass the requested sample count to the shader until WiVRn integrates it:
          # https://github.com/WiVRn/WiVRn/pull/1033
          patches = (old.patches or [ ]) ++ [ ./wivrn-sampling.patch ];
          monado = old.monado.overrideAttrs (monado: {
            postPatch = monado.postPatch + ''
              # Lets trackers be turned on, and their dongles be plugged in, after the headset has connected. Delete
              # it when WiVRn's Monado adds them by itself: https://gitlab.freedesktop.org/monado/monado/-/work_items/617
              patch -p1 < ${./monado-known-trackers.patch}
              patch -p1 < ${./monado-frame-stats.patch}
              # Supersample overlays, leaving projection layers alone. Drop when WiVRn ships
              # https://gitlab.freedesktop.org/monado/monado/-/merge_requests/2992
              patch -p1 < ${./monado-sampling.patch}
            '';
          });
        });
    steam = {
      importOXRRuntimes = true;
      # What the headset starts gets this Steam. The default one lacks the Proton builds above.
      package = config.programs.steam.package;
    };
    # The driver of SteamVR for the trackers. It is not in the file below, because the settings page
    # of WiVRn's dashboard would switch it off there when it saves something else.
    monadoEnvironment.WIVRN_USE_STEAMVR_LH = "1";
  };
  # Without it, Proton-RTSP falls back to fsync, where VRChat crashes after some minutes:
  # https://github.com/ValveSoftware/wine/commit/957ac7cfa4
  boot.kernelModules = [ "ntsync" ];

  environment.etc."wivrn/config.json".text = builtins.toJSON {
    # Starts when the headset connects.
    application = [
      (pkgs.writeShellScript "wivrn-session" ''
        # Keeps the trackers aligned with the headset, by the last calibration. motoc ends when it does
        # not find the tracker on the headset, so it is started again for as long as WayVR runs.
        while kill -0 $$; do
          ${lib.getExe pkgs.motoc} continue
          sleep 10
        done &
        # SteamVR and XSOverlay show these numbers on Windows, WayVR has no source for them.
        statistics() {
          idle_before=0 all_before=0
          ${lib.getExe' config.hardware.nvidia.package.bin "nvidia-smi"} \
            --query-gpu=utilization.gpu,power.draw --format=csv,noheader,nounits --loop=1 |
            while IFS=', ' read -r gpu watt; do
              game="No game"
              if read -r fps hz cpu_ms gpu_ms <"$XDG_RUNTIME_DIR/monado-frame-stats"; then
                rm "$XDG_RUNTIME_DIR/monado-frame-stats"
                game="$fps / ''${hz%.*} fps   CPU $cpu_ms ms   GPU $gpu_ms ms"
              fi 2>/dev/null
              read -r _ user nice system idle iowait irq softirq _ </proc/stat
              idle=$((idle + iowait)) all=$((user + nice + system + idle + irq + softirq))
              cpu=$((100 - 100 * (idle - idle_before) / (all - all_before)))
              idle_before=$idle all_before=$all
              echo "panel-modify performance game set-text '$game'"
              echo "panel-modify performance pc set-text 'PC: GPU $gpu %, ''${watt%.*} W   CPU $cpu %'"
            done
        }
        # wayvrctl fails until WayVR is up.
        while sleep 1; do
          statistics | ${lib.getExe' pkgs.wayvr "wayvrctl"} batch
        done &
        exec ${lib.getExe pkgs.wayvr}
      '')
    ];
  };
  home-manager.users.${username}.xdg.configFile = {
    "wayvr/theme/gui/performance.xml".source = ./wayvr-performance.xml;
    "wayvr/conf.d/performance.yaml".text = "custom_panels: [performance]";
  };
  # The server gives its environment to what the headset starts, so it waits for the desktop's.
  systemd.user.services.wivrn = {
    after = [ "graphical-session.target" ];
    wantedBy = [ "graphical-session.target" ];
    serviceConfig.TimeoutStopSec = 10; # its wrapper hangs after the server has ended, and delays the shutdown
  };

  environment.systemPackages = with pkgs; [
    alcom
    motoc
    unityhub
    vrcx
    wayvr
  ];
}
