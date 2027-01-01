# Verification · v0.3.0

Run `sh scripts/check.sh` for Go tests, vet, formatting, JavaScript checks, mailbox fixtures, license and version consistency. Use `RSSPARROW_DISPOSABLE=yes sh scripts/ci.sh` only on a disposable Docker host with Compose, Chrome, Node, Python and port 8080 available. This creates temporary databases, exercises setup, PostgreSQL, sync, backup and browser behavior, then removes the test volumes. Development revisions also test the disposable demo.

See [Actions](https://github.com/eichhorn/RSSparrow/actions) for results by commit. Before announcing a release, verify anonymous image pulls, both platform manifests, the Compose checksum and the release source. Test integrations with dedicated accounts before relying on them.

## Handbook

Build into an empty directory with the [contributor instructions](../CONTRIBUTING.md). Run `node scripts/handbook/check.mjs OUTPUT_DIRECTORY`. Compare the complete Compose example with the verified release asset when changing the pinned version. Check the proxy override with and without the mail overlay using `docker compose config -q`. Test theme persistence across navigation, the system default, mobile navigation and copy controls.
