-- Metadata only. Removing an anchor queues its remaining copies for matching.
CREATE TABLE copy_index (
 article bigint PRIMARY KEY REFERENCES articles ON DELETE CASCADE,
 owner bigint NOT NULL REFERENCES users ON DELETE CASCADE,
 anchor bigint REFERENCES articles ON DELETE SET NULL,
 reason text NOT NULL DEFAULT '',
 link_key bytea, body_key bytea, samples bigint[],
 separate boolean NOT NULL DEFAULT false
);
CREATE INDEX copy_pending ON copy_index(article) WHERE anchor IS NULL;
CREATE INDEX copy_members ON copy_index(owner,anchor);
CREATE INDEX copy_groups ON copy_index(owner,anchor) WHERE anchor<>article AND NOT separate;
CREATE INDEX copy_anchor ON copy_index(anchor);
CREATE INDEX copy_links ON copy_index(owner,link_key) WHERE anchor=article AND link_key IS NOT NULL;
CREATE INDEX copy_texts ON copy_index(owner,body_key) WHERE anchor=article AND body_key IS NOT NULL;
CREATE INDEX copy_samples ON copy_index USING gin(samples) WHERE anchor=article;
INSERT INTO copy_index(article,owner) SELECT id,owner FROM articles;

CREATE FUNCTION queue_copy() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
 IF TG_OP='INSERT' THEN
  INSERT INTO copy_index(article,owner) VALUES(NEW.id,NEW.owner);
 ELSIF (OLD.title,OLD.content,OLD.url,OLD.published) IS DISTINCT FROM
       (NEW.title,NEW.content,NEW.url,NEW.published) THEN
  UPDATE copy_index SET anchor=NULL,reason='' WHERE article=NEW.id OR anchor=NEW.id;
 END IF;
 RETURN NULL;
END $$;
CREATE TRIGGER copy_queue AFTER INSERT OR UPDATE OF title,content,url,published ON articles
 FOR EACH ROW EXECUTE FUNCTION queue_copy();
