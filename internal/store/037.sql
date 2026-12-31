CREATE TABLE inboxes (
 owner bigint PRIMARY KEY REFERENCES users ON DELETE CASCADE,
 config bytea NOT NULL, active boolean NOT NULL, revision bigint NOT NULL DEFAULT 1,
 validity bigint NOT NULL DEFAULT 0, last_uid bigint NOT NULL DEFAULT 0,
 due timestamptz NOT NULL DEFAULT now(), busy_until timestamptz,
 history jsonb NOT NULL DEFAULT '[]'
);
CREATE INDEX inbox_due ON inboxes(due) WHERE active;
ALTER TABLE users ADD COLUMN mail_signature text NOT NULL DEFAULT '',
 ADD COLUMN mail_personal boolean NOT NULL DEFAULT false;
ALTER TABLE sharing_events ADD COLUMN recipient bytea, ADD COLUMN retry bytea,
 ADD COLUMN failure text;
