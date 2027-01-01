# File layout

## Application encryption key

Starting with v0.3.1, new installations encode 32 random bytes as one 44-character standard Base64 line including the final padding character. LF or CRLF at the end is optional. Treat this text as a secret. Base64 is reversible. Never commit it, put it in Compose environment values or print it in logs. Keep an encrypted backup alongside your database backup.

For an existing installation leave the original key in place. The API reads exactly 32 bytes as a legacy binary key before considering text decoding, including any trailing whitespace. To change the representation, upgrade every API instance first. Stop writers, back up both the key and database, encode the original 32 bytes once using a local Base64 encoder, and verify a byte-for-byte round trip before replacing the file. Preserve file permissions and recreate containers to refresh bind mounts. If a legacy mail_key link exists, archive it outside the active secrets directory before switching formats. Restore the original binary file for v0.3.0. Generating a different key makes previously encrypted settings unreadable.

## Key migration

Back up the original key with the database before changing templates. For existing file-based deployments run `sh scripts/init-secrets.sh` from the project root after verifying the original secrets directory. For generated volumes use the updated init service with the original project and original volumes before starting the API. Both initializers preserve an existing mail_key by linking it to app_encryption_key and reject conflicting contents. If the original is missing, restore the backup first.

The [production example](../deploy/production/README.md) uses one Compose file, a local environment, a read-only SQL file, individually mounted secrets and an explicitly named external database volume.

Start with the files you downloaded. A release stores credentials in Docker volumes. A source checkout can use a private directory on the host. Identify your installation before you move or back up anything.

## Release installation

After [downloading the release](install.md#start-on-a-linux-server), keep one directory per instance. The example below includes the optional [Traefik configuration](traefik.md).

```text
rssparrow/
  compose.yaml             Verified release definition
  image.txt                Pinned image reference
  SHA256SUMS               Checksums for the two release files
  .env                     Hostname and non-secret settings
  compose.override.yaml    Optional local proxy settings
  compose.mail.yaml        Optional SMTP configuration
  secrets/
    smtp_password          Only for the optional mail example
```

Docker Compose reads the default override automatically. If you pass an explicit `-f`, list every file in order. Run commands from this directory. The release sets the project name to `rssparrow-quickstart`. Separate directories alone do **not** isolate two copies. For a second instance use a distinct project name, router, hostname and host port. Keep the original project name on upgrades.

## Where the data lives

| Volume | Container path | What to preserve |
| --- | --- | --- |
| pgdata | db → /var/lib/postgresql | PostgreSQL 18 cluster. Use a consistent database backup. |
| db-auth | db → /run/dbinit/db_password | PostgreSQL administrator password. |
| app-auth | db, migrate, api and worker → /run/secrets/app_password | Database login for the application role. |
| api-auth | api → /run/initial | Binary application encryption key and first administrator setup code. |

The one-time init service writes the three credential volumes. Application services mount their credentials read-only. The worker does not need the setup code. The optional SMTP example mounts a separate password file only in the API.

Run these commands to see the resolved project resources without printing secret contents.

```sh
docker compose ls
docker compose config --volumes
docker compose ps -a
docker volume ls --filter label=com.docker.compose.project=rssparrow-quickstart
```

Change the filter if you chose a custom project name. If an existing site unexpectedly shows the first administrator form, stop and check the project and volumes before creating another account.

## Building from source

In a checkout, the root compose.yaml uses host-managed files. The [initialization script](../scripts/init-secrets.sh) creates missing files and preserves existing ones. Run it from the repository root with OpenSSL installed.

```sh
sh scripts/init-secrets.sh
docker compose config -q
```

| Path in the checkout | Purpose |
| --- | --- |
| secrets/db_password | PostgreSQL administrator password |
| secrets/app_password | Application database password |
| secrets/setup_code | First administrator verification |
| secrets/app_encryption_key | 44 Base64 characters on new installs or 32 legacy binary bytes. Preserve the original key. |
| secrets/smtp_password | Empty placeholder until SMTP authentication is configured |
| compose.first-run.yaml | Alternative standalone source stack with generated volumes |
| deploy/quickstart/compose.yaml | Rolling stable registry template |
| compose.oidc.yaml | Optional identity provider overlay for the source stack |

Keep the secrets directory owner-only. The script makes individual files readable to container users inside that private directory. Never commit it, share it with a web server or put live values in copied examples.

## Before moving servers

1. Record the project name, image digest, network names and all Compose inputs.
2. Take a consistent PostgreSQL backup and protect the matching credentials and encryption key in an encrypted backup. Keep recovery keys separately.
3. Restore into an isolated project first. Check sign-in, subscriptions and saved articles before moving traffic.
4. Keep the original volumes until the new instance is verified. Avoid `docker compose down -v` on any instance you want to keep.

Continue to [Compose and Traefik](traefik.md) or [first administrator](first-run.md).
