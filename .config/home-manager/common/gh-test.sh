# Run by gh.nix: which account the wrapper picks, with the repo of either account as the origin.
export HOME=$PWD
for owner in attmcojp motoki317; do
  git init -q "$owner"
  git -C "$owner" remote add origin "git@github.com:$owner/here.git"
done
mkdir none

expect() { # account, directory, arguments of gh
  local want=$1 dir=$2 got
  shift 2
  got=$(cd "$dir" && gh "$@")
  [[ $got == "$want" ]] || { echo "in $dir, gh $* used $got, not $want" >&2; exit 1; }
}
work() { expect toki-attm motoki317 "$@"; expect toki-attm none "$@"; }
own() { expect motoki317 attmcojp "$@"; expect motoki317 none "$@"; }
origin() { expect toki-attm attmcojp "$@"; expect motoki317 motoki317 "$@"; expect active none "$@"; }

work pr view 3 -R attmcojp/x
work pr view 3 -Rattmcojp/x
work pr view 3 --repo=attmcojp/x
work pr list --repo github.com/attmcojp/x
work search prs --owner attmcojp
work repo fork motoki317/x --org attmcojp
work pr comment https://github.com/motoki317/x/pull/3 -R attmcojp/x
work pr view https://github.com/attmcojp/x/pull/3
work pr merge -s -d https://github.com/attmcojp/x/pull/3
work pr review -c https://github.com/attmcojp/x/pull/3 -b https://github.com/motoki317/x
work pr comment -b https://github.com/motoki317/x https://github.com/attmcojp/x/pull/3
work repo view attmcojp/x --json name
work repo list attmcojp --limit 2
work repo clone git@github.com:attmcojp/x.git
work repo edit attmcojp/x --homepage https://github.com/motoki317/x
work api --paginate repos/attmcojp/x/pulls
work api -X POST /repos/attmcojp/x/issues/3/comments -f body=repos/motoki317/x
work api '/orgs/attmcojp/audit-log?per_page=1'
work api orgs/attmcojp
work api https://api.github.com/repos/attmcojp/x
own pr view 3 -R motoki317/x
own api repos/motoki317/x
own repo view motoki317/x

origin pr list
origin pr list -R NixOS/nixpkgs
origin api user
origin pr create --title t --body https://github.com/motoki317/x/pull/3
origin pr create -d -b https://github.com/attmcojp/x
origin pr create --head motoki317/fix --assignee motoki317
origin pr merge 3 --subject https://github.com/attmcojp/x
origin pr close 3 --comment https://github.com/attmcojp/x
origin release create v1 --notes https://github.com/attmcojp/x
origin repo create x --description attmcojp/x --homepage https://github.com/attmcojp/x
origin api graphql -f 'query=mutation{addComment(input:{body:"repos/attmcojp/x owner:\"attmcojp\""}){clientMutationId}}'
