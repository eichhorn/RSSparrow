#!/bin/bash
# Called only by the approved release job. A partial release needs manual review.
set -euo pipefail
[[ "$GITHUB_ACTIONS" == true && "$GITHUB_REPOSITORY" == eichhorn/RSSparrow && "$GITHUB_REF" == refs/heads/main ]]
node scripts/check-version.cjs
version=$(node scripts/channel.cjs "$CHANNEL" publish)
[[ "$version" == "$CONFIRM" ]]
[[ "$(gh api "repos/$GITHUB_REPOSITORY/commits/main" --jq .sha)" == "$GITHUB_SHA" ]]
image=ghcr.io/eichhorn/rssparrow
tag=v$version
case "$CHANNEL" in
 stable) aliases=(stable latest); flags=(--latest) ;;
 beta) aliases=(beta); flags=(--prerelease --latest=false) ;;
 *) exit 1 ;;
esac
# Reject existing or newer versions, including pre-releases. Fail closed on API errors.
tags=$(gh api --paginate "repos/$GITHUB_REPOSITORY/tags?per_page=100" --jq '.[].name')
if [[ "$CHANNEL" == stable ]]; then pattern='^v[0-9]+\.[0-9]+\.[0-9]+$'; else pattern='^v[0-9]+\.[0-9]+\.[0-9]+-beta\.[0-9]+$'; fi
previous=$(echo "$tags" | awk -v p="$pattern" '$0 ~ p' | sort -V | tail -1)
if [[ -n "$previous" ]]; then
 [[ "$previous" != "$tag" && "$(printf '%s\n' "$previous" "$tag" | sort -V | tail -1)" == "$tag" ]]
fi
work=$(mktemp -d)
trap 'rm -rf "$work"; docker logout ghcr.io >/dev/null' EXIT
printf '%s' "$GH_TOKEN" | docker login ghcr.io -u "$GITHUB_ACTOR" --password-stdin
# An auth failure, rate limit or unavailable registry must never count as absence.
token=$(curl -fsS -u "$GITHUB_ACTOR:$GH_TOKEN" 'https://ghcr.io/token?service=ghcr.io&scope=repository:eichhorn/rssparrow:pull,push' | jq -er .token)
absent() {
 local status
 status=$(curl -sS -H "Authorization: Bearer $token" -H 'Accept: application/vnd.oci.image.index.v1+json, application/vnd.docker.distribution.manifest.list.v2+json' -o "$work/status" -w '%{http_code}' "https://ghcr.io/v2/eichhorn/rssparrow/manifests/$version")
 [[ "$status" == 404 ]] && jq -e '.errors[0].code | IN("MANIFEST_UNKNOWN","NAME_UNKNOWN")' "$work/status" >/dev/null
}
absent
docker buildx build --platform linux/amd64,linux/arm64 --sbom=true --provenance=mode=max \
 --label "org.opencontainers.image.source=https://github.com/$GITHUB_REPOSITORY" \
 --label "org.opencontainers.image.revision=$GITHUB_SHA" --label "org.opencontainers.image.version=$version" \
 --label org.opencontainers.image.licenses=AGPL-3.0-only --metadata-file "$work/meta" \
 --output "type=image,name=$image,push-by-digest=true,name-canonical=true,push=true" .
digest=$(jq -er '."containerimage.digest" | select(test("^sha256:[0-9a-f]{64}$"))' "$work/meta")
docker buildx imagetools inspect "$image@$digest" --raw | jq -e '[.manifests[].platform|select(.os=="linux")|.architecture]|sort==["amd64","arm64"]' >/dev/null
absent
# Reserve the Git tag atomically before writing the fixed image tag.
gh api "repos/$GITHUB_REPOSITORY/git/refs" -f ref="refs/tags/$tag" -f sha="$GITHUB_SHA" >/dev/null
docker buildx imagetools create -t "$image:$version" "$image@$digest"
verify() {
 local actual
 actual=$(docker buildx imagetools inspect "$image:$1" --raw | sha256sum | cut -d' ' -f1)
 actual="sha256:$actual"
 [[ "$actual" == "$digest" ]]
}
verify "$version"
folder=quickstart
if [[ "$CHANNEL" == beta ]]; then folder=beta; fi
sed "s|$image:$CHANNEL$|$image:$version@$digest|" "deploy/$folder/compose.yaml" > "$work/compose.yaml"
grep -Fq "$image:$version@$digest" "$work/compose.yaml"
docker compose -f "$work/compose.yaml" config -q
printf '%s:%s@%s\n' "$image" "$version" "$digest" > "$work/image.txt"
(cd "$work"; sha256sum compose.yaml image.txt > SHA256SUMS)
gh release create "$tag" --verify-tag "${flags[@]}" --title "RSSparrow $tag" --generate-notes "$work/compose.yaml" "$work/image.txt" "$work/SHA256SUMS"
for alias in "${aliases[@]}"; do
 docker buildx imagetools create -t "$image:$alias" "$image@$digest"
 verify "$alias"
done
