ALTER TABLE articles
 ADD COLUMN archived boolean NOT NULL DEFAULT false,
 ADD COLUMN wake_at timestamptz,
 ADD COLUMN wake_unread boolean NOT NULL DEFAULT false,
 ADD COLUMN filing_op text,
 ADD CHECK (NOT archived OR wake_at IS NULL);
CREATE INDEX wake_due ON articles(wake_at) WHERE wake_at IS NOT NULL;
CREATE INDEX archive_owner ON articles(owner,id DESC) WHERE archived;
CREATE INDEX article_labels ON articles USING gin(labels);
ALTER TABLE reader_undo ADD COLUMN old_archive boolean, ADD COLUMN old_wake timestamptz, ADD COLUMN old_unread boolean;
ALTER TABLE rule_events ADD COLUMN archive boolean NOT NULL DEFAULT false, ADD COLUMN snooze integer NOT NULL DEFAULT 0;
CREATE TABLE label_styles (
 owner bigint NOT NULL REFERENCES users ON DELETE CASCADE,
 name text NOT NULL, color text NOT NULL, icon text NOT NULL,
 PRIMARY KEY(owner,name)
);
