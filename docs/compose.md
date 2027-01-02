# Release Compose file

For a provisioned OIDC installation with two domains and host-managed secrets, see the [production Compose file](../deploy/production/compose.yaml) and [migration guide](../deploy/production/README.md). New installations using v0.3.1 or later generate Base64 keys. See the [current template](../deploy/quickstart/compose.yaml).

This is the complete [v0.3.2.5 compose.yaml](https://github.com/eichhorn/RSSparrow/releases/download/v0.3.2.5/compose.yaml). Its digest pins the application image. For installation, [download and verify the release](install.md#start-on-a-linux-server). Keep deployment-specific edits in [a separate override](traefik.md).

## How to read the file

| Section | Responsibility |
| --- | --- |
| x-app and runtime | Shared image, database settings and read-only mounts. YAML anchors reuse them across services. |
| init | Generates missing credentials on explicit request. Run once before starting a new installation. |
| db and create-role | Initializes PostgreSQL and creates a separate application role on a fresh cluster. |
| migrate | Applies schema changes after PostgreSQL becomes healthy, then exits. |
| api | Serves the reader and login on container port 8080. The host binding defaults to loopback. |
| worker | Refreshes subscriptions and reaches publishers through the egress network. |

## compose.yaml

Keep double dollar signs intact. They protect shell variables and SQL delimiters from Compose interpolation.

```yaml
# RSSparrow Stable | New installations only | Docker Compose >= 2.23.1
# Run docker compose run --rm init once, then docker compose up -d.
# Open http://127.0.0.1:8080 locally to create the first administrator.
# Preserve pgdata, app-auth, db-auth and api-auth together.
name: rssparrow-quickstart

x-app: &app
  image: ghcr.io/eichhorn/rssparrow:0.3.2.5@sha256:2ee14271304a29d9da4f236dfa737442e81ff4800fca0e4684b7e4c789637b3d
  read_only: true
  restart: unless-stopped
  cap_drop: [ALL]
  security_opt: ["no-new-privileges:true"]
  environment: &runtime
    PGHOST: db
    PGPORT: "5432"
    PGDATABASE: rssparrow
    PGUSER: rssparrow
    PGSSLMODE: disable
    RSSPARROW_DB_PASSWORD_FILE: /run/secrets/app_password
    RSSPARROW_PRECACHE_DEFAULT: "${RSSPARROW_PRECACHE_DEFAULT:-true}"
    RSSPARROW_OFFLINE_DEFAULT: "${RSSPARROW_OFFLINE_DEFAULT:-true}"
    RSSPARROW_ORIGIN: ${RSSPARROW_ORIGIN:-http://127.0.0.1:8080}
    RSSPARROW_WORKERS: ${RSSPARROW_WORKERS:-3}
  volumes: ["app-auth:/run/secrets:ro"]
  depends_on:
    db:
      condition: service_healthy
    migrate:
      condition: service_completed_successfully
  networks: [backend]

services:
  init:
    profiles: [setup]
    image: postgres:18-alpine
    network_mode: none
    read_only: true
    security_opt: ["no-new-privileges:true"]
    entrypoint: ["/bin/sh", "-ec"]
    command:
      - |
          set -eu
          umask 077
          # Each volume is mounted only by the services that need it.
          generate() {
            test ! -f "$$1" || { test -s "$$1"; return; }
            tmp=$$(mktemp "$$1.XXXXXX")
            if [ "$$2" = base64 ]; then
              head -c 32 /dev/urandom | base64 | tr -d '\n' > "$$tmp"
              test "$$(wc -c < "$$tmp")" -eq 44
            else
              head -c 32 /dev/urandom | od -An -tx1 | tr -d '[:space:]' > "$$tmp"
              test "$$(wc -c < "$$tmp")" -eq 64
            fi
            chmod 444 "$$tmp"
            mv "$$tmp" "$$1"
          }
          generate /run/secrets/app_password hex
          generate /run/dbinit/db_password hex
          if [ -e /run/initial/mail_key ]; then
            test "$$(wc -c < /run/initial/mail_key)" -eq 32
            test -e /run/initial/app_encryption_key || ln /run/initial/mail_key /run/initial/app_encryption_key
            cmp -s /run/initial/mail_key /run/initial/app_encryption_key
          fi
          generate /run/initial/app_encryption_key base64
          key=/run/initial/app_encryption_key
          if [ "$$(wc -c < "$$key")" -ne 32 ]; then
            # Accept one canonical, padded Base64 line with optional LF or CRLF.
            LC_ALL=C awk -v bytes="$$(wc -c < "$$key")" '
              NR != 1 { exit 1 }
              bytes == 46 { sub(/\r$$/, "") }
              length != 44 || /[^A-Za-z0-9+\/=]/ || index($$0,"=") != 44 { exit 1 }
              substr($$0,43,1) !~ /[AEIMQUYcgkosw048]/ { exit 1 }
              END { if (NR != 1) exit 1 }
            ' "$$key" || { echo "Invalid application encryption key" >&2; exit 1; }
          fi
          generate /run/initial/setup_code hex
    volumes:
      - app-auth:/run/secrets
      - db-auth:/run/dbinit
      - api-auth:/run/initial
  db:
    image: postgres:18-alpine
    restart: unless-stopped
    environment:
      POSTGRES_DB: rssparrow
      POSTGRES_USER: postgres
      POSTGRES_PASSWORD_FILE: /run/dbinit/db_password
    configs:
      - source: create-role
        target: /docker-entrypoint-initdb.d/10-rssparrow.sql
    volumes:
      - db-auth:/run/dbinit:ro
      - app-auth:/run/secrets:ro
      - pgdata:/var/lib/postgresql
    healthcheck:
      test: ["CMD", "pg_isready", "-h", "127.0.0.1", "-U", "postgres", "-d", "rssparrow"]
      interval: 5s
      timeout: 4s
      retries: 20
    networks: [backend]

  migrate:
    <<: *app
    command: ["migrate"]
    restart: "no"
    depends_on:
      db:
        condition: service_healthy

  api:
    <<: *app
    environment:
      <<: *runtime
      RSSPARROW_AI_LOCAL_URL: "${RSSPARROW_AI_LOCAL_URL:-}"
      RSSPARROW_APP_ENCRYPTION_KEY_FILE: /run/initial/app_encryption_key
      RSSPARROW_MAIL_KEY_FILE: /run/initial/app_encryption_key # v0.3.0 compatibility
      RSSPARROW_FIRST_RUN: "true"
      RSSPARROW_ADMIN_USER: "${RSSPARROW_ADMIN_USER:-}"
      RSSPARROW_ADMIN_PASSWORD: "${RSSPARROW_ADMIN_PASSWORD:-}"
      RSSPARROW_SETUP_LOOPBACK: "${RSSPARROW_BIND:-127.0.0.1}"
      RSSPARROW_SETUP_CODE_FILE: /run/initial/setup_code
      RSSPARROW_SMTP_ENABLED: "${RSSPARROW_SMTP_ENABLED:-false}"
      RSSPARROW_SMTP_HOST: "${RSSPARROW_SMTP_HOST:-}"
      RSSPARROW_SMTP_MODE: "${RSSPARROW_SMTP_MODE:-starttls}"
      RSSPARROW_SMTP_PORT: "${RSSPARROW_SMTP_PORT:-587}"
      RSSPARROW_SMTP_NAME: "${RSSPARROW_SMTP_NAME:-RSSparrow}"
      RSSPARROW_SMTP_FROM: "${RSSPARROW_SMTP_FROM:-}"
      RSSPARROW_SMTP_REPLY: "${RSSPARROW_SMTP_REPLY:-}"
      RSSPARROW_SMTP_USER: "${RSSPARROW_SMTP_USER:-}"
      RSSPARROW_SMTP_PASSWORD_FILE: /run/initial/smtp_password
    volumes:
      - app-auth:/run/secrets:ro
      - api-auth:/run/initial:ro
    command: ["serve"]
    ports:
      - "${RSSPARROW_BIND:-127.0.0.1}:${RSSPARROW_PORT:-8080}:8080"
    networks: [backend, frontend]
    healthcheck:
      test: ["CMD", "/rssparrow", "health"]
      interval: 10s
      timeout: 5s
      retries: 6

  worker:
    <<: *app
    command: ["worker"]
    networks: [backend, egress]

volumes:
  pgdata:
  db-auth:
  app-auth:
  api-auth:

networks:
  backend:
    internal: true
  frontend:
  egress:

configs:
  create-role:
    content: |
      CREATE ROLE rssparrow LOGIN NOSUPERUSER NOCREATEDB NOCREATEROLE;
      DO $$$$
      BEGIN
       EXECUTE format('ALTER ROLE rssparrow PASSWORD %L', trim(pg_read_file('/run/secrets/app_password')));
      END
      $$$$;
      REVOKE CREATE ON SCHEMA public FROM PUBLIC;
      GRANT USAGE,CREATE ON SCHEMA public TO rssparrow;
```

## Next steps

Check the [volume map](file-layout.md#where-the-data-lives), [configure Traefik](traefik.md) or [create your first administrator](first-run.md).
