CREATE TABLE sync_devices (
 id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
 owner bigint NOT NULL REFERENCES users ON DELETE CASCADE,
 name text NOT NULL,
 verifier bytea UNIQUE NOT NULL,
 token_hash bytea UNIQUE NOT NULL,
 created timestamptz NOT NULL DEFAULT now(),
 last_used timestamptz
);
CREATE INDEX sync_owner ON sync_devices(owner);
CREATE FUNCTION revoke_disabled_devices() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
 DELETE FROM sync_devices WHERE owner=NEW.id;
 RETURN NEW;
END $$;
CREATE TRIGGER revoke_devices AFTER UPDATE OF enabled ON users
 FOR EACH ROW WHEN (NOT NEW.enabled) EXECUTE FUNCTION revoke_disabled_devices();

-- Stable arrival time even when the source backdates an item.
ALTER TABLE articles ADD COLUMN crawled timestamptz NOT NULL DEFAULT now();
