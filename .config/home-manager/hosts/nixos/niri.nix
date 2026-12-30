# The settings of niri and Noctalia are plain files: ~/.config/niri/config.kdl and ~/.config/noctalia/config.toml.
{ pkgs, ... }:
{
  programs.niri.enable = true;
  programs.noctalia.enable = true;
  environment.systemPackages = with pkgs; [
    adwaita-icon-theme
    nautilus
    xwayland-satellite # X11 apps, such as Steam and Unity
  ];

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
