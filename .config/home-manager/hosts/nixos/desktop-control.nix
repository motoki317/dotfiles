{ pkgs, ... }:
let
  python = pkgs.python3.withPackages (p: [ p.pillow p.pygobject3 p.pywayland ]);
  # Killing wtype between key-down and key-up leaves the app repeating the key.
  wtype = pkgs.wtype.overrideAttrs {
    postPatch = ''
      substituteInPlace main.c \
        --replace-fail '#include <fcntl.h>' '#include <fcntl.h>
      #include <signal.h>
      static volatile sig_atomic_t stopping;
      static void stop(int sig) { stopping = 1; }' \
        --replace-fail 'run_commands(&wtype);' 'signal(SIGTERM, stop); run_commands(&wtype);' \
        --replace-fail 'i < cmd->key_codes_len;' '!stopping && i < cmd->key_codes_len;'
    '';
  };
  desktop-control = pkgs.runCommand "desktop-control" {
    nativeBuildInputs = [ pkgs.makeWrapper pkgs.pkg-config pkgs.wayland-scanner ];
  } ''
    mkdir -p $out/{bin,lib}
    ${python}/bin/python -m pywayland.scanner -o $out/lib/protocols -i \
      ${pkgs.wayland-scanner}/share/wayland/wayland.xml \
      ${pkgs.wayland-protocols}/share/wayland-protocols/staging/ext-idle-notify/*.xml \
      ${pkgs.wlr-protocols}/share/wlr-protocols/unstable/wlr-virtual-pointer-unstable-v1.xml
    cp ${./desktop-control.py} $out/lib/desktop-control.py
    makeWrapper ${python}/bin/python $out/bin/desktop-control \
      --add-flags $out/lib/desktop-control.py \
      --prefix GI_TYPELIB_PATH : ${pkgs.lib.makeSearchPath "lib/girepository-1.0" [ pkgs.at-spi2-core pkgs.gobject-introspection pkgs.glib ]} \
      --prefix PATH : ${pkgs.lib.makeBinPath [ pkgs.grim wtype pkgs.sway-unwrapped pkgs.niri ]}
  '';
in
{
  environment.systemPackages = [ desktop-control ];
  systemd.user.services.desktop-control = {
    description = "Let an agent operate the current desktop on request";
    partOf = [ "graphical-session.target" ];
    serviceConfig = {
      ExecStart = "${desktop-control}/bin/desktop-control serve";
      RuntimeDirectory = "desktop-control";
      RuntimeDirectoryMode = "0700";
      RuntimeMaxSec = "15min";
      KillMode = "mixed";
      TimeoutStopSec = 5;
    };
  };
}
