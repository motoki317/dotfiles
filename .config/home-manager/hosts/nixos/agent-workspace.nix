{ pkgs, ... }:
let
  # nixpkgs does not have it.
  agent-workspace-linux = pkgs.rustPlatform.buildRustPackage rec {
    pname = "agent-workspace-linux";
    version = "0.8.3";
    src = pkgs.fetchFromGitHub {
      owner = "agent-sh";
      repo = pname;
      rev = "d373bf9059b32e3157fa194540f74ddc07571037";
      hash = "sha256-HHYD4LmTpqe30lDs46LY/xGacpHzQf828st9tEMC524=";
    };
    cargoHash = "sha256-ohVDbqvjRtt4mazC8iOjCfJoJiOZorfNSCQXePRuvxc=";
    # `type` lost Japanese text in a GTK 4 app and reported success.
    patches = [ ./agent-workspace-type.patch ];
    nativeBuildInputs = [ pkgs.pkg-config ];
    buildInputs = with pkgs; [
      fontconfig
      libxcb
      libxkbcommon
      wayland
    ];
    # The viewer loads them at run time.
    postFixup = ''
      patchelf --add-rpath ${pkgs.lib.makeLibraryPath [ pkgs.vulkan-loader pkgs.wayland ]} $out/bin/agent-workspace-linux
    '';
    # The release profile takes 20 minutes at each update of Rust.
    env = {
      CARGO_PROFILE_RELEASE_LTO = "off";
      CARGO_PROFILE_RELEASE_CODEGEN_UNITS = "16";
    };
    doCheck = false; # the tests start whole desktops
  };

  # Without the workspace, a window for the user to watch would open where the user works.
  claude-workspace = pkgs.writeShellApplication {
    name = "claude-workspace";
    runtimeInputs = [ pkgs.jq pkgs.niri ];
    text = ''
      # The agent runs as a service, which has no desktop of its own.
      NIRI_SOCKET=''${NIRI_SOCKET:-$(systemctl --user show-environment | sed -n 's/^NIRI_SOCKET=//p')}
      export NIRI_SOCKET
      niri msg --json workspaces | jq --exit-status 'any(.[]; .name == "Claude")' >/dev/null
    '';
  };

  # The MCP server of the hidden desktops. Each session gets a home of its own, so that the apps touch the files
  # of the user only when a launch sets HOME. The server hands them the keyring, the agents, the dconf settings
  # and the sound of the user, and looks these up itself when they are unset, so each one gets an address where
  # nothing answers.
  # Each desktop opens a read-only view of itself on the workspace "Claude" of niri.
  hidden-desktop = pkgs.writeShellApplication {
    name = "hidden-desktop";
    runtimeInputs = with pkgs; [
      claude-workspace
      dbus
      imagemagick
      openbox
      util-linux
      xauth
      xclip
      xdotool
      xdpyinfo
      xprop
      xvfb
      xwininfo
    ];
    text = ''
      headless=()
      if claude-workspace; then
        WAYLAND_DISPLAY=''${WAYLAND_DISPLAY:-$(systemctl --user show-environment | sed -n 's/^WAYLAND_DISPLAY=//p')}
        export WAYLAND_DISPLAY
      else
        headless=(--headless)
      fi
      HOME=$(mktemp -d "$XDG_RUNTIME_DIR/hidden-desktop-home.XXXXXX")
      trap 'rm -rf "$HOME"' EXIT
      unset XDG_CONFIG_HOME XDG_DATA_HOME XDG_CACHE_HOME XDG_STATE_HOME NIRI_SOCKET
      export DBUS_SESSION_BUS_ADDRESS=unix:path=/var/empty/bus PULSE_SERVER=unix:/var/empty/pulse
      export SSH_AUTH_SOCK="" GPG_AGENT_INFO="" GSETTINGS_BACKEND=memory
      export AGENT_WORKSPACE_ATSPI_REGISTRY=${pkgs.at-spi2-core}/share/dbus-1/accessibility-services/org.a11y.atspi.Registry.service
      # Software rendering keeps the views off the graphics card, which VR needs.
      export VK_DRIVER_FILES=/run/opengl-driver/share/vulkan/icd.d/lvp_icd.x86_64.json
      ${agent-workspace-linux}/bin/agent-workspace-linux mcp "''${headless[@]}"
    '';
  };
in
{
  environment.systemPackages = [ hidden-desktop ];

  # Claude's own Chrome, which holds only the logins that the user makes in it. agent-browser drives it:
  # ~/.claude/skills/computer-use/SKILL.md.
  systemd.user.services.claude-chrome = {
    description = "Claude's own Chrome";
    partOf = [ "graphical-session.target" ];
    # Without the stand-ins, a mail or app link opens its app on the workspace where the user is.
    path = map (name: pkgs.writeShellScriptBin name "exit 1") [ "xdg-email" "xdg-open" ] ++ [ pkgs.xdg-dbus-proxy ];
    # Chrome writes its port into this file when it is ready.
    preStart = ''rm -f "$STATE_DIRECTORY/DevToolsActivePort"'';
    postStart = ''
      until [[ -s $STATE_DIRECTORY/DevToolsActivePort ]]; do sleep 0.2; done
    '';
    # The proxy leaves only the keyring, which encrypts the cookies. The rest of the bus reaches the user: the file
    # dialog of the desktop portal took the focus. Without a browser sign-in, a login to Google does not bring the
    # synced passwords of the everyday Chrome. Google turns WaylandExternalBeginFrameSource on for some profiles, and
    # then a new tab stays empty while its workspace is hidden.
    script = ''
      xdg-dbus-proxy "$DBUS_SESSION_BUS_ADDRESS" "$RUNTIME_DIRECTORY/bus" --filter --talk=org.freedesktop.secrets &
      until [[ -S $RUNTIME_DIRECTORY/bus ]]; do sleep 0.1; done
      export DBUS_SESSION_BUS_ADDRESS=unix:path=$RUNTIME_DIRECTORY/bus
      exec /run/current-system/sw/bin/google-chrome-stable \
        --user-data-dir="$STATE_DIRECTORY" --class=claude-chrome --remote-debugging-port=0 \
        --allow-browser-signin=false --mute-audio --no-default-browser-check --no-first-run \
        --disable-features=WaylandExternalBeginFrameSource
    '';
    serviceConfig = {
      ExecCondition = "${claude-workspace}/bin/claude-workspace";
      StateDirectory = "claude-chrome";
      StateDirectoryMode = "0700";
      RuntimeDirectory = "claude-chrome";
      RuntimeDirectoryMode = "0700";
      TimeoutStartSec = 30;
      # Chrome saves its cookies when it closes in order.
      KillMode = "mixed";
      TimeoutStopSec = 10;
    };
  };
}
