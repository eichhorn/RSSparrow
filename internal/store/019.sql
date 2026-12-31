ALTER TABLE feeds ADD COLUMN access_mode text NOT NULL DEFAULT 'all' CHECK(access_mode IN ('all','highlight','hide','subscriber')), ADD COLUMN subscriber_data bytea;
ALTER TABLE articles ADD COLUMN access_state text NOT NULL DEFAULT 'unknown', ADD COLUMN access_reason text NOT NULL DEFAULT '', ADD COLUMN access_checked timestamptz;
CREATE INDEX access_recent ON articles(feed,id DESC);
CREATE VIEW visible_articles AS SELECT a.* FROM articles a WHERE a.access_state <> 'premium' OR NOT EXISTS (SELECT 1 FROM feeds f WHERE f.id=a.feed AND f.access_mode='hide');
CREATE FUNCTION reset_access() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
 IF NEW.url IS DISTINCT FROM OLD.url THEN
 IF TG_TABLE_NAME='feeds' THEN
 NEW.access_mode='all';
 NEW.subscriber_data=NULL;
 UPDATE articles SET access_state='unknown',access_reason='',access_checked=NULL WHERE feed=OLD.id;
 ELSE
 NEW.access_state='unknown';
 NEW.access_reason='';
 NEW.access_checked=NULL;
 END IF;
 END IF;
 RETURN NEW;
END $$;
CREATE TRIGGER feed_access BEFORE UPDATE OF url ON feeds FOR EACH ROW EXECUTE FUNCTION reset_access();
CREATE TRIGGER article_access BEFORE UPDATE OF url ON articles FOR EACH ROW EXECUTE FUNCTION reset_access();
