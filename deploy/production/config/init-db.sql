CREATE ROLE rssparrow LOGIN NOSUPERUSER NOCREATEDB NOCREATEROLE;
DO $$
BEGIN
 EXECUTE format('ALTER ROLE rssparrow PASSWORD %L', trim(pg_read_file('/run/secrets/app_password')));
END
$$;
REVOKE CREATE ON SCHEMA public FROM PUBLIC;
GRANT USAGE,CREATE ON SCHEMA public TO rssparrow;
