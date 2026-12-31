{
  # With `nofail`, the system starts also when a mount fails.
  # Labels, so that a new disk in the place of a broken one needs no change here.
  # File managers list a disk under /mnt only with x-gvfs-show.
  fileSystems."/mnt/d" = {
    device = "/dev/disk/by-label/data";
    fsType = "btrfs";
    options = [ "compress=zstd" "noatime" "nofail" "x-gvfs-show" "x-gvfs-name=HDD" ];
  };
  fileSystems."/mnt/ssd" = {
    device = "/dev/disk/by-label/ssd";
    fsType = "btrfs";
    options = [ "compress=zstd:1" "noatime" "nofail" "x-gvfs-show" "x-gvfs-name=SSD" ];
  };

  disko.rootMountPoint = "/mnt/nixos";
  disko.devices.disk.main = {
    # No disk has this name on the running system, so disko cannot reformat one by accident.
    # To reinstall, link it to the new disk, after a check that this disk is empty.
    device = "/dev/nixos-install-target";
    content = {
      type = "gpt";
      partitions = {
        ESP = {
          type = "EF00";
          size = "2G";
          content = {
            type = "filesystem";
            format = "vfat";
            mountpoint = "/boot";
            mountOptions = [ "umask=0077" ];
          };
        };
        root = {
          size = "100%";
          content = {
            type = "btrfs";
            subvolumes =
              builtins.mapAttrs
                (_: mountpoint: {
                  inherit mountpoint;
                  mountOptions = [ "compress=zstd:1" "noatime" ];
                })
                {
                  "@root" = "/";
                  "@nix" = "/nix";
                  "@home" = "/home";
                };
          };
        };
      };
    };
  };
}
