{ pkgs, ... }:
{
  programs.steam = {
    enable = true;
    extraCompatPackages = [
      pkgs.proton-ge-bin
      # The video players in VRChat worlds need it.
      (pkgs.proton-ge-bin.overrideAttrs (old: rec {
        pname = "proton-rtsp-bin";
        version = "proton-rtsp-11.0-20260609-4";
        toolName = version;
        steamDisplayName = "Proton-RTSP";
        src = pkgs.fetchzip {
          url = "https://github.com/SpookySkeletons/proton-rtsp/releases/download/${version}/${version}.tar.gz";
          hash = "sha256-ENLAPkz6PhqBpGibwjnWJE8NEnUnmoM81IuPQB9Ufoc=";
        };
      }))
    ];
  };

  services.wivrn = {
    enable = true;
    openFirewall = true;
    package = pkgs.wivrn.override { cudaSupport = true; }; # NVENC
    steam.importOXRRuntimes = true;
  };

  environment.systemPackages = with pkgs; [
    alcom
    motoc
    unityhub
    vrcx
    wayvr
  ];
}
