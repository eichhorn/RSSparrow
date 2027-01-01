#!/bin/bash
# Exercise the direct workflow inside one stock n8n process in Actions only.
set -euo pipefail
[[ "${GITHUB_ACTIONS:-}" == true && "${RUNNER_ENVIRONMENT:-}" == github-hosted ]]
cd "$(dirname "$0")"
name="site-check-${GITHUB_RUN_ID}-${GITHUB_RUN_ATTEMPT}"
nodes=$(mktemp -d "$RUNNER_TEMP/n8n-extension.XXXXXXXX")
cleanup() {
  if [[ $? != 0 ]]; then
    docker logs --tail 18 "$name" 2>&1 | grep -Eiv 'authorization|bearer|token|secret|password|eyJ' | cut -c1-220 || true
  fi
  docker rm -fv "$name" >/dev/null 2>&1 || true
  rm -rf -- "$nodes"
}
trap cleanup EXIT

# Stub only the two network boundaries, in a temporary copy. The private key
# exists only in the test driver's memory. No port or external network is used.
cp RssparrowPublish.node.js publish.cjs render.cjs identity.cjs "$nodes/"
cat >> "$nodes/identity.cjs" <<'JS'

const fetch = async url => {
  if (url !== 'https://token.actions.githubusercontent.com/.well-known/jwks') throw Error('Unexpected request')
  return new Response(require('node:fs').readFileSync('/tmp/issuer.json'))
}
JS
cat >> "$nodes/publish.cjs" <<'JS'

checkLive = async directory => {
  const fs = require('node:fs')
  const active = fs.realpathSync('/data/rssparrow/current')
  if (fs.realpathSync(directory) !== active) throw Error('Snapshot not active')
  fs.accessSync(active + '/release.json')
  fs.accessSync(active + '/docs/index.html')
}
JS
chmod 755 "$nodes"
mkdir -p "$RUNNER_TEMP/site-output"
docker run --name "$name" --network none -d \
  --tmpfs /data/rssparrow:rw,nosuid,nodev,noexec,mode=1777 \
  -v "$nodes:/opt/n8n/rssparrow:ro" -e N8N_CUSTOM_EXTENSIONS=/opt/n8n/rssparrow \
  -v "$PWD/workflow.json:/test/workflow.json:ro" -v "$PWD/integration.cjs:/test/integration.cjs:ro" \
  -v "$RUNNER_TEMP/site-output:/verified:ro" \
  -e N8N_DIAGNOSTICS_ENABLED=false -e N8N_VERSION_NOTIFICATIONS_ENABLED=false \
  -e N8N_TEMPLATES_ENABLED=false -e N8N_PERSONALIZATION_ENABLED=false \
  --entrypoint sh n8nio/n8n:2.50.21 -ec \
  'node /test/integration.cjs bootstrap
   n8n import:workflow --input=/test/workflow.json
   n8n publish:workflow --id=RSSparrowSiteV01
   exec n8n start'
for attempt in {1..60}; do
  if docker exec "$name" node -e "fetch('http://127.0.0.1:5678/healthz/readiness').then(r=>process.exit(r.ok?0:1))" 2>/dev/null; then
    docker exec "$name" node /test/integration.cjs exercise
    exit 0
  fi
  if [[ "$(docker inspect -f '{{.State.Running}}' "$name")" != true ]]; then break; fi
  sleep 2
done
exit 1
