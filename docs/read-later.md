# Read later

Use the bookmark button or the default **Z** shortcut to move a story out of the active list. Click the bookmark again to remove it from Read later. A star remains independent. Use **Article actions → Read later until** for an optional return date in the reader's time zone. The calendar can also mark the story unread on return. **Edit return date → Clear date** keeps it saved without a deadline.

The API accepts `later` for an undated save, `snooze` with a local date and zone for a scheduled save, and `restore` to remove it. The list also accepts the previous `snoozed` filter. Existing reminders, shortcuts and clock preferences still work. Both kinds share one filing state. A null PostgreSQL wake time means no reminder, a finite timestamp schedules a return, and positive infinity keeps the item saved until a manual action. JSON uses a boolean `later` with a nullable finite `wake`. Undo and portable transfers preserve both states. Older previews cannot render infinite timestamps. Use a matching backup for a downgrade.

## Optional Instapaper connection

Read later works without an Instapaper account, a provider connection or application registration. Existing articles stay in RSSparrow when you connect or disconnect.

An administrator registers one OAuth application per self-hosted installation. Each reader decides whether to connect their personal account. Your browser returns directly to your installation, which exchanges the authorization code with Instapaper. This flow uses no central RSSparrow service.

### Choose who can connect

| Intended use | Instapaper requirements |
| --- | --- |
| Test with the account that registers the application | New applications start in **Owner Only** mode. Instapaper accepts local callback addresses in this mode. For a test on the same machine, use the reader's loopback address. |
| Let other Instapaper accounts connect | Every registered callback must use HTTPS and a fully qualified public domain name. Remove local and IP callbacks before submitting the application for human review. Only the developer account can connect until Instapaper approves the application. |

Keep a separate Owner Only application for local development if you need both modes. The Instapaper application owner and the RSSparrow administrator can be different people.

### Register the application as an administrator

1. Open RSSparrow at the address people will use. Go to **Settings → Reading → Instapaper** and open the setup guide. Copy the full callback URI shown for this address.
2. Open [Instapaper application registration](https://www.instapaper.com/developers/applications/create) and sign in with the Instapaper account that will own the application. If you already have an application for this installation, edit it instead.
3. Enter the callback URI exactly as copied. Include the scheme, host, port if present, and full path. The path ends in `/api/v1/instapaper/callback`. For a mounted reader, the mount comes before that suffix. Register each additional reader address on its own line. The OpenID Connect callback for reader sign-in serves a different purpose.
4. Save the registration. Store the client secret securely when Instapaper shows it. It is displayed only once. The Consumer Key supplies the client ID and the Consumer Secret supplies the client secret.
5. Return to RSSparrow, enter both values in the guide and save the application. The instance is ready for a personal connection. The first successful authorization verifies these credentials.

The supplied Compose stacks provide the encryption key through `RSSPARROW_APP_ENCRYPTION_KEY_FILE`. Keep that key safe when restoring or moving the instance. Keep client secrets out of images, repositories and Compose files. Exclude callback queries, tokens, form bodies and authorization headers from logs.

### Connect a personal account

Choose **Settings → Reading → Instapaper → Connect**. Sign in at Instapaper, review the access request and approve it. Return to RSSparrow in the same browser session within ten minutes. Check the displayed username. Choose **Disconnect** to stop future sends. A request already in progress may still complete.

### What syncs

A personal connection imports existing bookmarks, including those in folders. Open **Read later** for active ones and **Archive** for archived ones. RSSparrow reuses matching stories and stores the title, link, description, author and date for new ones. Private uploads use an Instapaper reader link. This is bookmark sync. It does not mirror private full text, folders, highlights, tags, likes or reading progress.

| Action | Result |
| --- | --- |
| Save in Instapaper | The next sync adds the story to Read later. |
| Manually save in RSSparrow, with or without a reminder | The local save and queue entry commit together. Eligible links are sent directly by this installation. |
| Archive or remove a linked story from Read later | The remote bookmark moves to Archive. There is no permanent delete request. |
| Restore a linked bookmark from Archive | It returns to the reading list. |
| Delete at Instapaper | RSSparrow unlinks the remote ID and retains an active saved copy in Archive. |
| Edit a reminder, let it expire, star or mark read | These actions stay local. Automatic feed rules do not send new links. |

**Settings → Reading → Instapaper** shows the last successful sync, linked items, pending work and local-only links. The first import starts automatically for existing connections after upgrade. New saves wake the queue within seconds. The regular poll runs every 15 minutes. Use **Sync now** to request an earlier refresh. Check the one-time option to include eligible links saved locally before connecting. It is unchecked by default. Local-only items are not uploaded just because you connect.

A failed request leaves local articles in place. Retries back off and API rate limits pause work for at least 15 minutes. If a link is sensitive or rejected, it stays local. Known marketing parameters and fragments are stripped. Ordinary parameters such as an article ID are retained. The server checks DNS before sending. A public URL can still contain personal information. Read later sends the URL only. No account password or personal token is required in the setup wizard.

Disconnecting stops future sync and drops the queue and bookmark mappings. A request already in flight can finish. Articles remain local. Reconnecting imports the linked library again. Back up the database before upgrading. An older image must use a matching pre-upgrade database.

### Manage an existing installation

- **Upgrade from v0.3.0.6.** If the first import appeared empty, leave the account connected. The upgrade automatically checks Home, Archive and each folder again, then catches up on recent changes. Check the sync status under **Settings → Reading → Instapaper**.
- **Connection expired.** Start again in the same browser session. Starting a new connection replaces any earlier pending attempt for that user.
- **Callback rejected.** Compare the registered URI with the one displayed at the exact reader address used to connect. Check the scheme, hostname, port, mount and trailing slash.
- **Change applications.** Check the number of connected accounts before removing the application. Removal disconnects every linked account on the installation. Register the replacement and have each reader reconnect. Revoke retired grants at Instapaper.
- **Upgrade from v0.3.0.3.** If the optional token overlay was enabled, remove `compose.instapaper.yaml` from your deployment command and the old reader and token settings from your environment. Recreate the API without that mount. Revoke the old personal token at Instapaper. A legacy preference cannot authorize a new connection.

See [Instapaper authentication](https://www.instapaper.com/developers/overview/authentication) and the [v2 API](https://www.instapaper.com/developers/).
