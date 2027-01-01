# Operating an existing OIDC installation

This example is for a provisioned PostgreSQL 18 instance with two HTTPS origins, a remote Traefik proxy using the published host port and an existing administrator. For a new installation use the [first-run guide](../../docs/first-run.md). The example disables first-run setup. It does not change sign-in policies stored in PostgreSQL.

## Host files

1. Keep compose.yaml, config/init-db.sql and this guide in one directory. Remove any obsolete override from the active directory after merging its settings. Keep the old deployment outside the active directory for rollback.
2. Copy .env.example to .env and restrict it to the operator. Pin RSSPARROW_IMAGE to a tested tag and digest. Set PGDATA_VOLUME to the exact existing external volume. Verify the cluster major version and database role before starting. The SQL file runs only during cluster initialization and assumes the rssparrow application role.
3. Set HOST_IP and HOST_PORT to the interface and port reached by the proxy. The router uses the host port for remote discovery. For a local Docker proxy use container port 8080 instead. Keep ENABLE_ROUTE=false until both hosts, TLS, local login, registration and OIDC group restrictions are checked. Register both exact HTTPS callback URLs ending in /api/v1/oidc/callback. Use a reserved unassigned user group for administrator-only deployments.
4. Create an owner-only secrets directory. Copy the original db_password, app_password, app_encryption_key and oidc_client_secret into it. Add smtp_password, empty when SMTP authentication is unused. Ensure each container can read its assigned files, including UID 65532 for the API. File-backed Compose secrets retain host permissions. Never commit the directory or the deployment environment.
5. The backend is internal. API and worker also use the project frontend for outbound access. Check Docker address pool availability and LAN/VPN overlap before cutover.

## Database bootstrap and key format

PostgreSQL runs config/init-db.sql only when initializing an empty cluster. The read-only mount creates the limited rssparrow login, reads its password from the app_password secret, revokes public schema creation from PUBLIC and grants schema usage and creation to the application role. Editing the file does not update existing roles or rotate their passwords. Application migrations run independently.

Use v0.3.1 or later for [Base64 application keys](../../docs/file-layout.md#application-encryption-key). The v0.3.0 image requires raw binary.

## Migration and rollback

Stop writes and take a PostgreSQL dump. Back up the database, environment, configuration and secrets together in encrypted storage. Verify a restore in an isolated project. Preserve the exact 32 binary bytes of the former mail_key as app_encryption_key. Never generate a replacement on upgrade. The compatibility variable in this example allows the pinned v0.3.0 binary to read the same file.

Run the following only after the previous database container has stopped. Never attach two database servers to one data volume.

```bash
docker compose config -q
docker compose up -d --wait
docker compose ps -a
```

Check migration exit status, API health, worker activity and both hostnames. Verify sign-in and an existing encrypted integration before retiring backups. To roll back a configuration-only move, stop the new stack without deleting volumes and start the previous configuration with the original keys. For a schema change restore the matching pre-upgrade database first.
