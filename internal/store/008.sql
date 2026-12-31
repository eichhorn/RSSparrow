CREATE TABLE reading_activity (
 owner bigint NOT NULL REFERENCES users(id) ON DELETE CASCADE,
 article bigint NOT NULL REFERENCES articles(id) ON DELETE CASCADE,
 bucket timestamptz NOT NULL,
 seconds integer NOT NULL CHECK(seconds BETWEEN 1 AND 900),
 PRIMARY KEY(owner,bucket,article)
);
CREATE INDEX activity_article ON reading_activity(article);
CREATE INDEX IF NOT EXISTS article_publication_day ON articles(owner,published DESC);
