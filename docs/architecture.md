# RSSparrow architecture

## Public authentication

Sign-in, registration and initial setup start in English. The account endpoint supplies English for unset preferences. An explicit language takes precedence for both local and OpenID Connect users. The offline reader uses the saved language when available. The footer follows the card inside a shared wrapper hidden during authentication challenges. The authentik color icon uses the two original paths and translation from [the official press kit](https://goauthentik.io/img/press-kit/icon-color.svg). The mark belongs to authentik. Rendering it makes no external request.

## Reader policies

Each tab tracks the article IDs displayed during the current single-feed visit. The first page uses the existing unread filter. For subsequent pages and refreshes the read-only `POST /articles/visit` accepts those IDs as a JSON array in `keep`. PostgreSQL includes matching read rows before ranking and pagination, subject to the same owner, feed, visibility and filing constraints. Switching views or signing out discards the set. Searches and explicit history access stay separate. No per-visit data is written to the database.

Folder order is a per-account list of sidebar group identifiers. Renaming a folder updates its position. Unranked folders follow in alphabetical order. Reordering does not change subscription membership or the feed order inside a folder.

Sidebar visibility and per-folder feed order use the existing account preferences. The client sorts only the sidebar indices to keep article references stable. Moving between folders still checks the catalog revision. Personal library imports remap ordered feed IDs to their new IDs. Cleanup and cache details come from the open article and require no extra request. Private full text stays out of the article cache.

The public configuration returns a display label derived from the configured issuer. Recognized domains and conventional authentik and Keycloak paths are hints only. Custom domains or paths may return OpenID Connect. No icon service is contacted. The login screen observes the system theme until the authenticated reader applies saved preferences.

The worker selects public HTTPS candidates through preload_targets. Each account sets a single newest-unread limit for all feeds. Zero removes the count limit. Existing per-feed choices remain until the user switches the global control. Subscriber feeds, virtual Instapaper entries and known access restrictions are excluded. The extractor still enforces publisher boundaries. Larger queues take longer and increase network and storage costs. Device copies default to enabled for new profiles. Existing choices are preserved.

Smart Rules AND literal case-insensitive title matching with existing conditions. Exclusion marks eligible matches read and archives them, stopping subsequent rules. It never removes publisher data. Restore a match from Archive. Disable the rule first if it also runs on updates.

## Feed decoding and discovery

Interactive discovery defaults bare domains to HTTPS. Imported OPML entries still require absolute URLs. For the homepages of tagesschau, DER SPIEGEL, Golem.de, heise online and MIT Technology Review, discovery tries a known feed first and checks the website if that feed fails or has no articles. Explicit paths and queries take priority. The separate `rss.golem.de` root maps to the all-news RSS 2.0 feed during discovery and polling.

HTML discovery ranks declared alternate feeds ahead of ordinary links. Ordinary links and directory traversal stay on the site or a recognized feed host within the same registrable domain. Examples include nested paths such as `/de/rss/updates.xml`, linked files such as `/news-atom.xml` and paths without an extension on a dedicated host such as `feeds.example.org/magazine/index`. A pasted article can fall back to the homepage without forwarding its path or query.

If no usable feed has surfaced, discovery spends the remaining checks on common paths at the site root. It stops after the first group that yields articles.

| Group | Paths in order |
| --- | --- |
| First | `/feed/`, `/feed`, `/rss.xml`, `/atom.xml`, `/feed.xml`, `/rss`, `/index.xml`, `/feed.json` |
| Second | `/?feed=rss2`, `/feed/atom/`, `/blog/index.xml`, `/rss/index.xml`, `/rss/news/`, `/topnews.rss`, `/rss/artikel.feed.xml`, `/sitemap_news.xml` |

The 22-second search allows up to 16 candidate checks in addition to the submitted URL, with at most three concurrent probes. Large HTML pages contribute only their first 2,000,000 bytes for discovery. When several links redirect to the same feed, the chooser keeps the first matching link. The final redirect URL is used only for deduplication.

Exact `github.com/<owner>/<repo>` and `github.com/<owner>/<repo>/releases` URLs go straight to the repository's HTTPS `releases.atom` feed. A trailing `.git` on the repository name is stripped. This route requires a readable feed with entries and never falls back to the GitHub homepage. Other paths and URLs with queries skip this shortcut.

Feed requests upgrade a plain HTTP redirect from an HTTPS response to HTTPS on the destination host before sending it. The upgrade applies only to default URLs without an explicit port. TLS verification, public address checks, redirect limits and cross-host validator removal still apply. Failed upgrades never fall back to HTTP. Article requests retain the strict redirect policy.

Initial subscription checks and worker refreshes use the same feed decoder. A UTF-8 byte order mark takes priority over an XML declaration, then the HTTP charset supplies a fallback. The decoder normalizes supported legacy encodings to UTF-8 before validation and unmarshalling. The original and converted documents must each fit within 2,000,000 bytes.

A recognized XML feed that fails on a forbidden control character gets one strict retry. The retry replaces illegal ASCII controls in CDATA with spaces and preserves tabs and line endings. XML directives, structural limits and OPML checks remain unchanged. A recognized but invalid feed never supplies HTML discovery links. Public errors identify the failure category without echoing publisher data.

## Full-text cookie preferences

The [optional browser](browser.md) presents the publisher page in an isolated session. The API checks that the current account owns the feed and article and that the selected host matches the HTTPS article. The reader chooses the publisher settings. A test checks extraction without changing saved preferences. A preview save repeats the check and replaces the encrypted preferences only after successful extraction. RSSparrow uses the saved values for full text on that feed and exact host.

The API accepts `days` from 1 to 90. Zero or an omitted value removes the local time limit. The earliest known expiry of the accepted preview cookies still applies. In PostgreSQL, encrypted `consent_data` with a null `consent_until` represents an unlimited choice. The API reports it as `active: true` and `until: 0` when readable. Existing deadlines remain in force. Cleanup removes expired records and explicit removal clears both fields.

## Runtime

The Go executable in `cmd/rssparrow` runs in separate roles. The default Compose stack uses PostgreSQL 18 and binds the HTTP service to loopback. The app and feed workers start after the database is healthy and migrations complete.

| Role | Responsibility |
| --- | --- |
| `migrate` | Apply embedded SQL in order under a PostgreSQL transaction lock. Reject gaps and newer schemas. |
| `serve` | Serve embedded HTML, CSS and JavaScript, the reader’s internal HTTP endpoints and native reader sync. Schedule rule processing, inbox polling, search indexing and push delivery. |
| `worker` | Lease due feeds from PostgreSQL, fetch and parse them, store articles and record fetch health. Generation checks prevent stale jobs from overwriting newer results. |

PostgreSQL holds accounts, subscriptions, articles, reading activity and job state. Browser storage holds local preferences and optional offline content. The separate backup service can create encrypted archives. Keep recovery keys and instance secrets separate from archives.

## Access and integrations

The server validates the configured host and checks the origin of browser writes. Local accounts and OpenID Connect are configurable. The primary origin handles [initial local administrator setup](first-run.md). With local sign-in disabled, managed setup uses the existing OIDC callback and only accepts a member of the configured administrator group for the first account. Optional HTTPS aliases share accounts and the sign-in rate limit. A demo origin mounts the reader at `/demo` with a path-specific sign-in callback and cookies. Pages on the same origin share browser storage, so only trusted content should share that host. The marketing site and its in-memory sample are maintained separately.

The browser uses `/api/v1` internally. Compatible external readers use `/api/greader.php`, a random account alias and a separate revocable password per device. The preview omits the general-purpose token integration.

Discover ranks bundled suggestions locally. Release Watch sends explicit public project searches through the server to GitHub or GitLab. An exact repository path skips search. Subscribing still fetches the provider’s feed. Optional AI features can send article text, questions or search terms to the configured provider.

## Instapaper authorization

A single application revision serves an instance. A reader explicitly starts a ten-minute OAuth 2 flow bound to their account, session, configured callback and revision. Only a digest of the random state is stored. The callback document clears the query and posts to the same origin so the Strict session cookie stays in effect. The server consumes the flow before provider I/O and checks the session and pending exchange again before saving a link. Disconnect cancels outstanding grants. Removing an application invalidates the revision and its links.

The existing sharing tables store the encrypted client configuration and a separate encrypted credential for each account. The credential label binds the owner and revision. Preserve the instance encryption key with the database. The reader sends a qualifying article URL only after a manual save has committed. A rejected token can invalidate only the matching credential. [Operations and privacy](read-later.md) describe synchronization and conflict handling.

## Reading list synchronization and feed moves

Migration 044 adds per-grant scheduling and article mappings. The API process holds the encryption key and runs the scheduler. A claim uses a time-limited database lease. The scheduler checks the lease and credential between network requests. Network I/O runs outside database transactions. A replacement grant starts a fresh import. Local filing changes and queued operations share one SQL statement. A sequence check keeps an old response from clearing a newer operation.

A first sync reads Home and Archive, lists folders and reads each folder. It then fetches recent changes to cover updates made during the import. An early timestamp alone can return an empty change history for a populated account. Later syncs use the incremental timestamp. Migration 045 schedules another full import for existing grants without requiring a new OAuth flow.

Each committed page reconciles bookmark IDs, then cleaned URLs, then creates missing articles. An owner-scoped paused source supplies native article IDs without becoming a browsable feed subscription. Its articles stay available to Read later and Archive. Suppress feed webhooks at import. A completed page sequence advances the timestamp with a short overlap. Recovery can replay duplicate pages. A pending manual command takes precedence over an incoming archive change. Upstream deletion never deletes a local article. Normal expiry of a timed reminder is local.

A sidebar move sends the expected catalog revision, the source folder and the destination. The transaction locks the owner and feed, checks membership and changes only the folder array. The existing feed trigger advances the revision. An empty destination clears all memberships. The context menu uses the same endpoint.

## Data compatibility

App versions and schema revisions advance independently. Migrations 001–041 remain in sequence, including historical tables for retired features. Migration 042 assigns each account a unique `rssparrow-` username with a random hexadecimal suffix for external readers. Existing clients may need their username updated. Migration 043 changes the first-run trigger to seal on administrator creation or promotion. Existing seals are preserved. An exclusive writer lock serializes competing local setup attempts. The original pilot remains separate. Rehearse upgrades and restore on an isolated database before any rollout.

## Settings and navigation

The main menu separates personal defaults, source management, tools, account actions and administration. Keep secondary choices near the action they affect. Source discovery belongs in Add feed. A single [Read later](read-later.md) list supports undated saves and optional dated returns. Instance authentication and personal account security require different permissions. Branding stays restricted to administrators even though it shares the Appearance page. Search includes nested options.

The review drew on [Apple's settings guidance](https://developer.apple.com/design/human-interface-guidelines/settings), [Linear's settings redesign](https://linear.app/changelog/2024-12-18-personalized-sidebar) and [scheduling in Things](https://culturedcode.com/things/support/articles/2803579/).

## Display hints, offline storage and protection

Migration 047 adds one optional instance label. The administrator may select a fixed provider name or force generic OpenID Connect. Automatic hints use HTTPS issuer patterns and validated discovery endpoints. Display choices never modify issuer verification, keys, algorithms, access groups or redirect URIs. Custom routing can make hints ambiguous. The provider dropdown previews the result before saving.

Local marks retain their respective trademarks. Sources include authentik press kit, dexidp.io/favicons/favicon.svg, apereo/cas support thymeleaf favicon, casdoor.ai/img/casdoor.png, www.ory.com/icon.svg (Ory brand for Hydra), Simple Icons (Auth0 and Okta), and selfhst/icons (Pocket ID, Authelia, ZITADEL, Keycloak, Kanidm, Logto, Entra ID and Google). CAS and Casdoor use raster artwork. Review brand terms before distributing.

RSSPARROW_PRECACHE_DEFAULT controls new accounts. RSSPARROW_OFFLINE_DEFAULT controls browsers without a saved choice. Both default to true. Use false for shared clients. A secure context with service workers and IndexedDB is required. The device starts with the existing 500-story, 7-day, 250 MiB policy. Logging out removes the library. Offline copies are readable in the same profile without authentication. Server bytes measure extract payloads and device bytes measure text and media, excluding database overhead. Clearing server extracts permits refill. Device cleanup pauses sync and keeps pending changes.

Credential review covers local password paths (bcrypt, cost 12, random salt, 14 to 72 bytes), session digests and AES-256-GCM sealed integration data. Reject oversized passwords during email linking as well. Reader data and offline text are not application-encrypted. Protect host volumes and separate keys from backups. Follow up with versioned Argon2id migration, long Unicode passphrases, blocklist checks and a minimum of 15 characters for password-only authentication. See OWASP Password Storage Cheat Sheet and NIST SP 800-63B-4. This is a source review, not certification.

## Local password migration

New local credentials use 15–256 Unicode code points, even when a second factor may later be enabled. Store a PHC-encoded Argon2id v19 verifier in the existing bytea column, with 64 MiB, three iterations, one lane, a fresh 16-byte salt and a 32-byte key. Limit hashing to two concurrent calls per process. Accept only the issued parameter set and compare keys in constant time.

Retain exact input for existing passwords. Upgrade bcrypt only after verifying the password during login, before any second factor challenge. A conditional update guards against concurrent resets. Failure never grants a session. OIDC, passkeys and active sessions cannot supply a password for migration. Retain the bcrypt reader until inactive accounts are handled. After the first Argon2id write only deploy builds that understand it. Keep backup retention limited. Follow up with compromised password screening and deployment-specific load tests.

## Email verification and direct passkeys

With SMTP enabled the server requires a registration ticket regardless of UI state. A 128-bit random challenge identifies a six-digit code. Only their combined digest is stored. The fragment in the email opens the verification form, without redeeming it on GET. Five attempts, ten minutes, single redemption, and one outstanding challenge per address. The short-lived signup ticket binds the verified address to the new account. No automatic linking to existing users. Admin-created local accounts in Settings require explicit administrator attestation of mailbox ownership.

Without SMTP, warn administrators when registration is open. Migration 048 keeps pending addresses separate from verified recovery addresses. Enable Block registration without email delivery to fail closed. Existing sessions and local accounts retain their verification state. The first owner bootstrap remains separate. Only the initial passkey action starts WebAuthn immediately. Required follow-up factors still apply.

## Registration communications

Verification uses multipart/alternative with a multipart/related HTML branch. The inline PNG is a 144px export of singing-color.svg. No remote image fetch. Set RSSPARROW_SIGNUP_OPERATOR (public name and address), RSSPARROW_SIGNUP_CONTACT (email), RSSPARROW_SIGNUP_LEGAL and RSSPARROW_SIGNUP_PRIVACY (absolute HTTPS URLs), and RSSPARROW_SIGNUP_NOTICE (public registration disclosure) on the API. All five are public. Do not put credentials in these values. No project operator is assumed for third-party installations. Review actual retention, subprocessors, international transfers and company-specific disclosure obligations before public use.

## Mail presentation

Registration metadata is for the web form only. Neither email alternative reads operator details. Classic Sparrow remains inline. Gmail controls its own summary cards. No external markup service or schema change.

## Release isolation · v0.3.0

The source version selects dev, beta or stable. The Go demo build tag changes the dev suffix to demo and includes a dedicated runtime policy. Mount paths and environment variables cannot enable the reset. A dedicated database name, a PostgreSQL bootstrap marker, an exact guest ID and a user-set check protect the reset transaction. Row locking serializes replicas. A reset replaces the guest account, sessions, preferences and examples together. The server rejects unlisted mutations. Demo Compose has no polling worker. No schema change for regular installations.
