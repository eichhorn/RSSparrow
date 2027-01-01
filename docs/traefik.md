# Docker Compose with Traefik

Publish the web reader at `https://reader.example.org` using an existing Traefik instance on the same Docker host. Only the API joins the proxy network. The database stays on the internal backend.

## Check prerequisites

- Complete the [release download and checksum check](install.md#start-on-a-linux-server). Review the [base Compose file](compose.md). Use the [release layout](file-layout.md#release-installation).
- Point your hostname at Traefik. This example assumes its Docker provider, a TLS entry point named `websecure` and an existing certificate resolver named `letsencrypt`. Substitute your names. If Traefik already supplies a matching certificate, omit the resolver label.
- Attach Traefik to an existing external network, here called `proxy`. Check the actual Docker name below. Keep access restricted until you have claimed the administrator account.

```sh
docker network inspect proxy --format '{{range .Containers}}{{println .Name}}{{end}}'
```

If Traefik runs on another machine, this local bridge cannot reach it. Use a private reachable API endpoint with a firewall rule allowing your proxy and a router defined on that proxy. Preserve Host and the original HTTPS scheme. Keep the database port private.

## Set the environment

Save as `.env` beside compose.yaml. Replace both example hostnames together. Use the exact browser origin without a trailing slash. Leave the loopback binding in place for local health checks.

```ini
READER_HOST=reader.example.org
RSSPARROW_ORIGIN=https://reader.example.org
RSSPARROW_BIND=127.0.0.1
RSSPARROW_PORT=8080
RSSPARROW_WORKERS=3
RSSPARROW_PRECACHE_DEFAULT=true
RSSPARROW_OFFLINE_DEFAULT=false
```

This example preloads unread articles on the server and lets readers opt into device storage. The default installation enables both. See the [configuration reference](configuration.md) for all settings.

## Add the proxy

Save the complete block as `compose.override.yaml`. Compose merges these labels and the extra network with the release file. Keep the backend and frontend networks from the base. If the network is named differently, replace the label value and both network references.

```yaml
services:
  api:
    networks:
      - proxy
    labels:
      traefik.enable: "true"
      traefik.docker.network: proxy
      traefik.http.routers.rssparrow.rule: "Host(`${READER_HOST:?Set READER_HOST in .env}`)"
      traefik.http.routers.rssparrow.entrypoints: websecure
      traefik.http.routers.rssparrow.tls: "true"
      traefik.http.routers.rssparrow.tls.certresolver: letsencrypt
      traefik.http.routers.rssparrow.service: rssparrow
      traefik.http.services.rssparrow.loadbalancer.server.port: "8080"
  db:
    labels:
      traefik.enable: "false"
  worker:
    labels:
      traefik.enable: "false"
  migrate:
    labels:
      traefik.enable: "false"
  init:
    labels:
      traefik.enable: "false"

networks:
  proxy:
    external: true
```

The service port is always the API container port. Changing the host port does not change it. For multiple readers, give each router and service its own name.

## Start and verify

Run init once for a fresh installation. On an existing installation, keep the same project and skip init.

```sh
docker compose config -q
docker compose run --rm init
docker compose up -d --wait
docker compose ps -a
curl -fsS http://127.0.0.1:8080/healthz
curl -fsS https://reader.example.org/healthz
```

Replace the public URL before testing. Both health checks should succeed. Open your HTTPS address and follow [First administrator](first-run.md). HTTPS setup requires the setup code. Retrieve it only in a private terminal.

```sh
docker compose run --rm --no-deps --entrypoint cat init /run/initial/setup_code
```

## Optional SMTP secret

Skip this section if you configure mail through the admin interface. For a file-managed SMTP password, use a private directory outside public content. On a Linux Docker host without user namespace remapping, the API runs as UID 65532. The following Bash example creates a new file without putting the password in shell history. It refuses to overwrite an existing file.

```bash
(
  set -eC
  umask 077
  mkdir -p secrets
  chmod 700 secrets
  read -rsp 'SMTP password: ' smtp
  echo
  test -n "$smtp"
  printf '%s' "$smtp" > secrets/smtp_password
  sudo chown 65532:65532 secrets/smtp_password
)
```

With rootless Docker or remapped users, grant read access to the mapped API identity instead. File-backed secrets are host files, so protect the host and backups. Never paste passwords into labels or .env.

Save the following as `compose.mail.yaml`. Replace the host, authorized sender and account name. The absolute target avoids mounting over the database credentials.

```yaml
services:
  api:
    environment:
      RSSPARROW_SMTP_ENABLED: "true"
      RSSPARROW_SMTP_HOST: smtp.example.org
      RSSPARROW_SMTP_MODE: starttls
      RSSPARROW_SMTP_PORT: "587"
      RSSPARROW_SMTP_NAME: RSSparrow
      RSSPARROW_SMTP_FROM: noreply@example.org
      RSSPARROW_SMTP_USER: noreply@example.org
      RSSPARROW_SMTP_PASSWORD_FILE: /run/smtp_password
    secrets:
      - source: smtp_password
        target: /run/smtp_password

secrets:
  smtp_password:
    file: ./secrets/smtp_password
```

On Linux add the following line to .env so future commands keep all three files active. Use a semicolon on Windows.

```ini
COMPOSE_FILE=compose.yaml:compose.override.yaml:compose.mail.yaml
```

```sh
docker compose config -q
docker compose up -d --wait
```

Send a test to an address you control before enabling signups. Check the [mail settings](configuration.md) if delivery fails.

## Troubleshooting

| Symptom | First check |
| --- | --- |
| Traefik returns 404 | Compare the requested hostname with READER_HOST and check the entry point. |
| Proxy returns 502 or 504 | Confirm both containers share the selected Docker network and Traefik targets port 8080. |
| Certificate warning | Check public DNS, certificate coverage and resolver logs before signing in. |
| Login loops | Compare RSSPARROW_ORIGIN, forwarded scheme, Host and the provider callback. |
| SMTP permission denied | Verify ownership of the mounted file and the container UID. Do not print the password. |

See [Traefik Docker routing](https://doc.traefik.io/traefik/reference/routing-configuration/other-providers/docker/) and [Docker Compose secrets](https://docs.docker.com/compose/how-tos/use-secrets/) for provider-specific options.
