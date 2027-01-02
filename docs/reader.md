# Make the reader yours

Start with **Add feed**. Paste a site address to discover its feeds, browse Discover by interest or use Release Watch for GitHub releases. Check the source, choose a name and folder, then subscribe. For an existing library, import an OPML file in Settings instead.

## Adding a feed

In **Add feed → URL**, enter a domain, paste an article address or use a direct RSS or Atom link. RSSparrow adds `https://` to bare domains. If an article has no feed link, the reader checks the homepage. When several feeds appear, choose one and confirm.

| Enter | Main feed | Also available in Discover |
| --- | --- | --- |
| `tagesschau.de` | tagesschau | News → tagesschau |
| `spiegel.de` | DER SPIEGEL headlines | News → DER SPIEGEL · Schlagzeilen |
| `golem.de` or `rss.golem.de` | Golem.de, all news | Technology → Golem.de |
| `heise.de` | heise online | Technology → heise online |

For MIT Technology Review, enter `technologyreview.com` or `https://www.technologyreview.com/feed/`. To follow one section, paste its direct feed URL or choose a specific suggestion such as **Discover → Politics → DER SPIEGEL · Politik**.

Other websites work too. RSSparrow looks for links on the page, including links to a feed directory or a dedicated feed host. It then tries [common feed paths](architecture.md#feed-decoding-and-discovery) such as `/feed/`, `/blog/index.xml` and `/?feed=rss2` if needed. Sites that hide links behind a sign-in or use an unusual path may still require a direct feed URL.

To follow releases, paste a public GitHub repository address such as `github.com/eichhorn/RSSparrow` or its `/releases` page. A repository URL ending in `.git` also works. RSSparrow checks that the release feed has entries before offering it.

If the reader reports an unsupported encoding or invalid data, try an alternate RSS or Atom feed from the publisher. For a feed over 2 MB, try a narrower topic. Feed Health shows the source encoding for supported feeds.

## Daily reading

Open a feed to see unread articles. As you read, the unread count drops and each story stays in place with a read marker. When you switch to another feed or view and return, only unread stories appear. Mark a story unread before leaving to keep it on the list.

To find a story again, open the feed’s context menu and choose **Show all articles**. This option also appears when there are no unread articles. Choose **Show unread only** to start a fresh list. Leaving the feed also resets the choice. You can still search read stories or browse them in a folder.

- **All articles** collects your subscriptions. **Unread** narrows the queue. Opening a story displays it in the reader.
- **Starred** is a collection of favorites. **Read later** is a queue of things to come back to. You can use both on one story.
- **Archive** moves an article out of the active queue while keeping it available in the archive. Restore it to bring it back. Archiving is not a permanent backup.
- Drag a feed onto another folder or use **Move to folder**. Dropping on Unfiled removes its folder memberships. The subscription stays active.

## Customize your sidebar

Open **Settings → Reading → Sidebar views** to show or hide **Starred**, **Read later**, **Archive** and **Notifications** individually. Hiding a view keeps its articles and notification settings. You can still open the inbox under **Settings → Notifications**.

Feeds start in alphabetical order. Drag a feed above or below another feed in its folder. A line marks where it will land. You can also right-click a feed, long-press it or press **Shift+F10** and choose **Move up** or **Move down**. Choose **Sort feeds alphabetically** to reset just that folder. Each folder remembers its own order, including Unfiled. New subscriptions follow manually ordered feeds.

Drag a folder heading above or below another folder to move it with its feeds. The folder menu also offers **Move up**, **Move down** and **Sort folders alphabetically**. Resetting the folder order preserves the order of feeds within each folder. RSSparrow saves both choices with your account.

## Full-text details

In full-text mode, open **… → Full-text details** to check how many elements were filtered or when the article was preloaded. Choose **Show without cleanup** to compare the original content, **Apply cleanup** to switch back or **Reload** to refresh a preloaded copy. These controls appear only when relevant. Loading errors and requests for cookie choices stay in the article.

## Full-text cookies

If the publisher asks for a cookie choice, open **Full-text cookies** from the article or the feed editor. Select the HTTPS article host and a duration under **Remember for**.

1. Select **Open cookie preferences in preview** and make your choice on the publisher page. Never sign in there. The preview closes after three minutes.
2. Select **Test** to check whether RSSparrow can read the article. This leaves your saved settings unchanged.
3. Select **Verify and save** to repeat the check and save the permitted preferences if extraction succeeds. When you started from the article, the reader reloads it.

**Unlimited** is the default for new choices. You can also choose 1, 7, 30 or 90 days. The publisher can expire or invalidate cookies sooner. Existing choices keep their original deadlines. Saving replaces the encrypted choice for this feed. **Remove cookies** deletes the stored copy in RSSparrow. To change your decision with the publisher, visit the original site.

If your server lacks the [optional preview](browser.md), use **Enter cookies manually**. Choose your preferences on the original site and copy only consent cookie names and values from your browser's developer tools. Never paste passwords, login or session cookies, or complete cookie headers.

## General

| Setting | How to use it |
| --- | --- |
| Appearance | Choose theme and typography. List quick actions expose shortcuts directly on article rows. Subtle animations smooth transitions. Administrators can change the instance name and icons under Branding. |
| Reading | Choose ordering and reading behavior. Use Read later locally or link a personal Instapaper account. Recently read lets you return to stories you opened. |
| Regional | New accounts start in English. Choose your language and time preferences here. Check the time zone before scheduling actions. |
| Keyboard shortcuts | Press ? to inspect bindings, edit a shortcut and press ? again to close. Avoid browser-reserved keys. |
| Notifications | Review the inbox, select events and test delivery. Browser push also needs permission on this device. Check quiet hours when troubleshooting. |
| Offline reading | Server precaching prepares stories centrally. Device copies let this browser read offline. Review cache size and clear local copies on shared devices. Browser storage limits still apply. |

## Sources

Open **Subscriptions**, select a feed and check **Feed health** for recent checks, errors and polling behavior. Test a stalled feed before changing its interval. Under **Paywall & subscription**, choose whether to check article access. Detection cannot grant access to paid content.

**Noise Control** adjusts source priorities. **Ad blocker** filters article content. Begin with Standard and override a feed if important text disappears. **Newsletters** imports mail from a dedicated inbox. **OPML** moves subscription lists between readers. It does not back up accounts or article state.

## Tools

**Smart Rules** automate incoming articles. For example, choose Title contains, enter Sponsored, then preview matches. Under Filing choose the exclusion action to hide matches. Check the preview for false positives before enabling it. Alternatively, star a match or request a notification.

**Insights** switches between reading activity and publishing volume. Read compares active reading time, stories and minutes by source. Published counts stories in your library by publication date. A prolific source may take little of your time.

**Smart search** controls indexing. **Reading assistant** controls language and summaries. Check the selected provider before sending article content to an external service. **Article history** controls how revisions are retained and compared.

## Account and devices

Use **My account** to check your profile and role. Under **Security**, register a passkey, review two-factor options and revoke sessions on lost devices. Store recovery codes separately. For **External readers**, use the displayed server endpoint, generated alias and a separate app password per client. Revoke that credential when retiring a device. **My data** covers personal data transfers.

## Administration

1. **Users** manages roles and accounts. Use an accessible email address for recovery. Keep an administrator available while changing authentication.
2. **Authentication** groups sign-in policy, OpenID Connect and access logs. Test the callback in a private window before enforcing SSO. Review invitations and audit retention.
3. **Mail delivery** sets the sender, transport and credentials. Confirm receipt before relying on verification or password resets.
4. **AI providers** sets models, endpoints and limits for the assistant. Connecting a paid provider can incur charges.
5. **Backups** shows scheduling and recent runs when the maintenance service is configured. Test recovery independently.

Open **About** for the installed version, channel, source and component licenses. Expand **Release notes** to read what changed in your version, then open an older version to see its highlights. The notes are included with the app and require no connection to GitHub.

Include version and channel in bug reports. Remove personal URLs and credentials from screenshots.
