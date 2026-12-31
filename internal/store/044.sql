-- An imported bookmark has a source for the article FK, never a subscription.
CREATE VIEW feed_subscriptions AS SELECT * FROM feeds
 WHERE url <> 'https://instapaper.invalid/read-later' WITH LOCAL CHECK OPTION;
CREATE INDEX articles_owner_link ON articles(owner,md5(url));

-- Scheduling state and outbound intent belong to one personal OAuth grant.
-- Disconnects cascade only to these two tables. Articles stay in the library.
CREATE TABLE instapaper_sync (
 owner bigint PRIMARY KEY, app bigint NOT NULL,
 FOREIGN KEY(owner,app) REFERENCES sharing_links(owner,app) ON DELETE CASCADE,
 since_time bigint NOT NULL DEFAULT 0, last_success timestamptz,
 due timestamptz NOT NULL DEFAULT now(), retry_after timestamptz, failures integer NOT NULL DEFAULT 0,
 issue text NOT NULL DEFAULT '', lease text, lease_end timestamptz
);
CREATE TABLE instapaper_items (
 owner bigint NOT NULL REFERENCES instapaper_sync(owner) ON DELETE CASCADE,
 article bigint NOT NULL REFERENCES articles(id) ON DELETE CASCADE,
 bookmark bigint, remote_archived boolean NOT NULL DEFAULT false,
 command text NOT NULL DEFAULT '' CHECK(command IN ('','save','archive','skipped')),
 seq bigint NOT NULL DEFAULT 1, changed timestamptz NOT NULL DEFAULT now(),
 PRIMARY KEY(owner,article)
);
CREATE INDEX instapaper_remote ON instapaper_items(owner,bookmark) WHERE bookmark IS NOT NULL;
CREATE INDEX instapaper_pending ON instapaper_items(owner,changed) WHERE command IN ('save','archive');
INSERT INTO instapaper_sync(owner,app)
 SELECT l.owner,l.app FROM sharing_links l JOIN sharing_apps a ON a.revision=l.app WHERE a.service='instapaper-v2';
