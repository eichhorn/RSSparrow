# Configuration reference

## Application encryption key

Starting with v0.3.1, use `RSSPARROW_APP_ENCRYPTION_KEY_FILE`. The v0.3.0 image requires `RSSPARROW_MAIL_KEY_FILE`. Both variables can point to the same file during a rolling upgrade. The new name takes precedence. An unreadable or malformed explicitly selected key fails instead of falling back.

The key protects stored credentials including SMTP settings, Instapaper tokens, AI keys and TOTP secrets. Preserve the complete key file in its original format. A database dump alone cannot recover these values. See [key migration](file-layout.md#key-migration).

Use a .env next to Compose for non-secret substitutions. A variable reaches a container only when its service passes it through. Check the exact file for your channel. Run `docker compose config -q` and recreate affected services after changes. Keep rendered configuration private.

```ini
RSSPARROW_ORIGIN=https://reader.example.org
RSSPARROW_BIND=127.0.0.1
RSSPARROW_PORT=8080
RSSPARROW_WORKERS=3
```

For a worked example, see [Compose and Traefik](traefik.md) with an optional [SMTP secret](traefik.md#optional-smtp-secret). A nonempty RSSPARROW_SMTP_HOST makes the environment authoritative for mail settings.

## Deployment and service

| Variable | Meaning |
| --- | --- |
| RSSPARROW_ORIGIN | Canonical browser origin including scheme and nonstandard port. Quickstart defaults to http://127.0.0.1:8080. |
| RSSPARROW_BIND / RSSPARROW_PORT | Host interface and port. Container listens on 8080. Changing a host port also requires checking the origin. |
| RSSPARROW_ADDITIONAL_ORIGIN | Optional second trusted origin for the same data. Requires explicit API environment wiring. |
| RSSPARROW_DEMO_ORIGIN | Additional origin served at /demo. Shares data. This routing option never activates guest resets. |
| RSSPARROW_IMAGE / RSSPARROW_MAINTENANCE_IMAGE | Source Compose image names for the app and backup utility. The pinned release uses a literal reference. |
| RSSPARROW_WORKERS | Feed refresh concurrency, 1 to 16. Begin at 3 and check publisher errors before increasing. |
| RSSPARROW_PRECACHE_DEFAULT | Default server preloading for unread articles, true. |
| RSSPARROW_OFFLINE_DEFAULT | Default device copies, true. Consider false on shared computers. Existing preferences take precedence. |
| RSSPARROW_BROWSER | The [optional Compose overlay](browser.md) sets this to 1 on the API and connects it to the isolated browser and gateway for full-text cookie previews. Leave unset for manual entry only. |
| PGHOST / PGPORT | PostgreSQL endpoint, db and 5432 on the internal network. |
| PGDATABASE / PGUSER | Database and application role, normally rssparrow. The guest database is reserved. |
| PGSSLMODE | Bundled isolated network uses disable. Use certificate verification with remote PostgreSQL. |
| POSTGRES_DB / POSTGRES_USER / POSTGRES_PASSWORD_FILE | Database container initialization only. Keep the bootstrap administrator separate from the runtime role. |
| RSSPARROW_DB_PASSWORD_FILE | Application role password file mounted on database clients. Replacing a file alone does not rotate a PostgreSQL role. |
| RSSPARROW_APP_ENCRYPTION_KEY_FILE | Persistent [application key](file-layout.md#application-encryption-key) (44 Base64 characters or 32 legacy binary bytes) for protected settings. Back up with the database and restrict access. |

## Bootstrap

| Variable | Purpose |
| --- | --- |
| RSSPARROW_FIRST_RUN | Enable the local setup wizard on an unclaimed instance. Disabling it requires another provisioning route. |
| RSSPARROW_SETUP_LOOPBACK | Derived from the bind address. Only use the loopback exemption for genuinely local setup. |
| RSSPARROW_SETUP_CODE / RSSPARROW_SETUP_CODE_FILE | Operator proof for remote setup. Prefer the generated file. |
| RSSPARROW_ADMIN_USER / RSSPARROW_ADMIN_USER_FILE | Optional initial administrator login. Supply the matching password for unattended initialization. |
| RSSPARROW_ADMIN_PASSWORD / RSSPARROW_ADMIN_PASSWORD_FILE | Bootstrap only. Prefer a mounted file and remove bootstrap inputs after setup. |
| RSSPARROW_GUEST_PASSWORD / RSSPARROW_GUEST_PASSWORD_FILE | Disposable demo guest only. Use a separate database, project and credential volumes. |

## Identity and mail

For source deployments add [the OIDC overlay](../compose.oidc.yaml) with `docker compose -f compose.yaml -f compose.oidc.yaml up -d --build`. Use the same file set for later commands. The standalone release can use the administration screens. Keep a working administrator session while testing.

| Variable | Purpose |
| --- | --- |
| RSSPARROW_OIDC_ISSUER | Exact discovery issuer. Callback is the browser origin plus /api/v1/oidc/callback. |
| RSSPARROW_OIDC_CLIENT_ID / RSSPARROW_OIDC_SECRET_FILE | Confidential client identifier and mounted client secret. |
| RSSPARROW_OIDC_USER_GROUP / RSSPARROW_OIDC_ADMIN_GROUP | Group claims for users and administrators. Overlay defaults to app-rssparrow-user and app-rssparrow-admin. |
| RSSPARROW_OIDC_PROVISION | true permits provisioning at sign-in in the overlay. Verify both group mappings. |
| RSSPARROW_SMTP_HOST / RSSPARROW_SMTP_ENABLED | A host selects environment-managed mail. Set enabled to true to send. Otherwise configure Mail delivery in Settings. |
| RSSPARROW_SMTP_MODE / RSSPARROW_SMTP_PORT | starttls with 587 by default. Use tls with the implicit TLS port from your provider. |
| RSSPARROW_SMTP_FROM / RSSPARROW_SMTP_NAME / RSSPARROW_SMTP_REPLY | Authorized sender address, display name (RSSparrow) and optional reply address. |
| RSSPARROW_SMTP_USER / RSSPARROW_SMTP_PASSWORD_FILE | Authentication user and matching password file. Mount the file before enabling credentials. |
| RSSPARROW_SIGNUP_OPERATOR / RSSPARROW_SIGNUP_CONTACT | Operator name and contact for the signup form. |
| RSSPARROW_SIGNUP_NOTICE / RSSPARROW_SIGNUP_LEGAL / RSSPARROW_SIGNUP_PRIVACY | Signup notice and links for this installation. Configure API environment explicitly. |

## Optional services

| Variable | Purpose |
| --- | --- |
| RSSPARROW_IMAP_OWNER | Numeric account ID for the managed newsletter mailbox. |
| RSSPARROW_IMAP_HOST / RSSPARROW_IMAP_PORT | Mailbox server, normally TLS on 993. |
| RSSPARROW_IMAP_USER / RSSPARROW_IMAP_PASSWORD_FILE | Dedicated mailbox login and mounted password. |
| RSSPARROW_IMAP_FOLDER | Folder to import, defaults to INBOX. See [IMAP overlay](../compose.imap.yaml). |
| RSSPARROW_AI_LOCAL_URL | Explicit local provider base URL. Leave empty unless required. |
| RSSPARROW_AI_KEY_URL / RSSPARROW_AI_KEY_FILE | Bind the key to one provider base URL. See [AI overlay](../compose.ai.yaml). |

## Secret storage and recovery

Quickstart creates app-auth, db-auth and api-auth volumes alongside pgdata. Preserve their names and back them up together. A source installation uses `sh scripts/init-secrets.sh` and host files under secrets/. Keep credentials out of Git, logs and support bundles. A file setting refers to a path inside the container. Mount only the needed file read-only on the consuming service.

The [backup overlay](../compose.backup.yaml) adds a maintenance container, archives and a separate backup-key volume. Run it with the base source Compose file. Configure a schedule under Backups, request a backup and inspect the verification result. Keep an independent protected copy of the key and an off-host archive. Test a restore into an empty database. A database export does not include browser caches or Docker secrets.
