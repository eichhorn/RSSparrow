# Install RSSparrow

The web app and feed hub live on the same server. PostgreSQL holds your library, the worker refreshes subscriptions and the API serves the reader. Each browser has its own offline cache. Native iOS, macOS and Windows clients are planned.

## Choose a deployment

| Goal | Start here |
| --- | --- |
| Reproducible installation | Download the signed-off release files below. The Compose file pins the image digest. |
| Follow stable fixes manually | Use [rolling stable](../deploy/quickstart/compose.yaml). Pull and recreate when ready. |
| Test a beta | Use [beta](../deploy/beta/compose.yaml) after a beta has shipped, with separate storage. |
| Build from source | Check out the release tag. Follow [First administrator](first-run.md) for automatic or host-managed secrets. |
| Contribute or run a disposable guest instance | Use a development revision and [release channels](releases.md). |

See the [file layout](file-layout.md), inspect the [complete release Compose file](compose.md) or follow the [Traefik walkthrough](traefik.md) for a public hostname.

## Start on a Linux server

Use amd64 or arm64, Docker Engine, Compose 2.23.1 or later and an unused port 8080. Check that Docker can reach GHCR and Docker Hub. No GitHub account is required for public images.

```sh
docker compose version
mkdir rssparrow && cd rssparrow
release=https://github.com/eichhorn/RSSparrow/releases/download/v0.3.2.2
for file in compose.yaml image.txt SHA256SUMS; do
  curl -fSLO "$release/$file" || exit 1
done
sha256sum -c SHA256SUMS
```

Continue only if both files pass. To use a public hostname, set the exact HTTPS origin in .env before startup. Keep the port on loopback when the reverse proxy runs on this host.

```sh
docker compose config -q
docker compose run --rm init
docker compose up -d --wait
docker compose ps -a
curl -fsS http://127.0.0.1:8080/healthz
```

Init generates credentials once. Migrate runs to completion. The database, API and worker stay running. The migration container exiting with status zero is expected.

## Claim the instance

For local setup open [127.0.0.1:8080](http://127.0.0.1:8080). From a laptop you can forward the remote loopback port with `ssh -N -L 8080:127.0.0.1:8080 user@server`. If you configured an HTTPS origin, use that address instead. Restrict access until your administrator exists.

If prompted, retrieve the setup code in a private terminal on the Docker host. Never put it in a ticket or URL.

```sh
docker compose run --rm --no-deps --entrypoint cat init /run/initial/setup_code
```

Create your administrator. Test sign-in again in a separate window. Configure mail and recovery before enabling public registration. Add a feed and check its first refresh.

## Reverse proxy

Terminate HTTPS on the proxy, preserve Host, forward the original scheme and strip untrusted forwarding headers. Keep PostgreSQL private. A proxy in a separate container cannot reach the host through its own loopback. Use a dedicated shared frontend network with the API or bind to an address restricted to the proxy. Register the exact login callback at the provider.

## Upgrade without losing your library

Back up first. Keep your existing project name, custom mounts, environment and volumes. For a pinned installation, download the next release in a temporary directory, verify the checksums, compare the Compose files and merge your overrides. For a rolling installation, keep the same channel.

```sh
docker compose pull
docker compose up -d --wait
docker compose ps -a
docker compose logs --tail 60 api worker
```

Check login, feed refresh and saved items. If the schema changed, restore a compatible backup into an isolated project before switching traffic back. Never run down with the volumes flag on a library you want to keep.

## Troubleshooting

- **Connection refused** — Check the bind address, host port, project and API logs. Check migration status before restarting.
- **Setup keeps returning** — Verify the project and database volume. Recreating a container should preserve the administrator.
- **No new stories** — Check worker health, outbound DNS and Feed health. One publisher error does not imply a failed database.
- **Login loops** — Compare the browser address, proxy Host header, origin and exact callback. Check the system clock.
- **Mail missing** — Check TLS mode and domain verification. Test delivery to a controlled address before opening registration.
