#!/bin/bash
# Only run in a disposable Actions job. No published ports or persistent state.
set -euo pipefail
[[ "${GITHUB_ACTIONS:-}" == true && "${RUNNER_ENVIRONMENT:-}" == github-hosted ]]
cd "$(dirname "$0")"
docker compose config -q
name="site-check-${GITHUB_RUN_ID}-${GITHUB_RUN_ATTEMPT}"
trap 'docker rm -fv "$name" >/dev/null 2>&1 || true; docker network rm "$name" >/dev/null 2>&1 || true' EXIT
docker network create --internal "$name"
docker build -t "$name" .
docker run --name "$name" --network "$name" --network-alias n8n -d \
  -e N8N_DIAGNOSTICS_ENABLED=false -e N8N_VERSION_NOTIFICATIONS_ENABLED=false \
  -e N8N_TEMPLATES_ENABLED=false -e N8N_PERSONALIZATION_ENABLED=false \
  --entrypoint sh n8nio/n8n:2.50.21 -ec \
  'while [ ! -f /tmp/workflow.json ]; do sleep 1; done
   n8n import:workflow --input=/tmp/workflow.json
   n8n publish:workflow --id=RSSparrowSiteV01
   exec n8n start'
docker cp workflow.json "$name:/tmp/workflow.json"
for attempt in {1..60}; do
  if docker exec "$name" node -e "fetch('http://127.0.0.1:5678/healthz/readiness').then(r=>process.exit(r.ok?0:1))" 2>/dev/null; then
    mkdir -p "$RUNNER_TEMP/site-output"
    docker run --rm --network "$name" --network-alias rssparrow-site \
      -v "$RUNNER_TEMP/site-output:/verified:ro" -v "$PWD:/tests:ro" -w /tests "$name" python3 -B integration.py
    exit 0
  fi
  if [[ "$(docker inspect -f '{{.State.Running}}' "$name")" != true ]]; then break; fi
  sleep 2
done
docker logs --tail 15 "$name"
exit 1
