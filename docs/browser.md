# Full-text cookie preview

The optional [Compose overlay](../compose.browser.yaml) adds an interactive Chromium preview to **Full-text cookies**. A reader can choose the publisher's cookie settings and test a public article before saving the preferences. Without this overlay, the manual preference fields remain available.

## Enable on an existing installation

Use the overlay and browser source from the same revision as the installed reader. The base stack must already be running with a persistent [application encryption key](file-layout.md#application-encryption-key). The additional services have no published ports and need no database credentials.

From the checked-out release, build the local browser image. This build uses the Node.js image, Alpine packages and the locked Playwright Core dependency. The public RSSparrow repository also works as an anonymous Docker build context. Pass the full Git commit in the fragment, followed by `:browser`.

```sh
revision=$(git rev-parse HEAD)
export RSSPARROW_BROWSER_IMAGE=local/rssparrow-browser:$revision
docker build --pull -t "$RSSPARROW_BROWSER_IMAGE" ./browser
```

Place the overlay next to the active Compose file. Keep any existing overrides and the original Compose project name. Store the following settings in the installation's environment so future recreations retain the same configuration.

| Variable | Value |
| --- | --- |
| RSSPARROW_IMAGE | The exact installed API image. For a pinned release, use the complete reference from the verified image.txt. A source build defaults to rssparrow:local. |
| RSSPARROW_BROWSER_IMAGE | The local image tag built above. Compose never pulls this image. |
| RSSPARROW_BROWSER_SUBNET | An unused private IPv4 subnet for Chromium and the gateway. A /29 is sufficient. |
| RSSPARROW_BROWSER_EGRESS_SUBNET | A different unused private IPv4 subnet for gateway egress. A /29 is sufficient. |

Check both subnets against Docker networks and host, LAN and VPN routes. The two ranges must be disjoint. The overlay requires explicit subnets to avoid automatic allocation on busy hosts.

These commands assume a base file named compose.yaml and no other overrides. Include any existing overrides before compose.browser.yaml in every command. Start the browser first to initialize ownership of the socket volume. Recreate only the API to mount it.

```sh
docker compose -f compose.yaml -f compose.browser.yaml config -q
docker compose -f compose.yaml -f compose.browser.yaml up -d --no-deps --no-build --pull never --wait gateway browser
docker compose -f compose.yaml -f compose.browser.yaml exec -T browser node health.mjs
docker compose -f compose.yaml -f compose.browser.yaml up -d --no-deps --no-build --pull never --wait api
```

Keep the overlay in the file list for future deployments. For example, on Linux with only these two files, set `COMPOSE_FILE=compose.yaml:compose.browser.yaml` in the installation's environment. Rebuild the local image for browser updates, redeploy it and keep the gateway image aligned with the API on upgrades.

## Verify the preview

1. Open a public HTTPS article that displays a cookie prompt. Select **Full-text cookies** and the exact article host.
2. Start the isolated preview. The publisher sees the server's IP address. Review the page and make your own choice in the image. Never sign in or enter subscriber credentials.
3. Use **Test** to check extraction without changing saved preferences. Save only after reviewing the choice. The API verifies full text again before replacing the encrypted preferences.
4. Reopen the article. Removing cookies in RSSparrow deletes its stored copy. This does not revoke a decision with the publisher.

The default has no RSSparrow retention limit. A known earlier publisher expiry still applies. The publisher may invalidate preferences sooner. A preview supports one active session per browser service, up to 75 actions and three minutes. Sessions are separate from saved preferences.

## Isolation and troubleshooting

The API connects through a read-only mount of the Unix socket volume. Chromium has only an internal Docker network. A separate gateway admits CONNECT requests to public destinations on port 443 using the feed dialer. Both services run unprivileged with a read-only root filesystem. Keep them off database and proxy networks and never mount the Docker socket. Use previews only with trusted publishers.

The browser health probe checks IPC and gateway responses without opening a publisher page. To verify the effective Compose configuration offline from a source checkout, use the same environment and file list as the deployment.

```sh
docker compose -f compose.yaml -f compose.browser.yaml config --format json | node browser/compose-test.mjs
```

A missing preview usually means the API was recreated without the overlay. If it is unavailable, check browser health, gateway status and the socket mount. The preview requires the top-level page to stay on the selected HTTPS origin. External sign-in flows, HttpOnly cookie collection and storage-only consent are unsupported. The API will only save permitted preferences after successful extraction.

To disable the preview, remove the browser overlay from the active file list, recreate the API with the remaining files and remove only the browser and gateway services using their original file list. Existing preferences remain removable from each feed. Leave database and application volumes intact.
