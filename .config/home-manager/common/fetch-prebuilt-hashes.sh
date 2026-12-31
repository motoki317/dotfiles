#!/usr/bin/env bash
# Set the version of a tool in prebuilt.json, with the hash of each release file:
#   ./fetch-prebuilt-hashes.sh ax 0.1.26
set -euo pipefail

table=$(dirname "$0")/prebuilt.json
tool=${1:-}
version=${2:-}
url=$(jq -er --arg tool "$tool" '.[$tool].url' "$table") && [[ -n $version ]] ||
  { echo "usage: $0 <$(jq -r 'keys | join("|")' "$table")> <version>" >&2; exit 1; }

new=$(jq --arg tool "$tool" --arg version "$version" '.[$tool].version = $version' "$table")
while read -r system platform; do
  file=${url//'{version}'/$version}
  # Hashes the file as it is, as fetchurl does.
  hash=$(nix store prefetch-file --json "${file//'{platform}'/$platform}" | jq -r .hash)
  new=$(jq --arg tool "$tool" --arg system "$system" --arg hash "$hash" '.[$tool][$system].hash = $hash' <<<"$new")
done < <(jq -r --arg tool "$tool" '.[$tool] | to_entries[] | select(.value.platform?) | "\(.key) \(.value.platform)"' "$table")
printf '%s\n' "$new" >"$table"
