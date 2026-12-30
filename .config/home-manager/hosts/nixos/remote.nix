# The desktop from the MacBook: Sunshine here, Moonlight there. It copies the picture that the graphics
# card sends to the monitor, so it shows the login screen, niri and the lock screen alike.
{ lib, username, ... }:
{
  services.sunshine = {
    enable = true;
    capSysAdmin = true;
    settings = {
      capture = "kms"; # the only way to see the login screen
      # Tailscale lets the whole tailnet past the firewall. A client needs a PIN from the settings page,
      # and that page answers only this PC.
      origin_web_ui_allowed = "pc";
      system_tray = "disabled";
    };
    applications.apps = [ { name = "Desktop"; } ];
  };
  # The module starts it with the desktop, which is too late for the login screen.
  systemd.user.services.sunshine = {
    wantedBy = lib.mkForce [ "default.target" ];
    partOf = lib.mkForce [ ];
    wants = lib.mkForce [ ];
    after = lib.mkForce [ ];
    unitConfig.ConditionUser = username; # the login screen runs as a user of its own
  };
  # At the login screen, only these groups may read the screen and type.
  users.users.${username}.extraGroups = [ "video" "uinput" ];

  # Moonlight sends the place of a key, not its character, and the MacBook has a US keyboard. Without
  # this, _ and \ cannot be typed at all. Shortcuts of niri keep the place of the key.
  services.keyd = {
    enable = true;
    keyboards.sunshine = {
      ids = [ "1209:0002" ];
      settings = {
        main = {
          grave = "S-leftbrace";
          equal = "S-minus";
          leftbrace = "rightbrace";
          rightbrace = "backslash";
          backslash = "ro";
          apostrophe = "S-7";
        };
        shift = {
          grave = "S-equal";
          "2" = "leftbrace";
          "6" = "equal";
          "7" = "S-6";
          "8" = "S-apostrophe";
          "9" = "S-8";
          "0" = "S-9";
          minus = "S-ro";
          equal = "S-semicolon";
          leftbrace = "S-rightbrace";
          rightbrace = "S-backslash";
          backslash = "S-yen";
          semicolon = "apostrophe";
          apostrophe = "S-2";
        };
        alt.equal = "A-equal";
      };
      extraConfig = ''
        [alt+shift]
        2 = A-S-2
        6 = A-S-6
        7 = A-S-7
        8 = A-S-8
        9 = A-S-9
        0 = A-S-0
        minus = A-S-minus
        equal = A-S-equal
      '';
    };
  };
}
