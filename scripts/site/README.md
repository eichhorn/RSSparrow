# Stable website delivery through n8n

## Decision and triggers

The existing n8n service owns publication. It runs one private node with fixed destinations. There is no separate receiver service, scheduled release check, Docker socket or path from GitHub to the reader. Both sites stay static. Readers do not need JavaScript or a GitHub connection to see the current version.

- The website job follows **Publish approved release** on main. It checks the source repository, workflow, tag commit and channel. Previews and drafts cannot update stable.
- Changes to the handbook, website workflow or bundle builder on main refresh documentation when VERSION matches the latest immutable release. Changes for future versions stay unpublished.
- **Publish stable website and handbook** accepts the exact current stable version without its leading v for manual repeat tests. It creates no tag, release, image or alias.
- Pull requests verify downloads where possible and run the n8n integration test on an isolated GitHub runner. The deployment job is skipped.

## Verification and trust

The latest immutable GitHub release supplies the tag, timestamp, URLs and checksums. The job compares all downloaded bytes to asset digests, verifies SHA256SUMS and checks the version, stable and latest image manifests. Publication retries propagation delays every 30 seconds for up to 15 minutes. A different main revision or stable release stops delivery.

The installer, version badges, download links, roadmap and release.json all use the same release metadata. The handbook build inserts the published Compose file and release path into an isolated copy of the matching checkout. The builder checks code examples, links and version stamps. A version-matched docs/site-highlight.json is optional. Otherwise the matching roadmap or changelog entry supplies the highlight. Review the allowlist when adding pages or static file types. A new installer format requires coordinated changes to the builder and the private node.

The website job has GitHub OIDC permission. The audience binds a fixed HTTPS endpoint to the SHA-256 digest of a canonical JSON object of base64 files. The n8n node verifies the issuer, signature, repository and owner IDs, main workflow revision, runner, event, time and one-use token identifier. Execution payload storage is disabled. Neither credentials nor commands are accepted as configuration from the request.

## Operations

1. Preserve the existing site outside the writable snapshot root. Copy the public files and docs subdirectory into site-start under the snapshot root. Point current to site-start with a relative symlink. Ensure the n8n service account owns that directory. The web server must be able to follow a link to current within its own read-only volume.
2. Place RssparrowPublish.node.js, identity.cjs, render.cjs and publish.cjs in the read-only extension directory. Add compose.override.yaml to the existing n8n project. Verify the merged configuration, including other custom extension paths if present. The override adds two mounts to the existing service. It leaves access for general file nodes unchanged.
3. Import workflow.json as an inactive draft after checking the ID. Publish the workflow and recreate just the existing n8n service to load the node and mounts. Check the internal production webhook. No other workflow needs editing.
4. Adapt nginx.location to the existing static site prefix. Forward just the exact POST path. Validate the configuration before reload. An unsigned request and one with an invalid signature must return 401. Compare all existing files before switching the serving path.
5. Trigger the website job for the current stable release. Verify the GitHub receipt, the n8n log, both public sites and release.json. Keep a backup outside the snapshot root.

The single local writer refuses older runs, mismatched pins and downgrades. It switches one relative symlink and checks public HTML, metadata, style, scripts and handbook assets over HTTPS. Failed checks restore the previous snapshot. Loading the node and the next delivery both check the recovery journal. Keep the bootstrap and up to three prior snapshots. For recovery, disable ingress, check the active pointer and retry just the website workflow. Reinstall the four reviewed node files and restart n8n when changing the node itself.

## Tests

Run the following checks from the repository root with Node.js, Python 3, Bash and jq.

```sh
npm ci --prefix scripts/handbook --ignore-scripts --no-audit --no-fund
node scripts/site-bundle-test.cjs
node --test scripts/site/*-test.cjs
python3 -B -m unittest discover -s scripts/site -p 'test_*.py' -v
```

The pull request exercise loads the node into stock n8n on the Actions runner with networking disabled. Temporary verification keys and public file checks are substituted only in the test copy. The test checks the public release bundle when available and rejects unsigned, modified and replayed requests. The live issuer and public routing are verified only by the signed main job.
