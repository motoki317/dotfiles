# Release binaries of tools that nixpkgs lacks. ../README.md says why not their flakes.
# To update one: ./fetch-prebuilt-hashes.sh <name> <version>
{ pkgs }:
name:
let
  tool = (pkgs.lib.importJSON ./prebuilt.json).${name};
  release = tool.${pkgs.stdenv.hostPlatform.system};
  url = builtins.replaceStrings [ "{version}" "{platform}" ] [ tool.version release.platform ] tool.url;
  isArchive = pkgs.lib.hasSuffix ".tar.gz" url;
in
pkgs.stdenvNoCC.mkDerivation {
  pname = name;
  inherit (tool) version;
  src = pkgs.fetchurl {
    inherit url;
    inherit (release) hash;
  };
  sourceRoot = "."; # the archives hold loose files
  dontUnpack = !isArchive;
  installPhase = ''
    install -Dm755 ${if isArchive then name else "$src"} $out/bin/${name}
  '';
}
