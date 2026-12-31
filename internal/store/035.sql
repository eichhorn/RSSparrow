ALTER TABLE settings ADD COLUMN setup_closed boolean NOT NULL DEFAULT false;
UPDATE settings SET setup_closed=true WHERE EXISTS (SELECT FROM users);
CREATE FUNCTION seal_first_run() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
 UPDATE settings SET setup_closed=true WHERE NOT setup_closed;
 RETURN NEW;
END $$;
CREATE TRIGGER first_user AFTER INSERT ON users FOR EACH ROW EXECUTE FUNCTION seal_first_run();

-- NULL preserves earlier per-source choices until the account makes a decision.
ALTER TABLE users ADD COLUMN cache_all boolean, ADD COLUMN newsletter_address text NOT NULL DEFAULT '';
CREATE FUNCTION inherit_cache_policy() RETURNS trigger LANGUAGE plpgsql AS $$
DECLARE policy boolean;
BEGIN
 SELECT cache_all INTO policy FROM users WHERE id=NEW.owner FOR SHARE;
 IF policy IS NOT NULL THEN NEW.precache=policy; END IF;
 RETURN NEW;
END $$;
-- Run after invalidate_extracts resets a changed URL.
CREATE TRIGGER user_cache_policy BEFORE INSERT OR UPDATE OF url,precache ON feeds
 FOR EACH ROW EXECUTE FUNCTION inherit_cache_policy();
