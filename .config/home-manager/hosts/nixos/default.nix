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
    ./backup.nix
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
  programs.ssh.package = import ../../common/openssh.nix pkgs; # also of the server
  # It runs an older OpenSSH of its own, which offers an ML-DSA key but cannot sign with it.
  services.gnome.gcr-ssh-agent.enable = false;
  services.openssh = {
    enable = true;
    hostKeys = [
      {
        type = "mldsa87-p384";
        path = "/etc/ssh/ssh_host_mldsa87_p384_key";
      }
      {
        type = "ed25519";
        path = "/etc/ssh/ssh_host_ed25519_key";
      }
    ];
    settings = {
      KexAlgorithms = [ "mlkem768x25519-sha256" ];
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
      "ssh-mldsa87-p384 AAAAEHNzaC1tbGRzYTg3LXAzODQAAAqFzdDaF3W1LuDguvzQHE4ENNG4vytkm1bKbJ0BwPcND2nqtOsZqURfJEgHFDxVyV3ZLJjlTrtxcDxVmRHYT09CeYydYtEdmyGeIKiVnHAA5qHP3cHLcfoUmrk5pfLy4IIOVI5NPwLfvhxXAy7u8UAuXYdqvuO5yYuV0gjz1pM82FMCr3689yigfWNF94YGfVOyrlio/XGzqxpzdBIUeOIJQkbrTSq8d0it8iFqP8wrLV7219oIGNjH/1G8DECNbTiLr0oPYge1OWeDhNzHRrNyMSt6MThW0jU095vViGVrfff0i5ZRlPONKTZNfS+SKY4aoVZwJwsiqp9CtvImEjC7wGkxDwMurTfLnTWMp/MQnuhG6hbKYsA4MAT7K6Gz6E9QqCeI5WySYal06TNvfO1K3hX7451KCCBM8KVkc2R4lsrM0Emk4DmD/ou/hnPEb12bEO1TIy3OA2UobEG+mCC9x1nM7GIaMZZrlHSDmvyhJpBMtffIZE9HyPdBeQrsEbtnSJtw5szuWO/W+CXe654t9+2f4xU6ORuiCFcSE8a8Le2FxHX/ymET1N/ox35cWxcAon7XWbeuOt65mTALTd7Y+rPqKG9QrjQDz3bJAlc4Z/wH74VMmRXlMLeWXJImA0JWOf3btNQolpslAyXRE9GYv1k3dgfBMSl8xainwzM5VDVFVbLNNYiVvjbnvLUoaQQWUhpAZTsGWFWAk41miVvvmyujF/U5ej09q22I5SJRNd5brpGwR6VJP+iNzTh8FWC4auidnbO9/zbbB51yxreS3AeDRp1zAR090kw9QbgVKPyr4QyYx6t+lx7kcXRxvt4GsJoNxzbBeqahjaSpCuWfq4tErHQ2zwgI0IfwnhEG53m02SrZnKktEWQSV94JBkn+vgNFbfAAYFvCp66MK4VUEEJXOghwqLAtx12hxAYVHwYd0+hcD5v28iVXvS3nu7d0PzokqkfShbQ42n+ibdCdbmjXv0mNmd8rgfB6vG/she6Jlk5LojlMXVd44BBu6PhMI24pTwwKGnEFVAjy90vXXn/feO1+4Nz0vIb/H7quOvOoAmRiGflhpisWoxZBuxVzylDR1o5QHct8bYzPHwh6+tffnlezkXvQOwq9AzrfF+MF51KbkDAsjVpo7WTHe7ETAiVN6ThSGifHTOLJ/2A6B0+whW+B9T+snjMl6J3Rb79v6M22/OnYCXqTo/20IzcqpliDl8H2jwVYEhql0RjLRJDbiqDrT2j4ihegkSy6o9lgc37UNf92TuIym5tpP3HahdsJHb3ZJli9QX4fWgs7UYzHIO1VttozQVAS1L4TQB5u29EDpSEm+g/q6U8LlbXIiFXrw52CLw1LWR2KHnnGZN3/2TyBd6cstmkxDNnw250ojUNywfqDebckPk7XqiLcgAkMD2KlzhNMO/A+Von8VDaCBQzqVeNzks3y1qR409DMuiI4pMcVcX34b48wkj37BH9IA6tawUJsUCcsi1KJlSbP2si6JlWgLvwisQ9SdxKKTF395DYyx6pByjYsMGHrvMpErbaJ4jn1vYbMlWl1LtPOUmuGvKABmonqHq/yc4Tka0alNl7+7+1YjTJhf/0YzAL5drv23j0nHzAF6sVLWh+JOuUAmcyODrmZft3TqcTmBJfIF83Rfu7mH25QsO2zCZ8OK2btP2xadN+VxtSof0oum9I9KS4Vgn7nDpg/OBd+kt1LM/NRh8aUMPZGy2uEHVIq6rrUM1aGAoFfcGnR7UypoH8QBHd4IhdR0/ztdOcvVfRz2egAzZQh0a50SEWq1MHeoeiKOMKxFD2fHg2FevQ3arehOYmixbLW66iyoh4VPqpZMw7LoUpoZ7WUFowVkL5lIWK7Y7BFPj85Y5vkDoVFjOJS//vh9sDHFDJhWHV1XlhqUwNj38wsQ9JH9AzWzdy4pQ/gomn7NzaafI0iOah92vVFqqq7UTi9wmmSPPf3KhL29491lJy1Mu2lmFAP+Ji9NB8x1CP+koIC2pHzKWUJt77YH8H6n2rxjF6cpK0n7cbw55sSYg4cfY9pTsiWSELCt30V/3EZT2Fv3rpZQCG6haKCZEqTwHeun8jmDYnJ3MUr/dc/40BkWT1/BRL2YkY9UNlSUsPA1OmniL9v/2so+e4zLWPQft4V+L9ljtJPntNB0aoQCOoF4GQkeVN//dKFC2D9SqvkOOn7DJ0zNiJMMUPUwWIo62jbtLw3zFR/ru3Nh7Y3lGeW1axXR6wErJf+sJAE3HAkYfgBRDUU5A4R8x97GjGkySp/FrdFu2jvY8Gk24KzpbWmvVpaAmDsNM/fbQavDQXg/JDdDTgB3OSKlCJsr1GHcmptZxdZZKAiilRX0q4GQcUXBhq3/aa+WN8VTrcqD5x4VO5bTeruhghYFXAngq2MTckmtuhGQ5/2h4RO3e0dhxlhDSAbdrKIRna+pVcIPbTghbl55fCp1tpsoi2ic27qZTFxNNiZQhtfzDYsEOe71l0rSi7AEUvqNnDkjGd8iTrgC19s8WyJb/jkM+cJNJNGSu6UGhg50fNJvTHMuNBUz9FUNjrwaOaGI6l/CBZTUcD6oyqjVOCI8x70T/nEKhBFWxuU1bNeVePjVjlK+iFnw0jxE3l4GqZdGWUYfYZMOaCqwzMCSMwsGAAS39Eim44jeJV0r/kod86ErTESwtKHpzgemMS05L8EM21TF/fG3wAJNRO3BiTmMjIlyrhBPTwh2KMsP2WxnlZl5kE7CChOSryw9Knk+VlH+BP+XSaOpq4lF7Rcg4Wus8c867US6/3baxgCYhcFk+DR3qJYu8yNRRqpkuPVm7bSwiKgzi39SigZzB5Io5lltWz00Gn3feS8CCQlqD3agXj+grZY4FsNwnpYY3CR605I7A0/zLfbex6tbM2uYF+pWWQY0sNcZcVreODhvsmKN749Um1pKcuBP3MPlvyJRo9HGsD1n27O/JPbfm36MIBbg5QEun3MDdf8KWBztCwb3sl5S562+Dah/ZzZCAEItIda5vJGWC5E4eEFRIySD3Z3TRZEBY38y6u6Tzb7xPhPu/loIk/PpY9tW4GXjyIIYXQ+Nrkm4fRfhCDZCwVM0uBMJIAScP1C7yYHEE2cVEWNXU2bz8EQ1nBbPdbkJv3uqKvebAx5knnIsNDuC+qCRzLoaubMx88XBFMCb/yrTCR7TZSk0bbwasFhtn0xkmJt1LxVapYpBHRvpIsd/5dHAofMmt3XL+Ghslq9oKM6bfmJisuLdiocuNB0lf9wNym1XgahUuuVAXT/prD1HjrbLBL+xrW5WqEHU2m5LF05+VnHOE1xu60najOAYdlCKBs7nphJYmTX6Ua/CPJmiPB/N0GJmnLxw8Xhp5k8GZBdQBYHnvoxz32unb0O+EGlzqThL+7pRmnF61uRF6Ky3+LpmXip3NB20Ay5aZ2yIRgxctll4wBqgFH6KgpvAw+MqZLIxgufAAAAYQTutOEQkLX+8W62wiDmB3YoSN09o2I6khcXxm8PeT4IcF7AVcs6QKUF5eTy7pp0qrtD5fRtfuZBD9f6FIXob06lP2ZKmOTtmjFbpVYMJWEBV0R2crNiBNthzOoPVa/tUAI= toki-mbp"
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
