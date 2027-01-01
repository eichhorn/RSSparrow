# Verification · v0.3.2

Run `sh scripts/check.sh` for Go tests, vet, formatting, JavaScript checks, mailbox fixtures, license and version consistency. Use `RSSPARROW_DISPOSABLE=yes sh scripts/ci.sh` only on a disposable Docker host with Compose, Chrome, Node, Python and port 8080 available. This creates temporary databases, exercises setup, PostgreSQL, sync, backup and browser behavior, then removes the test volumes. Development revisions also test the disposable demo.

See [Actions](https://github.com/eichhorn/RSSparrow/actions) for results by commit. Before announcing a release, verify anonymous image pulls, both platform manifests, the Compose checksum and the release source. Test integrations with dedicated accounts before relying on them.

## Feed compatibility

Run `go test -count=1 ./internal/feeds ./internal/web`. The subscription tests replace the HTTP transport and use synthetic data. They check discovery, refresh, original charset reporting and stable article IDs. The WordPress fixture reproduces two U+0008 characters inside different CDATA sections. The previous parser rejected the first one. Negative cases cover invalid XML outside CDATA, unsupported encodings, conversion size limits, directives and malformed structure.

### Local results for v0.3.2

The v0.3.1 parser rejected the synthetic Latin-1 and WordPress backspace feeds. Both pass on v0.3.2. The inspected MIT feed had two literal U+0008 bytes in separate full-text CDATA sections. Golem checks used simulated responses only.

Go vet, module verification, 89 top-level Go tests, feed and subscription error race checks, JavaScript checks, the handbook check and Linux amd64 and arm64 cross-builds passed. Local TCP listeners were unavailable for the AI provider, SMTP and Python mailbox tests. Docker, PostgreSQL integration and opt-in network checks remain pending.

### Before publication

Before release, verify both publishers from a disposable instance with network access. Add the Golem root and check that it resolves to the same URL as the all-news suggestion. Check a topic subscription separately. Add the MIT Technology Review feed and refresh it. Confirm full text and unchanged article IDs on refresh. Publisher content changes over time, so keep the offline fixtures even when live feeds are well formed.

## Handbook

Build into an empty directory with the [contributor instructions](../CONTRIBUTING.md). Run `node scripts/handbook/check.mjs OUTPUT_DIRECTORY`. Compare the complete Compose example with the verified release asset when changing the pinned version. Check the proxy override with and without the mail overlay using `docker compose config -q`. Test theme persistence across navigation, the system default, mobile navigation and copy controls.
