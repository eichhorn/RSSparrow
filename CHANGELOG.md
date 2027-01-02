# Changelog

## v0.3.2.6 · Article covers

- Show the cover once when the full text already includes a resized WordPress or CDN version. Reload previously saved full text to refresh it.

## v0.3.2.5 · Offline images

- Skip unavailable publisher images without generating repeated 404 responses. Continue saving text if gallery links expire during sync.

## v0.3.2.4 · Reading one feed at a time

- Open a feed to see unread articles. Stories stay in place as you read them and disappear from the list when you leave and return. Choose **Show all articles** to revisit older stories.
- Drag folders into your preferred order or use **Move up** and **Move down**. Restore alphabetical folder order without changing the order of feeds inside them.
- Expand **About → Release notes** to see new features, improvements and fixes in English or German.

## v0.3.2.3 · A more personal sidebar

- Drag feeds above or below one another within each folder. Use **Move up** and **Move down** from the context menu or restore alphabetical order.
- Hide Starred, Read later, Archive and Notifications individually under **Reading → Sidebar views**. Saved articles and notification delivery stay intact.
- Open **… → Full-text details** to inspect cleanup and preload information, toggle cleanup or reload the article.
- Start new accounts in English, including accounts created through OpenID Connect. Keep existing language choices.

## v0.3.2.2 · Feed discovery and full-text cookies

- Find feeds in nested RSS directories and on dedicated feed hosts. Check more common paths, including `/feed/` and `/?feed=rss2`, within the existing request limit.
- When a secure feed redirects to a legacy HTTP URL, try its HTTPS equivalent and refuse an insecure fallback.
- Paste a public GitHub repository or its releases page in **Add feed** to check its `releases.atom` feed.
- Choose publisher preferences in an [optional interactive preview](docs/browser.md). Test full-text extraction before saving. Manual entry remains available.
- Default new full-text cookie preferences to **Unlimited**. Respect publisher expiry dates reported by the preview and keep the original deadlines of existing choices.

## v0.3.2.1 · Website feed discovery

- Accept bare domains in **Add feed** and search **Discover** with a full website URL. Add DER SPIEGEL headlines alongside its politics feed.
- Check the main feeds for tagesschau, DER SPIEGEL, Golem.de, heise online and MIT Technology Review when subscribing from their homepages. Keep explicit topic feeds intact.
- Prefer advertised feed links and check the homepage when an article has no usable feed. Look for common feed paths and dedicated feed hosts within a fixed request budget.
- Support [four-part stable maintenance updates](docs/releases.md#version-numbers). Historical `0.3.0.N` previews remain excluded.

## v0.3.2 · Feed compatibility

- Resolve the Golem feed host to its all-news RSS 2.0 URL. Keep explicit topic links intact. Discover RSS and Atom format links in PHP-based directories.
- Read XML feeds with declared legacy encodings, including ISO-8859-1 and Windows-1252. Keep the original encoding in Feed Health.
- Recover from illegal control characters inside feed CDATA, including the backspaces observed in MIT Technology Review articles. Keep XML validation strict for structure and OPML imports.
- Distinguish encoding, size and invalid feed errors when adding a subscription.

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
