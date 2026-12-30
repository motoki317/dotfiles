{ pkgs, username, ... }:
let
  # niri takes Japanese input only through version 3 of the protocol. The keyring is named because
  # these apps look for a different one in each desktop, and would forget their logins.
  commandLineArgs = "--wayland-text-input-version=3 --password-store=gnome-libsecret";
in
{
  programs._1password.enable = true;
  programs._1password-gui = {
    enable = true;
    polkitPolicyOwners = [ username ];
  };
  programs.droidcam.enable = true;
  programs.obs-studio.enable = true;
  programs.thunderbird.enable = true;
  programs.solaar.enable = true;
  services.hardware.openrgb.enable = true;
  services.prometheus.exporters.node.enable = true;

  environment.systemPackages = with pkgs; [
    alacritty
    blender
    (discord.override { inherit commandLineArgs; })
    gimp
    (google-chrome.override { inherit commandLineArgs; })
    osu-lazer-bin
    r2modman
    sublime-merge
    sublime4
    (vscode.override { inherit commandLineArgs; })
    wezterm
  ];
}
