CREATE TABLE ai_policy(
 id integer PRIMARY KEY CHECK(id=1), revision bigint NOT NULL DEFAULT 1,
 config jsonb NOT NULL DEFAULT '{}', credential bytea
);
INSERT INTO ai_policy(id) VALUES(1);
CREATE TABLE ai_preferences(
 owner bigint PRIMARY KEY REFERENCES users ON DELETE CASCADE,
 revision bigint NOT NULL DEFAULT 1, config jsonb NOT NULL, credential bytea
);
CREATE TABLE ai_usage(
 owner bigint REFERENCES users ON DELETE CASCADE, month date NOT NULL,
 calls int NOT NULL DEFAULT 0, tokens bigint NOT NULL DEFAULT 0, cost double precision NOT NULL DEFAULT 0,
 unpriced int NOT NULL DEFAULT 0, PRIMARY KEY(owner,month)
);
CREATE TABLE ai_cache(
 owner bigint REFERENCES users ON DELETE CASCADE,
 article bigint REFERENCES articles ON DELETE CASCADE,
 signature bytea NOT NULL, answer jsonb NOT NULL,
 created timestamptz NOT NULL DEFAULT now(), PRIMARY KEY(owner,signature)
);
CREATE INDEX ai_expiry ON ai_cache(created);
CREATE INDEX ai_article ON ai_cache(article);
