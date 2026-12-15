#!/usr/bin/env bash
set -euo pipefail

: "${GITHUB_OUTPUT:?GITHUB_OUTPUT must be set}"
fork=$1
upstream=$2
tag=$3
template=$(cd "$(dirname "$4")" && pwd)/$(basename "$4")

if [[ ! "$tag" =~ ^v(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)$ ]]; then
  echo "Invalid provider release tag: $tag" >&2
  exit 1
fi

branch="upjet-${tag#v}"
if git -C "$fork" remote get-url upstream >/dev/null 2>&1; then
  if [[ "$(git -C "$fork" remote get-url upstream)" != "$upstream" ]]; then
    echo "Existing upstream remote does not match $upstream." >&2
    exit 1
  fi
else
  git -C "$fork" remote add upstream "$upstream"
fi
git -C "$fork" fetch --no-tags upstream "refs/tags/${tag}:refs/tags/${tag}"
remote_branch=$(git -C "$fork" ls-remote --heads origin "refs/heads/${branch}")
if [[ -n "$remote_branch" ]]; then
  git -C "$fork" fetch origin "refs/heads/${branch}:refs/remotes/origin/${branch}"
  git -C "$fork" switch --detach "refs/remotes/origin/${branch}"
  if ! git -C "$fork" merge-base --is-ancestor "$tag" HEAD || ! cmp -s "$template" "$fork/xpprovider/xpprovider.go"; then
    echo "Existing fork branch $branch does not contain the expected release and xpprovider." >&2
    exit 1
  fi
else
  git -C "$fork" switch -c "$branch" "$tag"
  mkdir -p "$fork/xpprovider"
  cp "$template" "$fork/xpprovider/xpprovider.go"
  git -C "$fork" add xpprovider/xpprovider.go
  git -C "$fork" -c user.name='github-actions[bot]' -c user.email='41898282+github-actions[bot]@users.noreply.github.com' commit -m "chore: add xpprovider for $tag"
  git -C "$fork" push origin "HEAD:refs/heads/${branch}"
fi

sha=$(git -C "$fork" rev-parse HEAD)
timestamp=$(TZ=UTC git -C "$fork" show -s --date=format-local:%Y%m%d%H%M%S --format=%cd HEAD)
pseudo_version="v0.0.0-${timestamp}-${sha:0:12}"
echo "pseudo_version=$pseudo_version" >> "$GITHUB_OUTPUT"
