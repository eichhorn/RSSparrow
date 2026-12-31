CREATE TABLE integrations(
 id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
 owner bigint NOT NULL REFERENCES users ON DELETE CASCADE,
 name text NOT NULL, scope text NOT NULL CHECK(scope IN ('read','flags','ingest','webhook')),
 digest bytea UNIQUE, destination bytea, expires timestamptz NOT NULL,
 attempted timestamptz, delivered boolean
);
CREATE INDEX integration_owner ON integrations(owner);
CREATE TABLE hook_queue(
 hook bigint REFERENCES integrations ON DELETE CASCADE,
 article bigint REFERENCES articles ON DELETE CASCADE,
 due timestamptz DEFAULT now(), attempts int DEFAULT 0,
 PRIMARY KEY(hook,article)
);
CREATE INDEX pending_hooks ON hook_queue(due);
CREATE FUNCTION enqueue_hook() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
 IF current_setting('rssparrow.importing',true) IS DISTINCT FROM 'yes' THEN
 INSERT INTO hook_queue(hook,article) SELECT id,NEW.id FROM integrations WHERE owner=NEW.owner AND scope='webhook' AND expires>now();
 END IF;
 RETURN NEW;
END $$;
CREATE TRIGGER hook_insert AFTER INSERT ON articles FOR EACH ROW EXECUTE FUNCTION enqueue_hook();
