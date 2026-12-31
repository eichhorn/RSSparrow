ALTER TABLE settings DROP CONSTRAINT settings_icon_preset_check;
ALTER TABLE settings ADD CONSTRAINT settings_icon_preset_check CHECK (icon_preset IN ('singing','pane','rss','classic','singing-color','pane-color','rss-color','classic-color'));
ALTER TABLE feeds ADD COLUMN artwork bytea, ADD COLUMN artwork_version integer NOT NULL DEFAULT 0;
ALTER TABLE articles ADD COLUMN read_at timestamptz, ADD COLUMN updated_at timestamptz;
CREATE INDEX article_activity ON articles(owner,feed,published DESC);
CREATE INDEX article_updates ON articles(owner,updated_at DESC,id DESC) WHERE updated_at IS NOT NULL;
CREATE INDEX article_recent ON articles(owner,read_at DESC,id DESC) WHERE read_at IS NOT NULL;
