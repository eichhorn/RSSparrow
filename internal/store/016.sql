ALTER TABLE feeds ADD COLUMN priority text NOT NULL DEFAULT 'auto'
 CHECK (priority IN ('auto','high','normal','low'));
CREATE INDEX feed_publication ON articles(feed,published DESC);
