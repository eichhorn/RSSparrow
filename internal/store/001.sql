CREATE TABLE users (
 id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
 login text NOT NULL UNIQUE,
 verifier bytea NOT NULL,
 role text NOT NULL CHECK (role IN ('Admin','User')),
 enabled boolean NOT NULL DEFAULT true,
 preferences jsonb NOT NULL DEFAULT '{}'
);
CREATE TABLE sessions (
 digest bytea PRIMARY KEY,
 owner bigint NOT NULL REFERENCES users ON DELETE CASCADE,
 expires timestamptz NOT NULL
);
CREATE INDEX session_expiry ON sessions(expires);
CREATE TABLE settings (
 id integer PRIMARY KEY CHECK(id=1),
 title text NOT NULL,
 poll_seconds integer NOT NULL CHECK(poll_seconds BETWEEN 300 AND 86400)
);
INSERT INTO settings VALUES (1,'RSSparrow',1800);
CREATE TABLE feeds (
 id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
 owner bigint NOT NULL REFERENCES users ON DELETE CASCADE,
 url text NOT NULL, title text NOT NULL, alias text NOT NULL DEFAULT '',
 folders text[] NOT NULL DEFAULT '{}', muted boolean NOT NULL DEFAULT false,
 due timestamptz NOT NULL DEFAULT now(), lease timestamptz,
 generation bigint NOT NULL DEFAULT 0, checked timestamptz,
 failures integer NOT NULL DEFAULT 0, error text, etag text, modified text,
 UNIQUE(owner,url), UNIQUE(owner,id)
);
CREATE INDEX feeds_due ON feeds(due,id);
CREATE INDEX feed_labels ON feeds USING gin(folders);
CREATE TABLE articles (
 id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
 owner bigint NOT NULL, feed bigint NOT NULL, uid bytea NOT NULL,
 title text NOT NULL, url text NOT NULL, content text NOT NULL,
 published bigint NOT NULL, is_read boolean NOT NULL DEFAULT false, starred boolean NOT NULL DEFAULT false,
 search tsvector GENERATED ALWAYS AS
   (to_tsvector('simple'::regconfig,title || ' ' || content)) STORED,
 FOREIGN KEY(owner,feed) REFERENCES feeds(owner,id) ON DELETE CASCADE,
 UNIQUE(feed,uid)
);
CREATE INDEX timeline ON articles(owner,id DESC);
CREATE INDEX feed_timeline ON articles(owner,feed,id DESC);
CREATE INDEX unread ON articles(owner,id DESC) WHERE NOT is_read;
CREATE INDEX unread_per_feed ON articles(owner,feed) WHERE NOT is_read;
CREATE INDEX starred ON articles(owner,id DESC) WHERE starred;
CREATE INDEX article_search ON articles USING gin(search);
