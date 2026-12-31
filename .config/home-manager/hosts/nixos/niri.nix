# The settings of niri and Noctalia are plain files: ~/.config/niri/config.kdl and ~/.config/noctalia/config.toml.
{ pkgs, ... }:
{
  programs.niri.enable = true;
  programs.noctalia.enable = true;
  environment.systemPackages = with pkgs; [
    adwaita-icon-theme
    nautilus
    wl-clipboard # `gh`, for one, looks for wl-copy on the PATH
    xwayland-satellite # X11 apps, such as Steam and Unity
  ];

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
