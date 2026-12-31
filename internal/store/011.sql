ALTER TABLE articles ADD COLUMN labels text[] NOT NULL DEFAULT '{}';
CREATE TABLE rule_sets (
 owner bigint PRIMARY KEY REFERENCES users ON DELETE CASCADE,
 revision bigint NOT NULL, items jsonb NOT NULL
);
CREATE TABLE rule_events (
 id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
 owner bigint NOT NULL REFERENCES users ON DELETE CASCADE,
 article bigint NOT NULL REFERENCES articles ON DELETE CASCADE,
 name text NOT NULL, mark_read boolean NOT NULL, star boolean NOT NULL,
 label text NOT NULL, alert boolean NOT NULL, seen boolean NOT NULL DEFAULT false,
 occurred timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX rule_history ON rule_events(owner,id DESC);
CREATE INDEX rule_article ON rule_events(article);
