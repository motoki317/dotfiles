{
  services.desktopManager.plasma6.enable = true;

  environment.etc = {
    # KWin starts the input method itself, and only from this setting.
    "xdg/kwinrc".text = ''
      [Wayland]
      InputMethod=/run/current-system/sw/share/applications/org.fcitx.Fcitx5.desktop
    '';
    # No automatic sleep, as on Windows: agents and downloads run while nobody uses the PC.
    "xdg/powerdevilrc".text = ''
      [AC][SuspendAndShutdown]
      AutoSuspendAction=0
    '';
  };
}
