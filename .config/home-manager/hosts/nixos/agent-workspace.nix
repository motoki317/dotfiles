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
    # The release profile takes 20 minutes at each update of Rust.
    env = {
      CARGO_PROFILE_RELEASE_LTO = "off";
      CARGO_PROFILE_RELEASE_CODEGEN_UNITS = "16";
    };
    doCheck = false; # the tests start whole desktops
  };

  # The MCP server of the hidden desktops. Each session gets a home of its own, so that the apps touch the files
  # of the user only when a launch sets HOME. The server hands them the keyring, the agents, the dconf settings
  # and the sound of the user, and looks these up itself when they are unset, so each one gets an address where
  # nothing answers.
  hidden-desktop = pkgs.writeShellApplication {
    name = "hidden-desktop";
    runtimeInputs = with pkgs; [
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
      HOME=$(mktemp -d "$XDG_RUNTIME_DIR/hidden-desktop-home.XXXXXX")
      trap 'rm -rf "$HOME"' EXIT
      unset XDG_CONFIG_HOME XDG_DATA_HOME XDG_CACHE_HOME XDG_STATE_HOME NIRI_SOCKET
      export DBUS_SESSION_BUS_ADDRESS=unix:path=/var/empty/bus PULSE_SERVER=unix:/var/empty/pulse
      export SSH_AUTH_SOCK="" GPG_AGENT_INFO="" GSETTINGS_BACKEND=memory
      export AGENT_WORKSPACE_ATSPI_REGISTRY=${pkgs.at-spi2-core}/share/dbus-1/accessibility-services/org.a11y.atspi.Registry.service
      ${agent-workspace-linux}/bin/agent-workspace-linux mcp --headless
    '';
  };
in
{
  environment.systemPackages = [ hidden-desktop ];
}
