ALTER TABLE users ALTER COLUMN verifier DROP NOT NULL,
 ADD COLUMN issuer text, ADD COLUMN subject text,
 ADD COLUMN folders text[] NOT NULL DEFAULT '{}',
 ADD COLUMN revision bigint NOT NULL DEFAULT 0,
 ADD CONSTRAINT identity_source CHECK (
 (issuer IS NULL AND subject IS NULL AND verifier IS NOT NULL) OR
 (issuer IS NOT NULL AND subject IS NOT NULL AND verifier IS NULL)),
 ADD UNIQUE(issuer,subject);
ALTER TABLE settings ADD COLUMN app_icon bytea, ADD COLUMN favicon bytea;
CREATE TABLE login_attempts (
 state text PRIMARY KEY, browser text NOT NULL, nonce text NOT NULL,
 verifier text NOT NULL, expires timestamptz NOT NULL
);
CREATE FUNCTION catalog_change() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
 UPDATE users SET revision=revision+1 WHERE id=coalesce(NEW.owner, OLD.owner);
 RETURN NULL;
END $$;
CREATE TRIGGER catalog_changes AFTER INSERT OR DELETE OR UPDATE OF folders,alias,muted,url ON feeds
 FOR EACH ROW EXECUTE FUNCTION catalog_change();
ALTER TABLE articles ADD COLUMN thumbnail text NOT NULL DEFAULT '';
