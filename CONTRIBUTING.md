# Contributing to RSSparrow

Start with a [small issue](https://github.com/eichhorn/RSSparrow/issues/new/choose). Identify the affected surface and channel. Report security issues privately as described in [SECURITY.md](SECURITY.md).

1. Create a branch from main. Keep the change focused and include a regression test with synthetic data.
2. Run `sh scripts/check.sh`. For the full suite use a disposable Docker host as described in [verification](docs/verification.md).
3. Update the changelog and relevant guides. To generate the handbook locally, install marked 15 in a temporary directory, add that directory's node_modules to NODE_PATH and run `node scripts/handbook.cjs /tmp/rssparrow-guide`. Serve that directory as a static site.
4. Open a pull request. Include results and screenshots for visible changes. Maintainers review before merging. Dependency updates require the same review.

Only maintainers publish from main. Automation may prepare a change or run checks. Never grant a PR workflow deployment credentials. Follow [release channels](docs/releases.md) to promote a reviewed revision.
