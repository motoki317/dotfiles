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
      version = "0.5.0";
      bin = {
        x86_64-linux = {
          suffix = "linux-amd64";
          hash = "sha256-ti4F35RR3eFatyYT8Bj08ODrimPuwrEAGF7aUbklYJI=";
        };
        aarch64-darwin = {
          suffix = "darwin-arm64";
          hash = "sha256-ODZDbJ5uJ+n/D0hVDWP99wWJ2nFCK5cNXkIW89+oAEg=";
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
  # FreeHand on the Qwen4 server that ~/projects/local-llm-mac/bin/qwen4-server runs on the Mac.
  # QWEN4_HOST picks the server (default this host); the key is that server's ~/.config/qwen4-server/api-key.
  freehandLocal = pkgs.writeShellApplication {
    name = "freehand-local";
    text = ''
      host=''${QWEN4_HOST:-127.0.0.1}
      base=''${QWEN4_API_BASE:-http://$host:''${QWEN4_PORT:-8080}/v1}
      keyfile=''${XDG_CONFIG_HOME:-$HOME/.config}/qwen4-server/api-key
      if [ -z "''${QWEN4_API_KEY:-}" ]; then
        if [ ! -r "$keyfile" ]; then
          echo "freehand-local: no API key: put the output of 'qwen4-server api-key' on the server in $keyfile" >&2
          exit 1
        fi
        QWEN4_API_KEY=$(cat "$keyfile")
      fi
      export QWEN4_API_KEY

      # FreeHand takes a model's context window from its model cache, which it fills by itself only for
      # ChatGPT. Fill it from the server, which also names the build that runs. Basalt repeats its
      # OpenAI-shaped list under "models" for Codex, which FreeHand reads as its own shape (no slug), and
      # gives the window as meta.n_ctx.
      model=$(${freehandEnv}/bin/python3 -I -c 'import os, sys
      from freehand import session
      get_json = session.auth.get_json
      def openai_list(url, *args, **kwargs):
          data = get_json(url, *args, **kwargs)
          if isinstance(data, dict) and isinstance(data.get("data"), list):
              data.pop("models", None)
              for m in data["data"]:
                  m.setdefault("context_length", (m.get("meta") or {}).get("n_ctx"))
          return data
      session.auth.get_json = openai_list
      print(session.refresh_models(os.environ["QWEN4_API_KEY"], sys.argv[1], "openai-chat")[0]["slug"])' "$base") \
        || { echo "freehand-local: no model server at $base, or it refused the key" >&2; exit 1; }

      exec ${freehandEnv}/bin/freehand --provider openai-chat --api-base "$base" --model "$model" \
        --api-key-env QWEN4_API_KEY "$@"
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
