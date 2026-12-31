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
  # DroidCam loads a virtual sound card, which otherwise ranks above the real outputs and takes the
  # sound by default.
  services.pipewire.wireplumber.extraConfig."50-droidcam-last" = {
    "monitor.alsa.rules" = [
      {
        matches = [ { "node.name" = "~alsa_(input|output)\\.platform-snd_aloop.*"; } ];
        actions.update-props."priority.session" = 100;
      }
    ];
  };
  programs.obs-studio.enable = true;
  programs.thunderbird.enable = true;
  programs.solaar.enable = true;
  services.hardware.openrgb.enable = true;
  services.prometheus.exporters.node.enable = true;

  home-manager.users.${username}.programs.mpv = {
    enable = true;
    scripts = with pkgs.mpvScripts; [ uosc thumbfast ]; # controls with the mouse, and pictures on the seek bar
    config = {
      hwdec = "auto-safe";
      osc = false; # uosc replaces it
      osd-bar = false;
      save-position-on-quit = true;
    };
  };

  environment.systemPackages = with pkgs; [
    alacritty
    (blender.override { cudaSupport = true; }) # rendering on the graphics card; compiled here
    (discord.override { inherit commandLineArgs; })
    gimp
    (google-chrome.override { inherit commandLineArgs; })
    opencloud-desktop
    osu-lazer-bin
    r2modman
    (slack.overrideAttrs {
      postFixup = "wrapProgram $out/bin/slack --add-flags '${commandLineArgs}'";
    })
    sublime-merge
    sublime4
    (vscode.override { inherit commandLineArgs; })
  ];
}
