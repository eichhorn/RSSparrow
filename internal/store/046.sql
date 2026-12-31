-- Zero means all eligible unread articles per feed. Keep explicit choices
-- and per-feed legacy overrides. New accounts inherit the new default.
ALTER TABLE users ALTER COLUMN cache_all SET DEFAULT true,
 ADD COLUMN cache_per_feed integer NOT NULL DEFAULT 0 CHECK(cache_per_feed>=0);
CREATE INDEX unread_preload ON articles(feed,published DESC,id DESC)
 WHERE NOT is_read AND NOT archived AND url LIKE 'https://%'
 AND access_state NOT IN ('premium','registration','consent');

CREATE VIEW preload_targets AS
 SELECT a.id, f.id AS feed, f.owner
 FROM feeds f JOIN users u ON u.id=f.owner
 CROSS JOIN LATERAL (
  SELECT id FROM articles
  WHERE feed=f.id AND NOT is_read AND NOT archived AND url LIKE 'https://%'
    AND access_state NOT IN ('premium','registration','consent')
  ORDER BY published DESC,id DESC LIMIT nullif(u.cache_per_feed,0)
 ) a
 WHERE f.precache AND NOT f.paused AND u.enabled AND f.access_mode<>'subscriber'
 AND f.url<>'https://instapaper.invalid/read-later';
