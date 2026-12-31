ALTER TABLE settings
 ADD COLUMN local_login boolean NOT NULL DEFAULT true,
 ADD COLUMN signup boolean NOT NULL DEFAULT false,
 ADD COLUMN local_policy text NOT NULL DEFAULT 'optional'
 CHECK(local_policy IN ('optional','either','totp','passkey','both')),
 ADD CHECK(local_login OR NOT signup);
ALTER TABLE users ADD COLUMN totp_secret bytea,
 ADD COLUMN totp_step bigint NOT NULL DEFAULT -1,
 ADD COLUMN factor_version bigint NOT NULL DEFAULT 0,
 ADD COLUMN key_handle uuid NOT NULL DEFAULT gen_random_uuid();
CREATE UNIQUE INDEX user_key_handle ON users(key_handle);
CREATE TABLE passkeys (
 id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
 owner bigint NOT NULL REFERENCES users ON DELETE CASCADE,
 credential_id bytea NOT NULL UNIQUE,
 credential jsonb NOT NULL,
 created timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX passkeys_owner ON passkeys(owner);
CREATE TABLE backup_codes (
 owner bigint NOT NULL REFERENCES users ON DELETE CASCADE,
 digest bytea NOT NULL,
 PRIMARY KEY(owner,digest)
);
CREATE TABLE auth_steps (
 digest bytea PRIMARY KEY,
 owner bigint REFERENCES users ON DELETE CASCADE,
 data jsonb NOT NULL,
 expires timestamptz NOT NULL DEFAULT now()+interval '5 minutes'
);
CREATE INDEX auth_steps_expiry ON auth_steps(expires);
CREATE FUNCTION invalidate_local_steps() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
 IF NOT NEW.enabled THEN
  NEW.factor_version:=OLD.factor_version+1;
 END IF;
 RETURN NEW;
END $$;
CREATE TRIGGER invalidate_local_steps BEFORE UPDATE OF enabled ON users
 FOR EACH ROW EXECUTE FUNCTION invalidate_local_steps();
