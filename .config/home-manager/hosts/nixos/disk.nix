{
  # The disks of Windows. With `nofail`, the system starts also when a mount fails. ntfs3 does not
  # mount a dirty volume for writing: let Windows repair it, and never use `force`.
  fileSystems."/mnt/win" = {
    device = "/dev/disk/by-uuid/7CFC0FA2FC0F55B4";
    fsType = "ntfs3";
    options = [ "ro" "noatime" "uid=1000" "nofail" ];
  };
  fileSystems."/mnt/d" = {
    device = "/dev/disk/by-uuid/86E80E16E80E0561";
    fsType = "ntfs3";
    options = [ "noatime" "uid=1000" "nofail" ];
  };

  disko.rootMountPoint = "/mnt/nixos";
  disko.devices.disk.main = {
    # No disk has this name on the running system, so disko cannot reformat one by accident.
    # install.sh gives the name to the disk that it has checked.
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
