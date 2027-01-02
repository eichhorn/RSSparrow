#!/bin/bash
# Build website data from existing immutable releases only.
set -euo pipefail
[[ "$GITHUB_REPOSITORY" == eichhorn/RSSparrow ]]
[[ "$GITHUB_REF" == refs/heads/main || "${1:-}" == preview ]]
api="repos/$GITHUB_REPOSITORY"
input="$RUNNER_TEMP/site-input"
version=$(cat VERSION)
tag=v$version

select_release() {
  case "$GITHUB_EVENT_NAME" in
    workflow_dispatch)
      [[ "$REQUESTED" == "$version" ]] || { echo "Choose the published stable version matching the handbook checkout." >&2; exit 1; }
      ;;
    workflow_run|push)
      case "$version" in
        *-*) echo "Ignoring a non-stable checkout."; return ;;
      esac
      ;;
    *) exit 1 ;;
  esac
  node scripts/channel.cjs stable
  mkdir "$input"
  if [[ "$GITHUB_EVENT_NAME" == workflow_run ]]; then
    # The release job may have finished before the public API has caught up.
    [[ -n "$RELEASE_SHA" && "$(gh api "$api/commits/$tag" --jq .sha)" == "$RELEASE_SHA" ]] ||
      { echo "Ignoring a workflow for a different release."; return; }
    echo 'publish=yes' >> "$GITHUB_OUTPUT"
    return
  fi
  gh api "$api/releases/latest" > "$input/release-data.json"
  current=$(jq -er .tag_name "$input/release-data.json")
  if [[ "$current" != "$tag" ]]; then
    if [[ "$GITHUB_EVENT_NAME" == push ]]; then
      echo "This version has not shipped. The stable release workflow will publish its handbook."
      return
    fi
    echo "The latest stable release is $current, expected $tag." >&2
    exit 1
  fi
  jq -e '.draft == false and .prerelease == false and .immutable == true' "$input/release-data.json" >/dev/null
  echo 'publish=yes' >> "$GITHUB_OUTPUT"
}

# GitHub downloads and all public registry aliases must agree. Retry propagation
# delays for up to 15 minutes only while a site publication is in progress.
ready() {
  local asset alias expected token actual
  gh api "$api/releases/latest" > "$input/release-data.json" || return 1
  jq -e --arg tag "$tag" '.tag_name == $tag and .draft == false and .prerelease == false and .immutable == true' \
    "$input/release-data.json" >/dev/null || return 1
  for asset in compose.yaml image.txt SHA256SUMS; do
    curl -fsSL --proto '=https' --proto-redir '=https' --max-time 25 --max-filesize 1048576 \
      "https://github.com/$GITHUB_REPOSITORY/releases/download/$tag/$asset" -o "$input/$asset" || return 1
  done
  node -e "require('./scripts/site-bundle.cjs').verify(process.argv[1], process.argv[2])" "$input" "$version" || return 1
  expected=$(cut -d@ -f2 "$input/image.txt") || return 1
  token=$(curl -fsS --max-time 12 'https://ghcr.io/token?service=ghcr.io&scope=repository:eichhorn/rssparrow:pull' | jq -er .token) || return 1
  for alias in "$version" stable latest; do
    actual=$(curl -fsS --max-time 15 -H "Authorization: Bearer $token" \
      -H 'Accept: application/vnd.oci.image.index.v1+json, application/vnd.docker.distribution.manifest.list.v2+json' \
      "https://ghcr.io/v2/eichhorn/rssparrow/manifests/$alias" | sha256sum | cut -d' ' -f1) || return 1
    [[ "sha256:$actual" == "$expected" ]] || return 1
  done
}
build_site() {
  node scripts/site-bundle.cjs "$input" "$RUNNER_TEMP/site-output"
  python3 -B scripts/site/deliver.py --manifest "$RUNNER_TEMP/site-output"
}

case "${1:-}" in
  preview)
    # A read-only check for proposed site changes. No identity or delivery step.
    mkdir "$input"
    gh api "$api/releases/latest" > "$input/release-data.json"
    [[ "$(jq -er .tag_name "$input/release-data.json")" == "$tag" ]] || exit 0
    ready || { echo 'Existing release could not be independently verified.' >&2; exit 1; }
    build_site
    ;;
  select) select_release ;;
  build)
    node scripts/channel.cjs stable
    until ready; do
      if (( SECONDS >= 900 )); then echo 'Release verification timed out.' >&2; exit 1; fi
      echo 'Retrying release downloads and image checks in 30 seconds.'
      sleep 30
    done
    npm ci --prefix scripts/handbook --ignore-scripts --no-audit --no-fund
    build_site
    [[ "$(gh api "$api/releases/latest" --jq .tag_name)" == "$tag" ]]
    [[ "$(gh api "$api/commits/main" --jq .sha)" == "$GITHUB_SHA" ]] || { echo 'A newer revision is available. Re-run from main.' >&2; exit 1; }
    ;;
  *) exit 2 ;;
esac
