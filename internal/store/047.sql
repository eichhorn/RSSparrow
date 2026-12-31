-- Optional display label only. Authentication always uses the configured issuer.
ALTER TABLE settings ADD COLUMN oidc_label text NOT NULL DEFAULT '' CHECK (length(oidc_label)<=48);
