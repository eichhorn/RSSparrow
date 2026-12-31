#!/bin/sh
set -eu
# Run only inside the disposable test project.
test "${RSSPARROW_DISPOSABLE:-}" = yes
case "${COMPOSE_PROJECT_NAME:-}" in rssparrow-check-?*) ;; *) exit 1 ;; esac
export RSSPARROW_PORT=18089 RSSPARROW_ORIGIN=http://127.0.0.1:18089
first() { docker compose -p "${COMPOSE_PROJECT_NAME}-first" -f compose.first-run.yaml "$@"; }
trap 'first down --volumes' EXIT
first up --no-build -d --wait --wait-timeout 120
python3 scripts/check-setup.py
first exec -T db psql -U postgres -d rssparrow -Atc "SELECT role FROM users" | grep -qx Admin
first up --no-build -d --wait --wait-timeout 120 --force-recreate --no-deps api
curl -fsS "$RSSPARROW_ORIGIN/api/v1/public" | grep -q '"setup":false'
first down --volumes
export RSSPARROW_ADMIN_USER=operator
RSSPARROW_ADMIN_PASSWORD=$(python3 -c 'import secrets; print(secrets.token_urlsafe(24))')
export RSSPARROW_ADMIN_PASSWORD
first up --no-build -d --wait --wait-timeout 120
first exec -T db psql -U postgres -d rssparrow -Atc "SELECT role FROM users WHERE login='operator'" | grep -qx Admin
curl -fsS "$RSSPARROW_ORIGIN/api/v1/public" | grep -q '"setup":false'
