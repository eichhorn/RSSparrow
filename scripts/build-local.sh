#!/bin/sh
set -eu
cd "$(dirname "$0")/.."
case "${1:-}" in
 dev) demo=false ;;
 demo) demo=true ;;
 *) echo "Expected dev or demo" >&2; exit 1 ;;
esac
node scripts/check-version.cjs
version=$(node scripts/channel.cjs "$1")
existing=$(docker image ls --quiet "rssparrow:$version")
test -z "$existing" || { echo "Version already built. Advance VERSION first." >&2; exit 1; }
docker build --build-arg DEMO="$demo" -t "rssparrow:$version" .
docker tag "rssparrow:$version" "rssparrow:$1"
