# The settings of niri and Noctalia are plain files: ~/.config/niri/config.kdl and ~/.config/noctalia/config.toml.
{
  lib,
  pkgs,
  username,
  ...
}:
{
  programs.niri = {
    enable = true;
    useNautilus = false;
  };
  programs.noctalia.enable = true;
  environment.systemPackages = with pkgs; [
    adwaita-icon-theme
    luciole
    wl-clipboard # `gh`, for one, looks for wl-copy on the PATH
    xwayland-satellite # X11 apps, such as Steam and Unity
  ];

  services.gvfs.enable = true; # Luciole's drives and trash
  # Luciole also serves the file dialog of other apps, "show in folder", and folders that an app opens.
  xdg.portal = {
    extraPortals = [ pkgs.luciole ];
    config.niri."org.freedesktop.impl.portal.FileChooser" = lib.mkForce [
      "luciole"
      "gtk"
    ];
  };
  xdg.mime.defaultApplications."inode/directory" = "dev.noctalia.luciole.desktop";
  home-manager.users.${username} = {
    # Plasma's Dolphin offers the same service.
    xdg.dataFile."dbus-1/services/org.freedesktop.FileManager1.service".source =
      "${pkgs.luciole}/share/dbus-1/services/dev.noctalia.luciole.FileManager1.service";
    dconf.settings."org/gnome/desktop/interface".icon-theme = "breeze"; # its folders take the colors of Noctalia
  };

  # xwayland-satellite hands a text copied in a Wayland app only to a focused X11 app, and stops for good
  # after an X11 app has copied, so VRChat cannot paste a password. Delete this when it has
  # https://github.com/Supreeeme/xwayland-satellite/pull/431.
  systemd.user.services.x11-clipboard = {
    after = [ "graphical-session.target" ];
    partOf = [ "graphical-session.target" ];
    wantedBy = [ "graphical-session.target" ];
    path = with pkgs; [ wl-clipboard xclip ];
    script = ''
      wl-paste --watch echo | while read -r; do
        text=$(wl-paste --no-newline --type 'text/plain;charset=utf-8' 2>/dev/null || true)
        [[ $text != "''${last-}" ]] || continue
        last=$text
        [[ -z ''${owner-} ]] || kill "$owner" 2>/dev/null || true
        owner=
        [[ -z $text ]] || { printf %s "$text" | xclip -quiet -selection clipboard 2>/dev/null & owner=$!; }
      done
    '';
    unitConfig.ConditionEnvironment = "XDG_CURRENT_DESKTOP=niri";
    serviceConfig.Restart = "on-failure";
  };

  # Without it, the driver keeps freed video memory: https://niri-wm.github.io/niri/Nvidia.html
  environment.etc."nvidia/nvidia-application-profiles-rc.d/50-niri.json".text = builtins.toJSON {
    rules = [
      {
        pattern = {
          feature = "procname";
          matches = "niri";
        };
        profile = "niri";
      }
    ];
    profiles = [
      {
        name = "niri";
        settings = [
          {
            key = "GLVidHeapReuseRatio";
            value = 0;
          }
        ];
      }
    ];
  };
}
