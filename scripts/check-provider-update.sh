#!/usr/bin/env bash
set -euo pipefail

: "${GITHUB_OUTPUT:?GITHUB_OUTPUT must be set}"
tag=$1
current=$2
version_pattern='(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)'
if [[ ! "$tag" =~ ^v${version_pattern}$ || ! "$current" =~ ^${version_pattern}$ ]]; then
  echo "Invalid upstream tag or current provider version." >&2
  exit 1
fi

version=${tag#v}
echo "tag=$tag" >> "$GITHUB_OUTPUT"
echo "version=$version" >> "$GITHUB_OUTPUT"
if [[ "$version" == "$current" || "$(printf '%s\n' "$current" "$version" | sort -V | tail -n 1)" != "$version" ]]; then
  echo "Alpha is already at or newer than $tag."
  echo "update=false" >> "$GITHUB_OUTPUT"
else
  echo "update=true" >> "$GITHUB_OUTPUT"
fi
