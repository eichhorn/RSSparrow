![RSSparrow · A quieter home for your feeds](docs/banner.svg)

[Website](https://rssparrow.app) · [Try the demo](https://demo.rssparrow.app) · [Documentation](https://docs.rssparrow.app) · [Releases](https://github.com/eichhorn/RSSparrow/releases) · [Roadmap](docs/roadmap.md) · [AGPL-3.0](LICENSE)

# RSSparrow · Web & Feed Hub

**v0.3.2.4 · Stable** — Follow RSS and Atom feeds on your own server. A Go worker collects stories in PostgreSQL. Open the web reader on any device and pick up where you left off.

| Build your library | Make time to read | Keep control |
| --- | --- | --- |
| Paste a site URL, discover sources, watch GitHub releases or import OPML. Drag feeds between folders and arrange them in your preferred order. | Filter noise with Smart Rules. Save stories for a train ride, read offline or sync Read later with Instapaper. | Choose local accounts, passkeys or OpenID Connect. Inspect feed health and compare reading time with publishing volume. |

Native iOS, macOS and Windows clients are planned for this same feed hub.

## Install the stable release

Use Docker Engine with Compose v2.23.1 or later on Linux amd64 or arm64. Start in an empty directory on the Docker host. The release asset pins the image digest.

```sh
mkdir rssparrow && cd rssparrow
curl -fSLO https://github.com/eichhorn/RSSparrow/releases/download/v0.3.2.4/compose.yaml
docker compose run --rm init
docker compose up -d --wait
```

Open [the reader](http://127.0.0.1:8080) locally and [create the first administrator](docs/first-run.md). Keep the database and credential volumes together. For a remote server, use an SSH tunnel or configure HTTPS and the exact public origin first.

Prefer rolling updates? Use the [stable template](deploy/quickstart/compose.yaml). Both `stable` and `latest` follow production releases. [Beta](deploy/beta/compose.yaml) is opt-in. Test with separate volumes.

## Configure a source installation

Use one stack per installation. The files below contain complete Compose definitions or overlays. The optional overlays target the primary source stack.

| File | Purpose |
| --- | --- |
| [compose.first-run.yaml](compose.first-run.yaml) | Standalone first-run stack built from local source |
| [compose.yaml](compose.yaml) | Base source stack with host-managed secrets |
| [compose.oidc.yaml](compose.oidc.yaml) | Optional OpenID Connect |
| [compose.ai.yaml](compose.ai.yaml) | Optional provider key bound to one configured endpoint |
| [compose.imap.yaml](compose.imap.yaml) | Optional newsletter inbox |
| [compose.backup.yaml](compose.backup.yaml) | Optional encrypted backup service |
| [deploy/quickstart/compose.yaml](deploy/quickstart/compose.yaml) | Rolling stable registry template |

For the base source stack run `sh scripts/init-secrets.sh`, then `docker compose up --build -d --wait`. Open the primary reader address. The [first-run wizard](docs/first-run.md) creates the first administrator. Public registration is a separate choice. On upgrades, the initialization script fills in missing files without replacing existing credentials. Set `RSSPARROW_ORIGIN` to the exact browser origin when deploying behind an HTTPS proxy. Keep secrets outside version control and verify a restore before upgrading.

[Read later](docs/read-later.md) is local by default. For optional Instapaper export, open **Settings → Reading → Instapaper**. An administrator follows the [one-time setup guide](docs/read-later.md#register-the-application-as-an-administrator) for this installation. Each reader then chooses **Connect** to authorize their own account. The installation communicates directly with Instapaper.

For reverse proxy installations, see the [file layout](docs/file-layout.md) and [Traefik Compose guide](docs/traefik.md).

## Development

Read [Contributing](CONTRIBUTING.md) to prepare a pull request or generate the handbook. The hosted [shared demo source](https://github.com/eichhorn/RSSparrow/tree/demo/0.3.0-16) includes one-click guest access and daily resets. Use sample data only.

- [Local checks and verification](docs/verification.md)
- [Review, release channels and versioning](docs/releases.md)
- [Operator and licensing checklist](docs/notices.md)

Third-party notices are available [for the reader](internal/web/static/notices.txt) and [for the icons](internal/web/static/lucide.txt). Original RSSparrow software is licensed under [GNU AGPL version 3 only](LICENSE) (SPDX AGPL-3.0-only). Copyright © 2027 Martin Eichhorn. Distributed without warranty. Website content and photographs are separate.
