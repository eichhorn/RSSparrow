-- Removing consent also removes the derived data. No provider credentials here.
CREATE TABLE search_jobs (
 owner bigint PRIMARY KEY REFERENCES users ON DELETE CASCADE,
 generation bigint GENERATED ALWAYS AS IDENTITY UNIQUE,
 stamp text NOT NULL, days int NOT NULL, use_full boolean NOT NULL,
 automatic boolean NOT NULL, due timestamptz DEFAULT now(),
 issue text NOT NULL DEFAULT '', dimensions int NOT NULL DEFAULT 0,
 seconds_per_item double precision NOT NULL DEFAULT 0
);
CREATE INDEX search_due ON search_jobs(due) WHERE due IS NOT NULL;
CREATE TABLE search_vectors (
 generation bigint REFERENCES search_jobs(generation) ON DELETE CASCADE,
 article bigint REFERENCES articles ON DELETE CASCADE,
 edition bigint NOT NULL, extracted timestamptz, embedding real[] NOT NULL,
 PRIMARY KEY(generation,article)
);
CREATE INDEX search_article ON search_vectors(article);
CREATE FUNCTION revoke_search() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
 IF TG_TABLE_NAME='ai_policy' THEN DELETE FROM search_jobs;
 ELSE DELETE FROM search_jobs WHERE owner=OLD.owner;
 END IF;
 RETURN NULL;
END $$;
CREATE TRIGGER search_policy AFTER UPDATE OR DELETE ON ai_policy FOR EACH ROW EXECUTE FUNCTION revoke_search();
CREATE TRIGGER search_prefs AFTER UPDATE OR DELETE ON ai_preferences FOR EACH ROW EXECUTE FUNCTION revoke_search();
