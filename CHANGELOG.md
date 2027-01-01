# Changelog

## v0.3.1

- Generate padded Base64 application keys on fresh installs and keep existing binary keys readable.

- Support RSSPARROW_APP_ENCRYPTION_KEY_FILE with a fallback for existing installations.
- Preserve binary keys during initialization and add a single-file production example for existing OIDC deployments.

## v0.3.0 · First stable release

Based on the tested 0.3.0-dev.15 reader. No database changes in the promotion.

- Follow RSS and Atom feeds, import OPML, move subscriptions between folders and inspect feed health.
- Read in the browser, cache stories for offline use and keep a local Read later list with optional Instapaper sync.
- Filter incoming articles with Smart Rules and compare reading time with publishing volume in Insights.
- Host the API and polling worker on PostgreSQL. Choose local accounts, passkeys or OpenID Connect.
- Install a pinned release or follow stable. Beta requires an explicit channel change. Development and disposable demos use isolated local builds.
