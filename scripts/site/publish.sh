#!/bin/bash
# Keep generated site data on its own branch, with no checkout of main or the prior site.
set -euo pipefail
[[ "$GITHUB_REPOSITORY" == eichhorn/RSSparrow && "$GITHUB_REF" == refs/heads/main ]]
[[ "$GITHUB_EVENT_NAME" =~ ^(workflow_dispatch|workflow_run|push)$ ]]
work=$(mktemp -d "$RUNNER_TEMP/site-git.XXXXXXXX")
trap 'rm -rf -- "$work"' EXIT
git init -q -b site-stable "$work"
cd "$work"
git config user.name 'github-actions[bot]'
git config user.email '41898282+github-actions[bot]@users.noreply.github.com'
git config credential.helper '!gh auth git-credential'
git remote add origin https://github.com/eichhorn/RSSparrow.git
previous=$(git ls-remote --heads origin refs/heads/site-stable)
if [[ -n "$previous" ]]; then
  git fetch -q --no-tags --depth=1 origin refs/heads/site-stable
  [[ "$(git ls-tree -r --name-only FETCH_HEAD)" == version.json ]] || {
    echo "Unexpected files on site-stable. Refusing to replace them." >&2
    exit 1
  }
  git update-ref HEAD FETCH_HEAD
fi

# Keep the generated branch independent of the source tree.
cp "$RUNNER_TEMP/site-output/version.json" .
git add -f -- version.json
if ! git diff --cached --quiet; then
  git commit -qm "Publish stable website data for $GITHUB_SHA"
  git push origin HEAD:refs/heads/site-stable
fi
echo "commit=$(git rev-parse HEAD)" >> "$GITHUB_OUTPUT"
