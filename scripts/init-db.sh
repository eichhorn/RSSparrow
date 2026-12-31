#!/bin/sh
set -eu
# Called only by the official PostgreSQL entrypoint on an empty data directory.
psql -v ON_ERROR_STOP=1 -U "$POSTGRES_USER" -d "$POSTGRES_DB" <<'SQL'
CREATE ROLE rssparrow LOGIN NOSUPERUSER NOCREATEDB NOCREATEROLE;
DO $$
BEGIN
 EXECUTE format('ALTER ROLE rssparrow PASSWORD %L', trim(pg_read_file('/run/secrets/app_password')));
END
$$;
REVOKE CREATE ON SCHEMA public FROM PUBLIC;
GRANT USAGE,CREATE ON SCHEMA public TO rssparrow;
SQL
