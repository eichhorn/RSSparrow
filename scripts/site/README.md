# Stable website delivery through n8n

## Decision and triggers

The existing n8n service runs **GitHub RSSparrow Site Deployment**. Its graph uses standard webhook, decision, HTTP request, response, field mapping and Pushover nodes. Each private operation has its own node, selector and short note. Only the extension handles signed content, on-disk state and exact file comparisons. There is no separate receiver service, scheduled release check, Docker socket or path from GitHub to the reader. Both sites stay static.

- The website job follows **Publish approved release** on main. It checks the source repository, workflow, tag commit and channel. Previews and drafts cannot update stable.
- Changes to the handbook, website workflow or bundle builder on main refresh documentation when VERSION matches the latest immutable release. Changes for future versions stay unpublished.
- **Publish stable website and handbook** accepts the exact current stable version without its leading v for manual repeat tests. It creates no tag, release, image or alias.
- Pull requests verify downloads where possible and run the n8n integration test on an isolated GitHub runner. The deployment job is skipped.

## Verification and trust

The latest immutable GitHub release supplies the tag, timestamp, URLs and checksums. The job compares all downloaded bytes to asset digests, verifies SHA256SUMS and checks the version, stable and latest image manifests. Publication retries propagation delays every 30 seconds for up to 15 minutes. A different main revision or stable release stops delivery.

The installer, version badges, download links, roadmap and release.json all use the same release metadata. The handbook build inserts the published Compose file and release path into an isolated copy of the matching checkout. The builder checks code examples, links and version stamps. A version-matched docs/site-highlight.json is optional. Otherwise the matching roadmap or changelog entry supplies the highlight. Review the allowlist when adding pages or static file types. A new installer format requires coordinated changes to the builder and the private node.

The website job has GitHub OIDC permission. The audience binds a fixed HTTPS endpoint to the SHA-256 digest of a canonical JSON object of base64 files. The n8n node verifies the issuer, signature, repository and owner IDs, main workflow revision, runner, event, time and one-use token identifier. Execution payload storage is disabled. Neither credentials nor commands are accepted as configuration from the request.

## Reading the workflow

Follow the upper path from left to right. The lower path handles rejections and incidents.

1. Verify the signed request. Invalid identities, duplicate tokens and stale deliveries return an error without notifying anyone.
2. Validate the release and prepare a private snapshot. Separate operations write metadata, update the website and write the handbook. A failure prevents later writes and preserves the original failing step for the decision node.
3. Switch both domains together. The HTTP nodes fetch release.json and the handbook index. The adjacent operations check the responses and remaining public files byte for byte. Commit only after both checks pass.
4. On failure, restore the previous snapshot if the switch happened. Return the HTTP response before contacting Pushover. GitHub checks the status, version and digest on success.
5. Verified incidents produce a short Pushover message with the failed step, recovery state and a link to the Actions run. The signed Actions failure job can also report verification, build or delivery errors through the same webhook. Its body allows only a fixed phase name. Pull requests cannot send reports.

The extension stores signed content privately for one execution in a single n8n process. Keep this workflow on one instance without a Wait node or worker handoff. A 50-second watchdog releases abandoned writers and restores an unfinished switch. The on-disk journal protects against a process restart. Repeated alerts for a run and attempt are suppressed for ten minutes in memory. Restarting n8n clears that window. Failed recovery can trigger a separate alert. A webhook receipt confirms handling, not delivery to a phone. An unavailable n8n endpoint, GitHub identity provider or Pushover service may prevent a notification. Inspect Actions for the original failure.

## Operations

1. Preserve the existing site outside the writable snapshot root. Copy the public files and docs subdirectory into site-start under the snapshot root. Point current to site-start with a relative symlink. Ensure the n8n service account owns that directory. The web server must be able to follow a link to current within its own read-only volume.
2. Place RssparrowPublish.node.js, rssparrow.svg, identity.cjs, render.cjs and publish.cjs in the read-only extension directory. On first installation add compose.override.yaml to the existing n8n project. Verify the merged configuration, including other custom extension paths if present. The override adds two mounts to the existing service. It leaves access for general file nodes unchanged.
3. Check the workflow ID and back up the workflow and extension together before upgrades. Bind the existing Pushover account and recipient to **Send Push Notification** only in the private n8n installation. The public workflow template intentionally omits both. Never commit a bound export. Publish the workflow and restart the idle n8n service to load the matching operations. Check the production webhook. No other workflow needs editing.
4. Adapt nginx.location to the existing static site prefix. Forward just the exact POST path. Validate the configuration before reload. An unsigned request and one with an invalid signature must return 401. Compare all existing files before switching the serving path.
5. Trigger the website job for the current stable release. Verify the GitHub receipt, the n8n log, both public sites and release.json. Keep a backup outside the snapshot root.

The single local writer refuses older runs, mismatched pins and downgrades. It switches one relative symlink and checks public HTML, metadata and handbook assets over HTTPS. Keep the bootstrap and up to three prior snapshots. For recovery, disable ingress, check the active pointer and retry just the website workflow. Restore the matching workflow and extension together if downgrading the integration.

## Tests

Run the following checks from the repository root with Node.js, Python 3, Bash and jq.

```sh
npm ci --prefix scripts/handbook --ignore-scripts --no-audit --no-fund
node scripts/site-bundle-test.cjs
node --test scripts/site/*-test.cjs
python3 -B -m unittest discover -s scripts/site -p 'test_*.py' -v
```

The pull request exercise runs stock n8n with external networking disabled. Only the test copy uses temporary verification keys, loopback HTTP probes and a mock notification transport. With a matching stable release it verifies both sites, rejects modified and replayed requests, injects a stale handbook response, checks rollback and alert suppression, then verifies a new successful publication. Only the signed main job uses the live issuer and public routes.
