#!/bin/sh
# Local, non-publishing checks. Never connect these tests to a live database.
set -eu
cd "$(dirname "$0")/.."
unset RSSPARROW_TEST_DB RSSPARROW_TEST_FIRST_RUN RSSPARROW_TEST_INSTAPAPER RSSPARROW_TEST_INSTAPAPER_OAUTH
for file in scripts/*.sh; do case "$file" in *publish.sh) bash -n "$file";; *) sh -n "$file";; esac; done
for file in internal/web/static/*.js scripts/*.cjs browser/*.mjs; do node --check "$file"; done
for file in scripts/check-version.cjs scripts/*-test.cjs scripts/versions.cjs scripts/push.cjs; do node "$file"; done
python3 -B scripts/mailbox_test.py
unformatted=$(gofmt -l cmd internal)
if [ -n "$unformatted" ]; then
 printf 'Run gofmt on these files\n%s\n' "$unformatted" >&2
 exit 1
fi
go mod verify
go vet -mod=readonly ./...
go test -count=1 -mod=readonly ./...
