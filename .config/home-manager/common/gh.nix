# gh keeps one active account per host, so it ignores the attmcojp/ URL split
# that url.insteadOf already applies to SSH keys. This picks the account per call.
# A command on PATH, not a shell function, so that it also reaches shells that
# never read the rc files: scripts and agents' shells.
{ pkgs, lib }:
let
  wrap = gh: pkgs.writeShellScriptBin "gh" ''
    gh=${gh}
    [[ $1 == auth ]] && exec "$gh" "$@"

    owner='(attmcojp|motoki317)'
    url='((https://|ssh://git@|git@)?github\.com[:/])'
    flag="^(-R|--repo|--owner|--org)=?$url?$owner(/|$)"
    case $1 in
      api) positional="^(https://api\.github\.com)?/?(repos|orgs|users)/$owner([/?]|$)" command=(api) ;;
      repo) positional="^$url?$owner(/|$)" command=("''${@:1:2}") ;;
      *) positional="^$url$owner/" command=("''${@:1:2}") ;;
    esac
    # Its help shows "-b, --body text" for a flag with a value, and "-d, --draft[=true|false]" without.
    takes_value() {
      [[ $1 =~ ^--?[A-Za-z-]+$ ]] && "$gh" "''${command[@]}" --help | grep -qE -- "^ +(-., )?$1(, --[a-z-]+)? [^ ]"
    }

    # The repo is a flag, else a positional argument, else the origin. All else is data, such as a PR body, which can
    # link to a repo of the other account.
    repo=
    before=
    for arg; do
      if [[ "$before=$arg" =~ $flag || $arg =~ $flag ]]; then
        repo=''${BASH_REMATCH[0]}
        break
      fi
      if [[ -z $repo && $arg =~ $positional ]]; then
        match=''${BASH_REMATCH[0]}
        takes_value "$before" || repo=$match
      fi
      before=$arg
    done
    if [[ $repo =~ $owner ]]; then repo=github.com/''${BASH_REMATCH[1]}/; fi
    case ''${repo:-$(git remote get-url origin 2>/dev/null)} in
      *[:/]attmcojp/*) account=toki-attm ;;
      *github*) account=motoki317 ;;
      *) exec "$gh" "$@" ;;
    esac
    # Stop rather than fall back to the active account, which may be the other one.
    GH_TOKEN=$("$gh" auth token --user "$account") || exit
    export GH_TOKEN
    exec "$gh" "$@"
  '';

  # Prints the account instead of calling GitHub.
  stub = pkgs.writeShellScript "gh-stub" ''
    [[ ''${*: -1} == --help ]] && exec ${pkgs.gh}/bin/gh "$@"
    if [[ $1 == auth ]]; then echo "$4"; else echo "''${GH_TOKEN:-active}"; fi
  '';
  test = pkgs.runCommand "gh-test" { nativeBuildInputs = [ (lib.hiPrio (wrap stub)) pkgs.git ]; } ''
    source ${./gh-test.sh}
    touch $out
  '';
in
lib.hiPrio ((wrap "${pkgs.gh}/bin/gh").overrideAttrs { inherit test; }) # so that a failing test fails the switch
