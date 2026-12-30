{ config, lib, pkgs, modulesPath, inputs, username, ... }:
{
  imports = [
    (modulesPath + "/installer/scan/not-detected.nix")
    inputs.disko.nixosModules.disko
    inputs.home-manager.nixosModules.home-manager
    ./disk.nix
    ./installer.nix
    ./niri.nix
    ./plasma.nix
    ./apps.nix
    ./remote.nix
    ./vr.nix
    ./desktop-control.nix
    ./agent-workspace.nix
    ./vr-cores.nix
  ];

  networking.hostName = "moto-ws";
  system.stateVersion = "26.11";
  nixpkgs.hostPlatform = "x86_64-linux";
  nixpkgs.config.allowUnfree = true;

  nix.settings = {
    experimental-features = [ "nix-command" "flakes" ];
    trusted-users = [ username ];
    auto-optimise-store = true;
  };
  nix.gc = {
    automatic = true;
    options = "--delete-older-than 30d";
  };

  # Boot. The firmware starts the disk through its fallback path, so nothing writes to the
  # NVRAM that Windows also uses.
  boot.loader.systemd-boot = {
    enable = true;
    configurationLimit = 20;
  };
  boot.loader.efi.canTouchEfiVariables = false;
  boot.initrd.availableKernelModules = [ "nvme" "xhci_pci" "ahci" "usbhid" "usb_storage" "sd_mod" ];
  boot.kernelModules = [ "kvm-intel" ];
  hardware.cpu.intel.updateMicrocode = true;
  services.btrfs.autoScrub = {
    enable = true;
    interval = "weekly";
  };

  # Windows keeps the hardware clock in local time.
  time.hardwareClockInLocalTime = true;
  time.timeZone = "Asia/Tokyo";
  # This driver sets the system clock and takes the hardware clock for UTC. systemd corrects that
  # only at its start after the initrd, so the driver must load earlier.
  boot.initrd.kernelModules = [ "rtc_cmos" ];

  # Japanese
  i18n.defaultLocale = "en_US.UTF-8";
  console.keyMap = "jp106";
  services.xserver.xkb.layout = "jp";
  i18n.inputMethod = {
    enable = true;
    type = "fcitx5";
    fcitx5 = {
      waylandFrontend = true;
      addons = [ pkgs.fcitx5-mozc ];
      settings.inputMethod = {
        GroupOrder."0" = "Default";
        "Groups/0" = {
          Name = "Default";
          "Default Layout" = "jp";
          DefaultIM = "mozc";
        };
        "Groups/0/Items/0".Name = "keyboard-jp";
        "Groups/0/Items/1".Name = "mozc";
      };
    };
  };
  # Makes the nixpkgs wrappers of Chrome and Electron apps pass --enable-wayland-ime.
  environment.sessionVariables.NIXOS_OZONE_WL = "1";
  # Programs that bring their own OpenSSL, such as FreeHand, find no CA certificates without it.
  environment.sessionVariables.SSL_CERT_FILE = "/etc/ssl/certs/ca-bundle.crt";
  fonts.packages = with pkgs; [
    noto-fonts
    noto-fonts-cjk-sans
    noto-fonts-cjk-serif
    noto-fonts-color-emoji
  ];
  # Without this order, kanji can take their Chinese shapes.
  fonts.fontconfig.defaultFonts = {
    sansSerif = [ "Noto Sans" "Noto Sans CJK JP" ];
    serif = [ "Noto Serif" "Noto Serif CJK JP" ];
    monospace = [ "HackGen Console NF" "Noto Sans Mono CJK JP" ];
  };

  # The login screen offers niri and Plasma.
  services.displayManager = {
    sddm.enable = true;
    defaultSession = lib.mkForce "niri"; # Plasma's module also sets it
  };

  # Graphics, sound, network
  services.xserver.videoDrivers = [ "nvidia" ];
  hardware.graphics.enable32Bit = true;
  hardware.nvidia = {
    open = true;
    powerManagement.enable = true;
  };
  security.rtkit.enable = true;
  services.pipewire = {
    enable = true;
    alsa.enable = true;
    alsa.support32Bit = true;
    pulse.enable = true;
  };
  hardware.bluetooth.enable = true;
  networking.networkmanager.enable = true;
  # The home router cuts off long DNS answers, and does not answer the retry over TCP that must follow.
  # Names with many addresses, such as a download server of Steam, then hang.
  networking.networkmanager.dns = "none";
  networking.nameservers = [ "1.1.1.1" "1.0.0.1" ];
  services.tailscale.enable = true;
  services.avahi.settings.publish.disable-publishing = false; # so that the MacBook finds moto-ws.local
  services.openssh = {
    enable = true;
    settings = {
      PasswordAuthentication = false;
      KbdInteractiveAuthentication = false;
      PermitRootLogin = "no";
    };
  };

  # Development
  virtualisation.docker.enable = true;
  programs.nix-ld.enable = true;
  systemd.tmpfiles.rules = [ "L+ /bin/bash - - - - /run/current-system/sw/bin/bash" ]; # many scripts start with it

  security.sudo.wheelNeedsPassword = false; # so that an agent can set up this machine over SSH
  users.users.${username} = {
    isNormalUser = true;
    uid = 1000;
    linger = true; # noctiluca runs also while nobody is logged in
    extraGroups = [ "wheel" "networkmanager" "docker" "kvm" ];
    openssh.authorizedKeys.keys = [
      "ssh-ed25519 AAAAC3NzaC1lZDI1NTE5AAAAIOrK+gXkF713zdpFXgdWsDUnZGgoNg+zLekBQO441AU8 toki-mbp"
    ];
  };
  home-manager = {
    extraSpecialArgs = {
      inherit inputs username;
      homeDirectory = config.users.users.${username}.home;
    };
    users.${username}.imports = [
      ./home.nix
      ../common.nix
    ];
  };
}
