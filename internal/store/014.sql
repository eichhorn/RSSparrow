-- Only duplicate representatives participate in event matching.
ALTER TABLE copy_index ADD COLUMN event_id bigint REFERENCES articles ON DELETE SET NULL,
 ADD COLUMN event_terms text[];
CREATE INDEX event_pending ON copy_index(article) WHERE anchor=article AND event_id IS NULL;
CREATE INDEX event_members ON copy_index(event_id);
CREATE INDEX event_groups ON copy_index(owner,event_id) WHERE event_id<>article;
CREATE INDEX event_terms ON copy_index USING gin(event_terms) WHERE event_id=article;

CREATE FUNCTION invalidate_event() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
 IF OLD.event_id=OLD.article THEN
  UPDATE copy_index SET event_id=NULL WHERE event_id=OLD.article AND article<>OLD.article;
 END IF;
 NEW.event_id:=NULL;
 NEW.event_terms:=NULL;
 RETURN NEW;
END $$;
CREATE TRIGGER event_reset BEFORE UPDATE OF anchor ON copy_index
 FOR EACH ROW WHEN (OLD.anchor IS DISTINCT FROM NEW.anchor)
 EXECUTE FUNCTION invalidate_event();
