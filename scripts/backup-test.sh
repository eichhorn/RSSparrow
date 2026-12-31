#!/bin/sh
set -eu
test "${RSSPARROW_DISPOSABLE:-}" = yes
case "${COMPOSE_PROJECT_NAME:-}" in rssparrow-check-?*) ;; *) exit 1 ;; esac
backup_compose(){ docker compose -f compose.yaml -f compose.backup.yaml "$@"; }
backup_sql(){ docker compose exec -T db psql -X -v ON_ERROR_STOP=1 -At -U postgres -d rssparrow -c "$1"; }
backup_compose build backup
backup_sql "UPDATE backup_plan SET requested=true"
backup_compose up -d --no-deps backup
backup_compose up -d --wait --no-deps --no-build api
trap 'backup_compose stop backup; backup_compose rm -f backup' EXIT
for i in $(seq 1 30); do
 name=$(backup_sql "SELECT filename FROM backup_runs WHERE status='verified' ORDER BY id DESC LIMIT 1")
 [ -n "$name" ] && break
 sleep 2
done
test -n "$name"
backup_sql 'CREATE DATABASE rssparrow_restore_test OWNER rssparrow'
backup_compose run --rm --no-deps -T -e PGDATABASE=rssparrow_restore_test backup restore "$name"
docker compose exec -T db psql -U postgres -d rssparrow_restore_test -Atc 'SELECT count(*)>0 FROM users' |grep -qx t
if backup_compose run --rm --no-deps -T -e PGDATABASE=rssparrow_restore_test backup restore "$name"; then
 echo "Non-empty destination accepted" >&2
 exit 1
fi
