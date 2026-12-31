ALTER TABLE articles ADD COLUMN author text NOT NULL DEFAULT '', ADD COLUMN offline_pick boolean NOT NULL DEFAULT false;
ALTER TABLE integrations DROP CONSTRAINT integrations_scope_check,
 ADD CHECK(scope IN ('read','flags','ingest','webhook','workflow'));

-- Receipts outlive the 500-entry UI history. Never retry an ambiguous send automatically.
CREATE TABLE workflow_runs(
 id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
 owner bigint NOT NULL REFERENCES users ON DELETE CASCADE,
 article bigint NOT NULL REFERENCES articles ON DELETE CASCADE,
 edition bigint NOT NULL, name text NOT NULL, definition bytea NOT NULL,
 created timestamptz NOT NULL DEFAULT now(),
 UNIQUE(owner,article,edition,name)
);
CREATE INDEX workflow_article ON workflow_runs(article);
CREATE INDEX workflow_history ON workflow_runs(owner,id DESC);
CREATE TABLE workflow_tasks(
 id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
 run bigint NOT NULL REFERENCES workflow_runs ON DELETE CASCADE,
 kind text NOT NULL, status text NOT NULL DEFAULT 'queued', attempts int NOT NULL DEFAULT 0,
 due timestamptz NOT NULL DEFAULT now(), UNIQUE(run,kind)
);
CREATE INDEX workflow_due ON workflow_tasks(due) WHERE status IN ('queued','running');
CREATE TABLE workflow_wait(
 article bigint PRIMARY KEY REFERENCES articles ON DELETE CASCADE,
 edition bigint NOT NULL, revision bigint NOT NULL, edited boolean NOT NULL,
 due timestamptz NOT NULL DEFAULT now(), expires timestamptz NOT NULL DEFAULT now()+interval '24 hours'
);
CREATE INDEX workflow_wait_due ON workflow_wait(due);
ALTER TABLE workflow_wait ADD COLUMN needs_vector boolean NOT NULL, ADD COLUMN needs_access boolean NOT NULL;
