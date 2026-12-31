-- Existing clients keep read/star access without new privileges.
ALTER TABLE sync_devices
 ADD COLUMN client text NOT NULL DEFAULT 'other',
 ADD COLUMN access_level text NOT NULL DEFAULT 'flags' CHECK(access_level IN ('read','flags','manage')),
 ADD COLUMN rich boolean NOT NULL DEFAULT false,
 ADD COLUMN expires_at timestamptz,
 ADD COLUMN last_sync timestamptz,
 ADD COLUMN last_error text,
 ADD COLUMN error_at timestamptz;

ALTER TABLE articles ADD COLUMN sync_version bigint NOT NULL DEFAULT 1,
 ADD COLUMN sync_changed timestamptz;
CREATE FUNCTION reader_changes() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
 IF (NEW.is_read,NEW.starred,NEW.edition) IS DISTINCT FROM (OLD.is_read,OLD.starred,OLD.edition) THEN
  NEW.sync_version:=OLD.sync_version+1;
  NEW.sync_changed:=clock_timestamp();
 END IF;
 RETURN NEW;
END $$;
CREATE TRIGGER sync_changes BEFORE UPDATE OF is_read,starred,title,content ON articles
 FOR EACH ROW EXECUTE FUNCTION reader_changes();
