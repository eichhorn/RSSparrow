# Stable website delivery

This is publishing infrastructure for the RSSparrow website and handbook. Reader installations do not need this stack. The publisher has no application, database, Docker socket or repository write access.

## Decision and triggers

Keep the pages static. GitHub Actions creates one verified bundle. An authenticated request starts an n8n workflow which stages the bundle and switches both sites together. There is no scheduled check for releases. A reader visiting a page needs no JavaScript or GitHub request to see the correct version.

- The site job follows a successful **Publish approved release** run on main. It checks the source repository, workflow, tag commit and channel. Previews and drafts cannot update stable.
- Changes to the handbook, website workflow or bundle builder on main also refresh the current documentation if VERSION matches the latest immutable release. Changes for a future version stay unpublished.
- **Publish stable website and handbook** can be run manually on main with the current stable version without its leading v. This is the recovery and repeat-test path. It creates no tag, release, image or alias.
- A pull request has no deployment step. It checks the existing public downloads when VERSION matches and runs the import and execution test on a temporary, internal Docker network.

## Sources and validation

The latest immutable GitHub release supplies the tag, timestamp, URLs and checksums. The job compares all downloaded bytes to their asset digests, verifies SHA256SUMS, and compares the pinned image with the version, stable and latest manifests. On publication it retries propagation delays every 30 seconds for up to 15 minutes. A new source revision or a changed stable release stops delivery.

The installer, version badges, download links, roadmap and public release.json all use the same release metadata. The handbook is generated from the matching main checkout with the published Compose file and release path inserted in an isolated copy. The renderer verifies code examples, links and version stamps. A version-matched docs/site-highlight.json is optional. Otherwise the first matching roadmap or changelog entry supplies the highlight. Review the allowlists in render.py when adding pages or static file types. A new installation command format requires coordinated changes to the builder and receiver.

## Trust boundary

Only the website job has GitHub OIDC permission. The audience binds the HTTPS endpoint to the SHA-256 digest of the exact request. The receiver checks the issuer, signature, repository and owner IDs, main workflow revision, runner, event, time and one-use token identifier. It forwards only a short-lived random ticket to n8n. The next ticket is bound to the same execution. The receiver accepts no remote command, destination, archive path or arbitrary template. Execution payload storage is disabled in this workflow.

The bundled Compose file is for a dedicated site receiver. Provide SITE_ROOT as a directory outside the web root, SITE_UID and SITE_GID as its unprivileged owner, and SITE_NETWORK as the existing network shared with n8n and the web server. The only writable bind mount is SITE_ROOT. No host port is published. Never give the workflow access to the Docker socket or the website parent directory.

## Initial setup and recovery

1. Preserve the existing site outside the receiver mount. Copy its public files and docs subdirectory into SITE_ROOT/site-start and set a relative current symlink to site-start. The web server must be able to follow a link to current within its own read-only volume. Check file counts and compare every file before changing the serving path.
2. Validate Compose and build the receiver locally. Import workflow.json as an inactive draft after checking its ID is unused. Verify the Docker DNS names, publish the workflow and check its production webhook on the internal network.
3. Adapt nginx.location to the existing site prefix. Forward just the exact POST route to /notify. Keep /stage and /activate internal. Test the configuration before reload. An unsigned request must return 401.
4. Trigger the website job for the already published stable version. Verify the GitHub job receipt and receiver log, the public release.json and both public sites. Keep the previous site copy until verified.

The receiver locks the entire update. It refuses older runs, damaged bundles, mismatched image pins and downgrades. It switches a single relative symlink and checks the public HTML, metadata, style and script bytes over HTTPS. Failed checks restore the previous snapshot. Startup recovers an interrupted switch using a journal. Keep the bootstrap and up to three preceding snapshots. After an interruption check the active pointer and retry only the website workflow. Disable the exact ingress route before manual recovery.

## Verification

Run the following checks from the repository root with Python 3.11 or newer, PyJWT with cryptography, Node, Bash and jq available.

```sh
npm ci --prefix scripts/handbook --ignore-scripts --no-audit --no-fund
node scripts/site-bundle-test.cjs
python3 -B -m unittest discover -s scripts/site -p '*test*.py' -v
docker compose -f scripts/site/compose.yaml config -q
```

The additional pull request exercise uses a temporary signing key, the public bundle when available and a disposable n8n instance. It checks both callbacks and rejects unsigned, modified and replayed requests. It does not validate production routing or the live GitHub issuer. Those checks require the separate signed delivery from main.
