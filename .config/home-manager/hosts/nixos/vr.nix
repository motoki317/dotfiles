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

  wayvrBackgrounds = {
    gray-100 = "#18181b";
    gray-85 = "#18181bd9";
    gray-70 = "#18181bb3";
    gray-45 = "#18181b73";
    navy-85 = "#0f172ad9";
  };
in
{
  programs.steam = {
    # YouTube at times refuses the IPv6 address of this network as a bot, and VRChat then plays no video from it.
    # A rule in gai.conf does not reach games, because Steam's container has its own /etc.
    package = pkgs.steam.override { extraEnv.RES_OPTIONS = "no-aaaa"; };
    enable = true;
    # Else no video plays after a game changes from one of these tools to the other. Wine registers the media sources
    # of the new tool only if wine.inf has another time, but in the Nix store all files have the same. nixpkgs
    # makes up for that only when Proton's prefix version changes, and these two share theirs.
    extraCompatPackages =
      map
        (
          tool:
          tool.overrideAttrs (old: {
            postFixup = (old.postFixup or "") + ''
              substituteInPlace $steamcompattool/proton --replace-fail \
                'self.update_builtin_libs(builtin_dll_copy)' \
                $'self.update_builtin_libs(builtin_dll_copy)\n                if file_exists(self.prefix_dir + ".update-timestamp", follow_symlinks=False): os.remove(self.prefix_dir + ".update-timestamp")'
            '';
          })
        )
        [
          # Plays live streams in VRChat.
          (pkgs.proton-ge-bin.overrideAttrs {
            # When the server of a YouTube video stops sending, GE-Proton waits without a limit, and VRChat freezes
            # with it as soon as somebody reloads the video or changes it. winedmo gives every HTTP stream a
            # timeout except HLS: the first change gives HLS the same, the second shortens it from 15 to 5 s, because
            # VRChat halts a world's script that is blocked for 10 s. Drop when winedmo has its own timeout for HLS.
            postFixup = ''
              rm $steamcompattool/files
              cp -r $src/files $steamcompattool
              chmod -R u+w $steamcompattool/files
              ${lib.getExe pkgs.perl} -0777 -i -pe '
                s/\x45\x85\xc0\K\x0f\x84(?=\xf0\x09\x00\x00)/\x90\xe9/g == 1
                  && s/\x48\x8d\x15\K\xa2(?=\xbd\x00\x00)/\xa3/g == 1
                  or die "GE-Proton has a new winedmo.so: drop this patch, or find both places again\n"
              ' $steamcompattool/files/lib/wine/x86_64-unix/winedmo.so
            '';
          })
          # The way back until GE-Proton has proven itself in VRChat.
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
  # headset keep the sound, but become the microphone only when there is no other: recording switches them to
  # the low sound quality of a call.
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
      motoc = prev.motoc.overrideAttrs (old: {
        # Tells xrizer below which tracker is on the headset. motoc itself saves its serial only in continuous mode.
        patches = (old.patches or [ ]) ++ [ ./motoc-head-tracker.patch ];
      });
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
          # A sound that comes too late under full load, or a restart of PipeWire, breaks the sound stream. WayVR then
          # took two cores until it ended, because cpal repeats the error without a pause. Drop when WayVR plays
          # without cpal (https://github.com/wayvr-org/wayvr/pull/747), or has cpal 0.18 with
          # https://github.com/RustAudio/cpal/issues/1483 solved.
          ./wayvr-audio.patch
        ];
        # Else Steam asks on the desktop for VR or not, or takes the answer saved there. A game without VR starts as
        # usual. Drop when WayVR lets you choose: https://github.com/wayvr-org/wayvr/issues/772
        postPatch = (old.postPatch or "") + ''
          substituteInPlace dash-frontend/src/util/steam_utils.rs \
            --replace-fail 'steam://rungameid/{}' 'steam://launch/{}/VR'
        '';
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
            # VRChat sets the avatar to AFK only when it hears that the headset is off. From
            # https://github.com/ReinaS-64892/xrizer/compare/0989a7fac2d1...635cbd8851af without the event poll in
            # UpdateActionState, where the game could hang. Drop when xrizer has its own:
            # https://github.com/Supreeeme/xrizer/issues/434
            ./xrizer-presence.patch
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
        for panel in vrchat status; do
          while sleep 1 && kill -0 $$; do
            ${lib.getExe pkgs.python3} -Es ${./wayvr-panels}/$panel.py $$ \
              ${lib.getExe' pkgs.wayvr "wayvrctl"} \
              ${lib.getExe' config.hardware.nvidia.package.bin "nvidia-smi"}
          done &
        done
        exec ${lib.getExe pkgs.wayvr}
      '')
    ];
  };
  home-manager.users.${username}.xdg.configFile = {
    "wayvr/theme/gui/vrchat".source = ./wayvr-panels/vrchat;
    "wayvr/theme/gui/status".source = ./wayvr-panels/status;
    "wayvr/theme/gui/resolution.xml".source = ./wayvr-resolution.xml;
    # The last two digits of a color are its opacity.
    "wayvr/palettes".source = pkgs.linkFarm "wayvr-palettes" (
      lib.mapAttrs' (
        name: background:
        lib.nameValuePair "${name}.json" (
          pkgs.writeText "${name}.json" (
            builtins.toJSON (lib.importJSON ./wayvr-panels/palette.json // { inherit background; })
          )
        )
      ) wayvrBackgrounds
    );
    "wayvr/conf.d/panels.yaml".text = "custom_panels: [vrchat, status, resolution]";
  };
  # The server gives its environment to what the headset starts, so it waits for the desktop's.
  systemd.user.services.wivrn = {
    after = [ "graphical-session.target" ];
    wantedBy = [ "graphical-session.target" ];
    serviceConfig = {
      # A server that is killed during a session leaves them, and every game then waits for a headset.
      ExecStartPre = "${lib.getExe' pkgs.coreutils "rm"} -f %E/openxr/1/active_runtime.json %E/openvr/openvrpaths.vrpath";
      TimeoutStopSec = 10; # its wrapper hangs after the server has ended, and delays the shutdown
    };
  };
  # WayVR ignores the request to stop, and the shutdown then waits for it.
  systemd.user.units."wivrn-application-.service" = {
    overrideStrategy = "asDropin";
    text = "[Service]\nTimeoutStopSec=5";
  };

  # The Unity CLI seals its login with systemd-creds each time it renews it, every few hours, and systemd
  # then asks for the password on the screen. sudo asks for none here, so the question protects nothing.
  security.polkit.extraConfig = ''
    polkit.addRule(function(action, subject) {
      if (/^io\.systemd\.credentials\.(en|de)crypt$/.test(action.id) && subject.user == "${username}") return polkit.Result.YES;
    });
  '';

  environment.systemPackages = with pkgs; [
    alcom
    motoc
    unityhub
    vrcx
    wayvr
  ];
}
