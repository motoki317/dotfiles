{ pkgs, inputs }:
let
  # Personal Go helpers under ../scripts, built onto PATH. buildGoModule runs each package's
  # tests at build, so a broken helper fails the switch; stdlib-only, hence vendorHash = null.
  goBin = name: pkgs.buildGoModule {
    pname = name;
    version = "0";
    src = ../scripts/${name};
    vendorHash = null;
    nativeCheckInputs = [ pkgs.git ];
  };
  # terminal UI for viewing coding-agent (Claude Code / Codex / agy / FreeHand) logs and costs
  # (https://github.com/motoki317/agtlog). Prebuilt release tarball, not upstream's flake, for
  # the same x86_64-darwin-drop reason as hunk. Bump: ./fetch-prebuilt-hashes.sh agtlog <ver>.
  agtlog =
    let
      version = "0.8.0";
      bin = {
        x86_64-linux = {
          suffix = "linux-amd64";
          hash = "sha256-VT+ReT22Xyb9WGANwR8N6IQfk7tUe+1iSEzEu0g+TI8=";
        };
        aarch64-darwin = {
          suffix = "darwin-arm64";
          hash = "sha256-OUnxnUgU2FZnD6MSRov5E7A50o1oMs0nFOgxtY3M71A=";
        };
      }.${pkgs.system};
    in
    pkgs.stdenvNoCC.mkDerivation {
      pname = "agtlog";
      inherit version;
      src = pkgs.fetchurl {
        url = "https://github.com/motoki317/agtlog/releases/download/v${version}/agtlog-${version}-${bin.suffix}.tar.gz";
        inherit (bin) hash;
      };
      # release tarball extracts loose files (no wrapping dir), so unpackPhase needs "." as root.
      sourceRoot = ".";
      installPhase = ''
        runHook preInstall
        install -Dm755 agtlog $out/bin/agtlog
        runHook postInstall
      '';
    };
  # HTTP client for AI agents (https://github.com/yusukebe/ax), preferred over curl. Not in
  # nixpkgs, and upstream's flake pulls bun2nix (README: the x86_64-darwin gotcha), so this
  # installs the prebuilt binary. Bump: ./fetch-prebuilt-hashes.sh ax <ver>.
  ax =
    let
      version = "0.1.25";
      bin = {
        x86_64-linux = {
          suffix = "linux-x64";
          hash = "sha256-bnIpcYIHQDiiAtlOHMqdYeiQjYpP1SBrPCWrkZV8ri8=";
        };
        aarch64-darwin = {
          suffix = "darwin-arm64";
          hash = "sha256-lGM/nWHHQ8/89R5TOCidl0whQo77cL0plebG7BPgYsE=";
        };
      }.${pkgs.system};
    in
    pkgs.stdenvNoCC.mkDerivation {
      pname = "ax";
      inherit version;
      src = pkgs.fetchurl {
        url = "https://github.com/yusukebe/ax/releases/download/v${version}/ax-${bin.suffix}";
        inherit (bin) hash;
      };
      dontUnpack = true;
      installPhase = ''
        install -Dm755 $src $out/bin/ax
      '';
    };
  # review-first terminal diff viewer (https://github.com/modem-dev/hunk), driven from nvim.
  # Prebuilt, not upstream's flake: that builds via bun2nix, whose flake-parts eval trips
  # nixpkgs >=26.11's dropped-x86_64-darwin error. Bump: ./fetch-prebuilt-hashes.sh hunk <ver>.
  hunk =
    let
      version = "0.17.0";
      bin = {
        x86_64-linux = {
          suffix = "linux-x64";
          hash = "sha256-DGJvemaHqYJjBOod9pbaXUnt+EJx7M31f//1g0KJ4OI=";
        };
        aarch64-darwin = {
          suffix = "darwin-arm64";
          hash = "sha256-cAIhZppRt4yDWYW0nKZ+Wku6r9tDSmygP50mL3qCaT4=";
        };
      }.${pkgs.system};
    in
    pkgs.stdenvNoCC.mkDerivation {
      pname = "hunk";
      inherit version;
      src = pkgs.fetchurl {
        url = "https://github.com/modem-dev/hunk/releases/download/v${version}/hunkdiff-${bin.suffix}.tar.gz";
        inherit (bin) hash;
      };
      installPhase = ''
        runHook preInstall
        install -Dm755 hunk $out/bin/hunk
        runHook postInstall
      '';
    };
  # Installed from a Python env, so a python sits beside the freehand script as in a uv or pipx
  # install: the freehand skill runs FreeHand's own folder-trust code with it.
  freehandEnv = pkgs.python3.withPackages (_: [ (pkgs.callPackage ./freehand.nix { }) ]);
  # FreeHand on ~/projects/local-llm-mac/bin/omlx-server on toki-mbp. Other hosts reach that loopback port
  # through ssh, because toki-mbp's tailnet address is shared with other people's devices.
  freehandLocal = pkgs.writeShellApplication {
    name = "freehand-local";
    runtimeInputs = [ pkgs.flock pkgs.jq pkgs.openssh ];
    text = ''
      keyfile=projects/local-llm-mac/omlx/state/settings.json
      read_key() { jq -er '.auth.api_key | select(length > 0)'; }
      if [ -n "''${OMLX_API_BASE:-}" ]; then
        base=$OMLX_API_BASE
        : "''${OMLX_API_KEY:?freehand-local: set OMLX_API_KEY for a custom endpoint}"
      elif [ -r "$HOME/$keyfile" ]; then
        base=http://127.0.0.1:8080/v1
        OMLX_API_KEY=''${OMLX_API_KEY:-$(read_key < "$HOME/$keyfile")}
      else
        host=''${OMLX_SSH_HOST:-toki-mbp}
        # shellcheck disable=SC2029 # the relative path is meant to expand here and resolve on the server
        OMLX_API_KEY=''${OMLX_API_KEY:-$(ssh -n "$host" cat "$keyfile" | read_key)}
        # A fixed port, because FreeHand resumes a session at the api_base it saved. Runs share one
        # tunnel and hold its lock shared, so the last run to exit closes it.
        base=http://127.0.0.1:28080/v1
        run=''${XDG_RUNTIME_DIR:-/tmp}/freehand-local-$host
        tunnel() { ssh -S "$run.sock" -O "$1" "$host" 2>/dev/null; }
        exec 9>"$run.lock"
        flock -s 9
        trap 'flock -u 9; if flock -n -x 9; then tunnel exit; fi' EXIT
        # The start lock keeps a run that starts at the same moment from removing a new tunnel's socket.
        (
          flock -x 8
          if ! tunnel check; then
            rm -f "$run.sock"
            # 8>&- 9>&-: the tunnel outlives this run, so it must not hold the locks.
            ssh -M -S "$run.sock" -f -N -o ExitOnForwardFailure=yes -L 127.0.0.1:28080:127.0.0.1:8080 "$host" 8>&- 9>&-
          fi
        ) 8>"$run.start"
      fi
      export OMLX_API_KEY

      model=$(${freehandEnv}/bin/python3 -I -c 'import os, sys
      from freehand import session
      print(session.refresh_models(os.environ["OMLX_API_KEY"], sys.argv[1], "openai-chat")[0]["slug"])' "$base" 2>/dev/null) \
        || { echo "freehand-local: no model server at $base, or it refused the key" >&2; exit 1; }

      # Not exec: on other hosts the EXIT trap closes the tunnel after FreeHand ends.
      ${freehandEnv}/bin/freehand --provider openai-chat --api-base "$base" --model "$model" \
        --api-key-env OMLX_API_KEY "$@"
    '';
  };
in
with pkgs; [
  _1password-cli
  age
  # nixpkgs' build, not a prebuilt binary: `skills get` reads the skill-data it installs beside bin/.
  agent-browser
  agtlog
  awscli2
  ax
  buf
  cachix
  (goBin "claude-statusline")
  curl
  dive
  docker-buildx
  docker-client
  docker-compose
  dyff
  fortune
  (runCommand "freehand" { } "mkdir -p $out/bin && ln -s ${freehandEnv}/bin/freehand $out/bin/")
  freehandLocal
  fzf
  gh
  git
  go
  go-task
  gonzo
  google-cloud-sdk
  hackgen-nf-font
  htop
  hunk
  jq
  jujutsu
  just
  k6
  k9s
  kubeconform
  kubectl
  kubernetes-helm
  kustomize
  kustomize-sops
  lazygit
  lua
  luajitPackages.luarocks
  neovim
  ngrok
  nodejs_24
  omekasy
  opentofu
  postgresql
  ripgrep
  rsync
  (goBin "rule-check")
  skaffold
  sops
  ssm-session-manager-plugin
  textlint
  tree
  tree-sitter
  treefmt
  unzip
  uv
  vegeta
  vim
  wget
  witr
  yq-go
  zip
]
