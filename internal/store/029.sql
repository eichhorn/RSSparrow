ALTER TABLE sessions ADD COLUMN sid bigint GENERATED ALWAYS AS IDENTITY UNIQUE, ADD COLUMN agent text NOT NULL DEFAULT '', ADD COLUMN seen timestamptz NOT NULL DEFAULT now();
ALTER TABLE users ADD COLUMN verified_email text UNIQUE, ADD COLUMN last_login timestamptz;
ALTER TABLE settings ADD COLUMN verify_signup boolean NOT NULL DEFAULT false, ADD COLUMN invitations boolean NOT NULL DEFAULT false, ADD COLUMN audit_days integer NOT NULL DEFAULT 90;
CREATE TABLE access_links(id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY, digest bytea UNIQUE NOT NULL, kind text NOT NULL, address text NOT NULL, account bigint REFERENCES users ON DELETE CASCADE, expires timestamptz NOT NULL, UNIQUE(kind,address));
CREATE TABLE access_log(id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,at timestamptz NOT NULL DEFAULT now(), principal bigint, event text NOT NULL, target bigint, success boolean NOT NULL);
CREATE INDEX access_time ON access_log(at);
CREATE TABLE request_limits(bucket bytea PRIMARY KEY, attempts integer NOT NULL, until_at timestamptz NOT NULL);
CREATE TABLE more_otp(id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,owner bigint NOT NULL REFERENCES users ON DELETE CASCADE,label text NOT NULL,secret bytea NOT NULL,last_step bigint NOT NULL);
CREATE INDEX more_otp_owner ON more_otp(owner);
CREATE FUNCTION login_seen() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
 UPDATE users SET last_login=now() WHERE id=NEW.owner;
 INSERT INTO access_log(principal,event,success) VALUES(NEW.owner,'session.created',true);
 DELETE FROM access_log WHERE at<now()-make_interval(days=>(SELECT audit_days FROM settings));
 DELETE FROM request_limits WHERE until_at<now();
 DELETE FROM access_links WHERE expires<now();
 RETURN NEW;
END $$;
CREATE TRIGGER login_seen AFTER INSERT ON sessions FOR EACH ROW EXECUTE FUNCTION login_seen();
