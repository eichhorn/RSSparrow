# Stable site updates

A successful approved stable deployment runs **Publish stable website and handbook**. Changes to the handbook on main also refresh the current release. To repeat the update without building an image or creating a release, run the **site.yml** workflow on main with the current stable version without its leading v. Pull requests run checks only.

GitHub verifies the latest immutable release, download checksums and version, stable and latest image digests. It retries while those assets propagate for up to 15 minutes. It builds the handbook and commits one file, [version.json](https://github.com/eichhorn/RSSparrow/blob/site-stable/version.json), on site-stable. Identical input reuses the commit. The handbook field contains the public handbook files encoded as base64, so each deployment needs one download.

## GitHub RSSparrow Version Update

1. **GitHub Deployment** verifies a 60-second RS256 token using n8n JWT Auth. The signed claims contain the GitHub commit and stable version. The webhook ignores the body.
2. **Get version.json** reads the exact commit from the public repository, without forwarding credentials.
3. **Prepare Website Data** validates the version, installation command and fixed document list. It prepares the handbook and compact release metadata.
4. **Update Websites** writes the handbook, version.json on both domains and the existing release.json. The marketing pages load version.js once per page view. The handbook pages already contain the new release information.
5. **No Operation, do nothing** marks success and returns the first file receipt unchanged to GitHub.

**Send Push Notification** reports errors through Pushover. GitHub also confirms the public files and reports failed jobs through the authenticated webhook. If the webhook or Pushover is unavailable, inspect Actions directly.

## Setup and recovery

- Use a dedicated Actions secret named SITE_SIGNING_KEY for the private PEM. Store only its corresponding public key in an n8n JWT Auth credential using PEM and RS256. Bind that credential to the webhook and the existing private Pushover credential and recipient to the Pushover node. The exported workflow is inactive and contains no credentials.
- Apply compose.override.yaml alongside the existing n8n compose.yml. The service keeps its coffee directory and can write only the additional publication folder for this job. Seed publication/docs and the two public JSON files from the last good build. Point the site root's docs, version.json and release.json at those entries within the web server mount. Serve version.js at the website root and include `<script src="/version.js" defer></script>` before the closing head on all four marketing pages. Install nginx.location in the existing server and check the configuration before reloading.
- Preserve the previous site and configuration before switching. Publish the workflow and verify that unsigned POSTs fail. Only the exact version hook should be forwarded. The files are written individually. If a write fails, fix the problem and repeat the same stable version to repair partial writes. For rollback restore the prior site pointer, proxy, workflow and matching Compose configuration together.
- Run Node tests with `node --test scripts/site/*-test.cjs` and Python tests with `python3 -B -m unittest discover -s scripts/site -p 'test_*.py'`. The pull request exercise uses stock n8n on an isolated runner with ephemeral credentials, mock GitHub and mock Pushover. It checks both sites, authentication and four failures.
