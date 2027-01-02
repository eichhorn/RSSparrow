#!/bin/sh
# Local, isolated container suite. Does not publish artifacts or invoke GitHub.
set -eu
cd "$(dirname "$0")/.."
if [ "${RSSPARROW_DISPOSABLE:-}" != yes ]; then
 echo "To run the disposable container suite, set RSSPARROW_DISPOSABLE=yes." >&2
 exit 1
fi
# Do not read deployment overrides, credentials or bind mounts from this checkout.
work=$(mktemp -d "${TMPDIR:-/tmp}/rssparrow-ci.XXXXXXXX")
trap 'rm -rf "$work"' EXIT
cp -R Dockerfile .dockerignore go.mod go.sum cmd internal scripts docs deploy LICENSE VERSION CHANGELOG.md compose*.yaml "$work/"
mkdir "$work/browser"
cp browser/*.mjs "$work/browser/"
cd "$work"
unset COMPOSE_FILE COMPOSE_PROFILES COMPOSE_ENV_FILES
export COMPOSE_PROJECT_NAME="rssparrow-check-$(openssl rand -hex 8)"
export RSSPARROW_BIND=127.0.0.1 RSSPARROW_PORT=8080 RSSPARROW_ORIGIN=http://localhost:8080
export RSSPARROW_IMAGE="$COMPOSE_PROJECT_NAME:local"
export RSSPARROW_MAINTENANCE_IMAGE="$COMPOSE_PROJECT_NAME:maintenance"
unset RSSPARROW_ADMIN_USER RSSPARROW_ADMIN_PASSWORD RSSPARROW_ADMIN_USER_FILE RSSPARROW_ADMIN_PASSWORD_FILE
unset RSSPARROW_SMTP_HOST RSSPARROW_SMTP_ENABLED RSSPARROW_ADDITIONAL_ORIGIN RSSPARROW_DEMO_ORIGIN
sh scripts/init-secrets.sh
docker compose config -q
for variant in quickstart beta dev demo; do docker compose -f "deploy/$variant/compose.yaml" config -q; done
RSSPARROW_OIDC_ISSUER=https://issuer.example.org RSSPARROW_OIDC_CLIENT_ID=reader RSSPARROW_OIDC_USER_GROUP=reserved docker compose --env-file deploy/production/.env.example -f deploy/production/compose.yaml config -q
docker compose -f compose.first-run.yaml config -q
docker compose -f compose.yaml -f compose.backup.yaml config -q
# Render only. These documentation ranges never become Docker networks.
for module in browser/*.mjs; do node --check "$module"; done
RSSPARROW_BROWSER_IMAGE="$COMPOSE_PROJECT_NAME:browser" \
  RSSPARROW_BROWSER_SUBNET=192.0.2.0/29 RSSPARROW_BROWSER_EGRESS_SUBNET=192.0.2.8/29 \
  docker compose -f compose.yaml -f compose.browser.yaml config --format json | node browser/compose-test.mjs
RSSPARROW_IMAP_OWNER=1 RSSPARROW_IMAP_HOST=mail.invalid RSSPARROW_IMAP_USER=reader docker compose -f compose.yaml -f compose.imap.yaml config -q
RSSPARROW_AI_KEY_URL=https://api.openai.com/v1 docker compose -f compose.yaml -f compose.ai.yaml config -q
RSSPARROW_OIDC_ISSUER=https://issuer.example.org RSSPARROW_OIDC_CLIENT_ID=reader docker compose -f compose.yaml -f compose.oidc.yaml config -q
cleanup() {
 docker compose -f compose.yaml -f compose.backup.yaml down --volumes --remove-orphans || true
 docker image rm "$RSSPARROW_IMAGE" "$RSSPARROW_MAINTENANCE_IMAGE" "$COMPOSE_PROJECT_NAME:test" >/dev/null 2>&1 || true
 cd /
 rm -rf "$work"
}
trap cleanup EXIT
docker build --target build -t "$COMPOSE_PROJECT_NAME:test" .
docker build -t "$RSSPARROW_IMAGE" .
docker compose up -d --wait db
# Each suite receives an isolated database, including a clean first-claim path.
test_database() {
  docker run --rm --network "${COMPOSE_PROJECT_NAME}_backend" \
    -v "$PWD/secrets/app_password:/run/secrets/app_password:ro" \
    -e "$1=yes" -e PGHOST=db -e PGPORT=5432 -e PGDATABASE="$2" \
    -e PGUSER=rssparrow -e PGSSLMODE=disable -e RSSPARROW_DB_PASSWORD_FILE=/run/secrets/app_password \
    -e CGO_ENABLED=0 "$COMPOSE_PROJECT_NAME:test" go test -mod=readonly -count=1 -v -run "$3" "$4"
}
case "$(cat VERSION)" in
  *-dev.*)
    docker compose exec -T db createdb -U postgres -O rssparrow rssparrow_demo
    docker run --rm --network "${COMPOSE_PROJECT_NAME}_backend" \
      -v "$PWD/secrets/app_password:/run/secrets/app_password:ro" \
      -e RSSPARROW_TEST_DEMO=yes -e PGHOST=db -e PGPORT=5432 -e PGDATABASE=rssparrow_demo \
      -e PGUSER=rssparrow -e PGSSLMODE=disable -e RSSPARROW_DB_PASSWORD_FILE=/run/secrets/app_password \
      -e CGO_ENABLED=0 "$COMPOSE_PROJECT_NAME:test" go test -tags demo -count=1 -run TestDisposableDemo ./internal/web
    ;;
esac
docker compose exec -T db createdb -U postgres -O rssparrow rssparrow_first_test
docker compose exec -T db createdb -U postgres -O rssparrow rssparrow_export_test
docker compose exec -T db createdb -U postgres -O rssparrow rssparrow_oauth_test
test_database RSSPARROW_TEST_INSTAPAPER_OAUTH rssparrow_oauth_test '^TestInstapaperOAuthPostgreSQL$' ./internal/web
test_database RSSPARROW_TEST_FIRST_RUN rssparrow_first_test '^TestPostgreSQLFirstRun$' ./internal/web
test_database RSSPARROW_TEST_INSTAPAPER rssparrow_export_test '^TestInstapaperPostgreSQL$' ./internal/web
docker compose exec -T db createdb -U postgres -O rssparrow rssparrow_integration_test
test_database RSSPARROW_TEST_DB rssparrow_integration_test '.' ./...
docker compose up --no-build -d --wait --wait-timeout 120
curl -fsS http://localhost:8080/healthz
curl -fsS http://localhost:8080/ | grep -q RSSparrow
docker compose ps --status running --services | grep -qx worker
sh scripts/first-run-test.sh
export RSSPARROW_UI_TEST_PASSWORD=$(openssl rand -hex 24)
printf "%s\n" "$RSSPARROW_UI_TEST_PASSWORD" | docker compose exec -T api /rssparrow user uitest Admin
sh scripts/backup-test.sh
node scripts/check-version.cjs
for file in scripts/*-test.cjs; do node "$file"; done
node scripts/versions.cjs
node scripts/push.cjs
python3 -B scripts/mailbox_test.py
npm install --ignore-scripts --no-save --no-audit --no-fund --prefix "$work/reader" playwright-core@1.58.2
NODE_PATH="$work/reader/node_modules" node scripts/browser.cjs
NODE_PATH="$work/reader/node_modules" node scripts/feed-drag-browser.cjs
NODE_PATH="$work/reader/node_modules" node scripts/feed-visit-browser.cjs
