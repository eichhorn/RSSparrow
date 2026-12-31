CREATE TABLE briefing_preferences(
 owner bigint PRIMARY KEY REFERENCES users ON DELETE CASCADE,
 config jsonb NOT NULL, revision bigint NOT NULL, due timestamptz,
 status text NOT NULL DEFAULT ''
);
CREATE INDEX briefing_due ON briefing_preferences(due) WHERE due IS NOT NULL;
CREATE TABLE briefings(
 id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
 owner bigint NOT NULL REFERENCES users ON DELETE CASCADE,
 created timestamptz NOT NULL DEFAULT now(), expires timestamptz NOT NULL,
 report jsonb NOT NULL, remaining bigint[] NOT NULL
);
CREATE INDEX briefing_history ON briefings(owner,id DESC);
CREATE INDEX briefing_expiry ON briefings(expires);
