ALTER TABLE feeds ADD COLUMN precache boolean NOT NULL DEFAULT false;
CREATE TABLE article_extracts (
 article bigint PRIMARY KEY REFERENCES articles ON DELETE CASCADE,
 feed bigint NOT NULL REFERENCES feeds ON DELETE CASCADE,
 token text NOT NULL,
 next_try timestamptz NOT NULL,
 saved timestamptz,
 payload bytea,
 issue text
);
CREATE INDEX extract_feed ON article_extracts(feed);
CREATE INDEX extract_expiry ON article_extracts(next_try);
CREATE FUNCTION clear_feed_extracts() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
 IF NEW.url IS DISTINCT FROM OLD.url THEN NEW.precache=false; END IF;
 IF (NEW.url,NEW.cleanup,NEW.precache,NEW.access_mode,NEW.consent_data,NEW.subscriber_data)
    IS DISTINCT FROM (OLD.url,OLD.cleanup,OLD.precache,OLD.access_mode,OLD.consent_data,OLD.subscriber_data) THEN
  DELETE FROM article_extracts WHERE feed=OLD.id;
 END IF;
 RETURN NEW;
END $$;
CREATE TRIGGER invalidate_extracts BEFORE UPDATE OF url,cleanup,precache,access_mode,consent_data,subscriber_data ON feeds
 FOR EACH ROW EXECUTE FUNCTION clear_feed_extracts();
CREATE FUNCTION clear_article_extract() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
 DELETE FROM article_extracts WHERE article=OLD.id;
 RETURN NEW;
END $$;
CREATE TRIGGER invalidate_extract AFTER UPDATE ON articles FOR EACH ROW
 WHEN (OLD.edition<>NEW.edition OR OLD.url<>NEW.url OR (OLD.access_state<>NEW.access_state AND NEW.access_state='premium'))
 EXECUTE FUNCTION clear_article_extract();
