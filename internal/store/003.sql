-- Keep uploaded artwork when switching to a built-in icon.
ALTER TABLE settings ADD COLUMN icon_preset text CHECK (icon_preset IN ('singing','pane','rss'));
