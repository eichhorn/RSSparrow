CREATE TABLE sharing_apps (
 service text PRIMARY KEY, config bytea NOT NULL, revision bigint GENERATED ALWAYS AS IDENTITY UNIQUE
);
CREATE TABLE sharing_links (
 owner bigint REFERENCES users(id) ON DELETE CASCADE,
 app bigint REFERENCES sharing_apps(revision) ON DELETE CASCADE,
 credential bytea NOT NULL, connected timestamptz NOT NULL DEFAULT now(), PRIMARY KEY(owner,app)
);
CREATE TABLE sharing_flows (
 owner bigint REFERENCES users(id) ON DELETE CASCADE,
 app bigint REFERENCES sharing_apps(revision) ON DELETE CASCADE,
 session_hash bytea NOT NULL, nonce text NOT NULL UNIQUE, verifier text NOT NULL, target text NOT NULL,
 expires timestamptz NOT NULL DEFAULT now()+interval '10 minutes', PRIMARY KEY(owner,app)
);
CREATE TABLE sharing_events (
 id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY, owner bigint REFERENCES users(id) ON DELETE CASCADE,
 article bigint NOT NULL, title text NOT NULL, service text NOT NULL, status text NOT NULL,
 created timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX sharing_recent ON sharing_events(owner,id DESC);
