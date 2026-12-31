# The first OpenSSH with ML-DSA-87 keys, which nixpkgs has only in staging. Once it has them, this returns its own.
pkgs:
let
  inherit (pkgs) lib openssh;
in
if lib.versionAtLeast openssh.version "10.7" then
  lib.warn "nixpkgs has OpenSSH ${openssh.version}: replace common/openssh.nix by pkgs.openssh" openssh
else
  openssh.overrideAttrs (old: rec {
    version = "10.7p2";
    src = pkgs.fetchurl {
      url = "mirror://openbsd/OpenSSH/portable/openssh-${version}.tar.gz";
      hash = "sha256-FvkQB64LlzC6+qLV8uzwheA+gV0sQoPDJbS/uyDRJGA=";
    };
    patches = lib.filter (patch: patch.name or "" != "openssh-auth-passwd-include-stdlib.patch") old.patches; # is in 10.7
  })
