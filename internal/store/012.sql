ALTER TABLE users ADD COLUMN keep_history boolean NOT NULL DEFAULT true,
 ADD COLUMN history_days integer NOT NULL DEFAULT 90 CHECK(history_days BETWEEN 1 AND 365),
 ADD COLUMN history_limit integer NOT NULL DEFAULT 10 CHECK(history_limit BETWEEN 1 AND 30),
 ADD COLUMN reopen_updates boolean NOT NULL DEFAULT false,
 ADD COLUMN ignore_spacing boolean NOT NULL DEFAULT true;
ALTER TABLE feeds ADD COLUMN keep_history boolean;
ALTER TABLE articles ADD COLUMN edition bigint NOT NULL DEFAULT 1,
 ADD COLUMN opened_edition bigint, ADD COLUMN edition_at timestamptz;
ALTER TABLE articles ALTER COLUMN edition_at SET DEFAULT now();

CREATE TABLE article_versions (
 article bigint NOT NULL REFERENCES articles ON DELETE CASCADE,
 edition bigint NOT NULL, title text NOT NULL, content text NOT NULL,
 observed timestamptz, replaced timestamptz NOT NULL DEFAULT now(),
 PRIMARY KEY(article,edition)
);
CREATE INDEX versions_age ON article_versions(replaced);

CREATE FUNCTION track_edition() RETURNS trigger LANGUAGE plpgsql AS $$
DECLARE cfg record;
BEGIN
 SELECT coalesce(f.keep_history,u.keep_history) enabled,u.history_limit,u.reopen_updates,u.ignore_spacing
 INTO STRICT cfg FROM users u JOIN feeds f ON f.owner=u.id WHERE f.id=OLD.feed;
 IF cfg.ignore_spacing AND
   btrim(regexp_replace(OLD.title,'[[:space:]]+',' ','g'))=btrim(regexp_replace(NEW.title,'[[:space:]]+',' ','g')) AND
   btrim(regexp_replace(OLD.content,'[[:space:]]+',' ','g'))=btrim(regexp_replace(NEW.content,'[[:space:]]+',' ','g'))
 THEN
   NEW.title:=OLD.title; NEW.content:=OLD.content;
 ELSE
   NEW.edition:=OLD.edition+1;
   NEW.edition_at:=now();
   IF cfg.enabled THEN
     INSERT INTO article_versions(article,edition,title,content,observed)
     VALUES(OLD.id,OLD.edition,OLD.title,OLD.content,OLD.edition_at);
     DELETE FROM article_versions WHERE article=OLD.id AND edition<=NEW.edition-cfg.history_limit-1;
     NEW.updated_at:=now();
     IF cfg.reopen_updates AND OLD.is_read THEN
       NEW.is_read:=false; NEW.read_op:=NULL;
     END IF;
   END IF;
 END IF;
 IF NEW.edition=OLD.edition AND NEW.url=OLD.url AND NEW.thumbnail=OLD.thumbnail THEN RETURN NULL; END IF;
 RETURN NEW;
END $$;
CREATE TRIGGER revision_capture BEFORE UPDATE OF title,content ON articles
 FOR EACH ROW WHEN (OLD.title IS DISTINCT FROM NEW.title OR OLD.content IS DISTINCT FROM NEW.content)
 EXECUTE FUNCTION track_edition();
