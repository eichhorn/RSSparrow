-- Keep publisher text and search/history intact. Expose sanitized projections.
ALTER TABLE users ADD COLUMN ad_policy text NOT NULL DEFAULT 'off';
ALTER TABLE feeds ADD COLUMN ad_override text NOT NULL DEFAULT 'inherit',
 ADD COLUMN ad_policy text NOT NULL DEFAULT 'off';
ALTER TABLE articles ADD COLUMN feed_markup text NOT NULL DEFAULT '',
 ADD COLUMN filtered_body text, ADD COLUMN blocked_thumbnail boolean NOT NULL DEFAULT false,
 ADD COLUMN extract_changed timestamptz, ADD COLUMN filter_version bigint NOT NULL DEFAULT 1,
 ADD COLUMN filter_pending boolean NOT NULL DEFAULT false;
CREATE INDEX filter_queue ON articles(id DESC) WHERE filter_pending;
CREATE TABLE filter_lists (
 id integer PRIMARY KEY CHECK(id BETWEEN 0 AND 2), payload bytea, checked timestamptz,
 saved timestamptz, rule_count integer NOT NULL DEFAULT 0, failed boolean NOT NULL DEFAULT false
);
INSERT INTO filter_lists(id) VALUES(0),(1),(2);

CREATE FUNCTION set_ad_policy() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
 IF NEW.ad_override='inherit' THEN
   SELECT ad_policy INTO NEW.ad_policy FROM users WHERE id=NEW.owner;
 ELSE NEW.ad_policy:=NEW.ad_override;
 END IF;
 IF TG_OP='UPDATE' AND NEW.ad_policy IS DISTINCT FROM OLD.ad_policy THEN
   DELETE FROM article_extracts WHERE feed=OLD.id;
   UPDATE articles SET filter_pending=true WHERE feed=OLD.id;
   NEW.etag:=NULL;
   NEW.modified:=NULL;
   NEW.due:=now();
 END IF;
 RETURN NEW;
END $$;
CREATE TRIGGER set_ad_policy BEFORE INSERT OR UPDATE OF ad_override ON feeds
 FOR EACH ROW EXECUTE FUNCTION set_ad_policy();

-- Preserve the exact column order and types of the original visibility view.
DO $$
DECLARE cols text;
BEGIN
 SELECT string_agg(CASE attname
  WHEN 'content' THEN 'coalesce(a.filtered_body,a.content) AS content'
  WHEN 'thumbnail' THEN 'CASE WHEN a.blocked_thumbnail THEN '''' ELSE a.thumbnail END AS thumbnail'
  ELSE format('a.%I',attname) END,',' ORDER BY attnum) INTO cols
 FROM pg_attribute WHERE attrelid='visible_articles'::regclass AND attnum>0 AND NOT attisdropped;
 EXECUTE 'CREATE OR REPLACE VIEW visible_articles AS SELECT '||cols||
 ' FROM articles a WHERE a.access_state<>''premium'' OR NOT EXISTS(SELECT 1 FROM feeds f WHERE f.id=a.feed AND f.access_mode=''hide'')';
END $$;
CREATE FUNCTION filter_revision() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
 NEW.sync_changed:=clock_timestamp();
 NEW.sync_version:=OLD.sync_version+1;
 NEW.filter_version:=OLD.filter_version+1;
 RETURN NEW;
END $$;
CREATE TRIGGER zz_filter_revision BEFORE UPDATE OF filtered_body,blocked_thumbnail ON articles
 FOR EACH ROW WHEN ((NEW.filtered_body,NEW.blocked_thumbnail) IS DISTINCT FROM (OLD.filtered_body,OLD.blocked_thumbnail))
 EXECUTE FUNCTION filter_revision();

CREATE FUNCTION extract_ready() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
 UPDATE articles SET extract_changed=clock_timestamp() WHERE id=NEW.article;
 RETURN NEW;
END $$;
CREATE TRIGGER extract_ready AFTER UPDATE OF payload ON article_extracts
 FOR EACH ROW WHEN (NEW.payload IS DISTINCT FROM OLD.payload) EXECUTE FUNCTION extract_ready();
