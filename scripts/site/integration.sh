#!/bin/bash
# Run only in GitHub CI. The stock n8n instance has loopback but no external network.
set -euo pipefail
[[ "${GITHUB_ACTIONS:-}" == true && "${RUNNER_ENVIRONMENT:-}" == github-hosted ]]
cd "$(dirname "$0")"
name="site-check-${GITHUB_RUN_ID}-${GITHUB_RUN_ATTEMPT}"
cleanup() {
  if [[ $? != 0 ]]; then
    docker logs --tail 18 "$name" 2>&1 | grep -Eiv 'authorization|bearer|token|secret|password|eyJ' | cut -c1-220 || true
  fi
  docker rm -fv "$name" >/dev/null 2>&1 || true
}
trap cleanup EXIT

if [[ ! -s "$RUNNER_TEMP/site-output/version.json" ]]; then
  echo 'Testing the success and failure branches with the offline release fixture.'
  python3 -B deliver.py --manifest "$RUNNER_TEMP/site-fixture"
  mv "$RUNNER_TEMP/site-fixture" "$RUNNER_TEMP/site-output"
fi
# Allow loopback requests only inside this isolated container.
docker run --name "$name" --network none -d \
  --tmpfs /data/rssparrow:rw,nosuid,nodev,noexec,mode=1777 \
  -v "$PWD/workflow.json:/test/workflow.json:ro" -v "$PWD/integration.cjs:/test/integration.cjs:ro" \
  -v "$RUNNER_TEMP/site-output:/verified:ro" \
  -e N8N_RESTRICT_FILE_ACCESS_TO=/data/rssparrow \
  -e N8N_RUNNERS_MODE=internal -e N8N_SSRF_PROTECTION_ENABLED=false \
  -e N8N_DIAGNOSTICS_ENABLED=false -e N8N_VERSION_NOTIFICATIONS_ENABLED=false \
  -e N8N_TEMPLATES_ENABLED=false -e N8N_PERSONALIZATION_ENABLED=false \
  --entrypoint sh n8nio/n8n:2.50.24 -ec \
  'node /test/integration.cjs bootstrap
   n8n import:credentials --input=/tmp/credentials.json
   n8n import:workflow --input=/tmp/workflow.json
   n8n publish:workflow --id=RSSparrowVersion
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
