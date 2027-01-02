# Release channels

| Channel | Fixed example | Moving tags | Deployment |
| --- | --- | --- | --- |
| Stable | 0.3.2 or 0.3.2.1 | stable, latest | deploy/quickstart/compose.yaml |
| Beta | 0.4.0-beta.1 | beta | deploy/beta/compose.yaml |
| Dev | 0.3.0-dev.15 | dev | deploy/dev/compose.yaml |
| Demo | 0.3.0-demo.15 | demo | deploy/demo/compose.yaml |

## Version numbers

Stable releases use `X.Y.Z`. For a small maintenance update, append a positive update number starting at 1. Git tags include the leading `v`, as in `v0.3.2.1`. Docker tags and the release confirmation use `0.3.2.1`. Four-part versions extend SemVer, so tools that require strict SemVer may skip them.

The publisher compares each component numerically within its channel. For example, `0.3.2` precedes `0.3.2.1`, `0.3.2.10` follows `0.3.2.9`, and `0.3.3` supersedes all updates to `0.3.2`. The historical `0.3.0.N` preview series remains reserved and excluded from stable publication.

Beta and dev versions always use a three-part base with a channel suffix. Dev and demo are local images. Use a fresh dev number for each pair. The demo build tag derives its version from that number.

Advance `VERSION` and `SourceVersion` together, then update the README, roadmap, verification guide and changelog. Keep private code and credentials out of release contexts.

For stable updates, prepend a short English and German entry to `releaseNotes()` in `internal/web/static/settings.js`. Group user-visible changes under New, Improved and Fixed. Omit empty categories. Record the previous release’s GitHub publication date in UTC and leave the upcoming date unset until publication. Update `docs/site-highlight.json` for the same version. The local checks verify the notes against the source version.

## Installation

The quickstart follows stable only. After publication, download the corresponding GitHub release asset to pin a version and digest instead. For each standalone template run docker compose run --rm init once, then docker compose up -d. Use docker compose pull followed by docker compose up -d to follow the selected public channel. Back up before upgrades. Each channel has a distinct project and volumes. Use different ports and origins for concurrent instances. Never change channels on a live database or reuse volumes between projects. Test restores before migrations. A rollback may require a compatible database backup.

Check out a development revision first. For dev and demo run sh scripts/build-local.sh dev or sh scripts/build-local.sh demo at the repository root before starting the corresponding Compose project with --no-build. Keep the complete checkout for local build contexts. Use a clean Docker host with a single writer. These are internal images, never pushed by the public workflow.

The demo starts with a single shared guest. Read the generated guest password privately in the init container from /run/initial/guest_password. Never publish operator secrets. Only use sample content. The demo checks expiry every minute and on startup. It replaces the guest and its server-side data every 24 hours, invalidating sessions. Server settings are locked. Browser storage, deployment secrets and infrastructure logs are outside this reset.

## Operator checklist before publication

1. Review the clean tree, third-party notices, exact source availability, release notes, package visibility and tested restore. Enable GitHub immutable releases. Restrict v* tag creation and package writes to the publisher. Protect main and the release environment with required reviewers.
2. Run sh scripts/check.sh locally. Run RSSPARROW_DISPOSABLE=yes sh scripts/ci.sh on an isolated Docker host. Pull requests and main pushes run isolated checks. Manual publication repeats the suite.
3. Confirm the exact version and matching beta or stable channel on main. The release job reserves a new Git tag, publishes by digest, checks both platform manifests and creates a fixed image tag once. It attaches pinned Compose, digest and checksums. Only approved stable updates latest. Beta creates a GitHub pre-release. Never upgrade a beta tag in place.
4. Serialize all writes. GHCR aliases are mutable. The script refuses existing fixed tags, registry errors and stale versions. It cannot prevent privileged out-of-band writes. Keep digest pins and audit package permissions. If publication stops after reservation, inspect artifacts and advance the version instead of overwriting tags. Verify installed digests and GitHub release status before announcing.
5. Provide the complete corresponding source of deployed modifications to remote users under AGPL-3.0-only. Keep the source link accurate for forks and custom builds, including demos. Verify the documentation domain and repository before making any deployment public.
