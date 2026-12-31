CREATE TABLE digest_log(
 id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
 owner bigint NOT NULL REFERENCES users ON DELETE CASCADE,
 issue bigint NOT NULL REFERENCES briefings ON DELETE CASCADE,
 revision bigint NOT NULL, created timestamptz NOT NULL DEFAULT now(),
 outcome text NOT NULL DEFAULT 'sending'
);
CREATE INDEX digest_history ON digest_log(owner,id DESC);
