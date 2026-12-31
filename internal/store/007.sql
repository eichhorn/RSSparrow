ALTER TABLE articles ADD COLUMN read_op text, ADD COLUMN star_op text;
CREATE TABLE reader_undo (
 owner bigint NOT NULL REFERENCES users(id) ON DELETE CASCADE,
 operation text NOT NULL, article bigint NOT NULL REFERENCES articles(id) ON DELETE CASCADE,
 was_read boolean, was_starred boolean, read_time timestamptz,
 expires timestamptz NOT NULL DEFAULT now()+interval '60 seconds',
 PRIMARY KEY(owner,operation,article)
);
CREATE INDEX undo_expiry ON reader_undo(expires);
CREATE INDEX undo_article ON reader_undo(article);
CREATE TABLE reader_positions (
 article bigint NOT NULL REFERENCES articles(id) ON DELETE CASCADE,
 full_text boolean NOT NULL, fraction integer NOT NULL CHECK (fraction BETWEEN 0 AND 10000),
 revision bigint NOT NULL DEFAULT 1, PRIMARY KEY(article,full_text)
);
