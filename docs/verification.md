# Verification · v0.3.2.6

## Checks for v0.3.2.6

Run `go test ./internal/feeds -run 'Test(Cruiselevel|CoverKey|ArticleImages)'`. The Cruiselevel fixture reproduces the responsive image choices observed on 2027-01-02. Compare only the optional cover with rendered images. Keep original fetch URLs, captions and distinct body variants. No image downloads or cache migrations are needed for comparison.

After deployment reload full text for the affected story and verify one banner above the first paragraph. Existing cached HTML is unchanged until refreshed.

## Checks for v0.3.2.5

Run `go test ./internal/web -run TestImageRetry` and `node scripts/image-sync-test.cjs`. Authorized publisher failures return 204 and use a five-minute in-process retry delay scoped to the owner, article and URL (at most 1024 entries). Unknown and mismatched tokens still return 404. Stop gallery requests after three access errors per sync to limit stale links after restarts. Other tabs and regular full-text views have independent requests.

After deployment verify article text, valid images and status counts during a normal sync. Check proxy logs for repeated missing routes. No proxy rule changes are required.

Run `sh scripts/check.sh` for Go tests, vet, formatting, JavaScript checks, mailbox fixtures, license and version consistency. Use `RSSPARROW_DISPOSABLE=yes sh scripts/ci.sh` only on a disposable Docker host with Compose, Chrome, Node, Python and port 8080 available. This creates temporary databases, exercises setup, PostgreSQL, sync, backup and browser behavior, then removes the test volumes. Development revisions also test the disposable demo.

See [Actions](https://github.com/eichhorn/RSSparrow/actions) for results by commit. Before announcing a release, verify anonymous image pulls, both platform manifests, the Compose checksum and the release source. Test integrations with dedicated accounts before relying on them.

## Checks for v0.3.2.4

- Run `node scripts/feed-visit-test.cjs` to check pagination, search, bulk actions and delayed writes. In `scripts/feed-visit-browser.cjs`, read a story, refresh the list, switch feeds and come back. Check history, an empty feed, folders and All articles. The PostgreSQL suite checks cursor boundaries, foreign feed IDs, request validation, group archiving and read-only behaviour.
- Run `node scripts/feed-drag-test.cjs` and `go test ./internal/web -run TestFolderOrderPreferences`. Verify dragging above and below expanded folders, moving with the keyboard, restoring alphabetical order and reloading the saved order.
- Run `node scripts/settings-refresh-test.cjs`. Check the installed version, historical dates and translated categories in About. Confirm release notes start collapsed and older releases expand independently.
- Before publication run the disposable Docker and Chromium suite, then verify the published image, version, website and handbook as described in the [release checklist](releases.md).

## Checks for v0.3.2.3

- Run `node scripts/feed-drag-test.cjs` and `go test ./internal/web -run TestFeedOrderPreferences`. Verify position changes, folder moves, alphabetical reset and ID remapping on import.
- In the disposable browser suite, hide each sidebar item, reload, refresh the notification count and restore each item. Check that hiding the current view returns to All articles.
- Check the first sign-in and registration with a German browser locale. Select German in Regional and confirm it persists after reload. Check the initial language for a provisioned OpenID Connect account.
- Open a preloaded, filtered article. Confirm the status rows no longer interrupt the story. Open Full-text details from the article menu, compare cleanup modes and refresh the cached copy. Check that a late response keeps keyboard focus in the menu.
- Check that the n8n success marker preserves the file receipt. After publication compare the website, handbook and signed release assets.

## Checks for v0.3.2.2

Run these checks from the repository root.

```sh
go test -count=1 ./internal/feeds -run 'TestRSSDirectoryLinks|TestCommonPathsWithinBudget|TestRepositoryReleaseDiscovery'
go test -count=1 ./internal/web -run 'TestBrowserPreferences|TestBrowserPreferenceLifetime|TestPublisherPreferredOverGenericCookies'
node scripts/consent-test.cjs
```

Check that linked feeds and the two groups of [common paths](architecture.md#feed-decoding-and-discovery) share the 16-candidate limit. Verify that a GitHub repository and its release list resolve to the same Atom feed and that an unrelated path skips this shortcut.

On a disposable instance, test the [preview](browser.md) with a public HTTPS article that prompts for cookies. Check **Unlimited** as the initial duration. Cancel a preview and run a test without saving. Both should leave the previous preference intact. Verify and save a choice, reopen the article and check that any earlier publisher expiry applies. Repeat with a one-day limit, then remove the preferences. With the overlay disabled, check the manual form.

Run `go test -count=1 -run TestLegacyFeedRedirect ./internal/feeds` to check HTTPS-only feed redirects, cross-host validators, disallowed destinations, redirect loops and the unchanged article policy.

## Feed compatibility

### Offline coverage for v0.3.2.1

Run `node scripts/add-feed-test.cjs` to check domain input, website searches, the four German publisher suggestions and German and English errors. Run `node scripts/channel-test.cjs` for maintenance version ordering, historical preview exclusion and channel isolation.

Run `go test -count=1 ./internal/feeds ./internal/web` with live tests disabled. The homepage fixtures simulate tagesschau, DER SPIEGEL, Golem.de, heise online and MIT Technology Review. They check URL variants, topic links, invalid input, refresh and stable article IDs. Other fixtures cover stale feed links, article fallback, dedicated feed hosts, redirect deduplication, large HTML pages and request limits.

The subscription tests check original charset reporting. The WordPress fixture reproduces two U+0008 characters inside different CDATA sections. Negative cases cover invalid XML outside CDATA, unsupported encodings, conversion size limits, directives and malformed structure.

### Local results for v0.3.2

The v0.3.1 parser rejected the synthetic Latin-1 and WordPress backspace feeds. Both pass on v0.3.2. The inspected MIT feed had two literal U+0008 bytes in separate full-text CDATA sections. Golem checks used simulated responses only.

Go vet, module verification, 89 top-level Go tests, feed and subscription error race checks, JavaScript checks, the handbook check and Linux amd64 and arm64 cross-builds passed. Local TCP listeners were unavailable for the AI provider, SMTP and Python mailbox tests. Docker, PostgreSQL integration and opt-in network checks remain pending.

### Live checks for v0.3.2.1

For an optional network test, run `RSSPARROW_LIVE_TEST=yes go test -count=1 -run '^TestLiveDiscovery$' ./internal/feeds`. This contacts public publishers without creating subscriptions.

On a disposable instance, add the four domains in the [feed table](reader.md#adding-a-feed) and compare each result with its Discover suggestion. Verify that DER SPIEGEL headlines and politics remain separate. Check a Golem topic feed and the MIT Technology Review feed independently. Refresh each subscription and confirm that previously seen stories keep their article IDs.

## Handbook

Build into an empty directory with the [contributor instructions](../CONTRIBUTING.md). Run `node scripts/handbook/check.mjs OUTPUT_DIRECTORY`. Compare the complete Compose example with the verified release asset when changing the pinned version. Check the proxy override with and without the mail overlay using `docker compose config -q`. Test theme persistence across navigation, the system default, mobile navigation and copy controls.
