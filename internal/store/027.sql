ALTER TABLE users ADD COLUMN display_name text NOT NULL DEFAULT '',
 ADD COLUMN totp_label text NOT NULL DEFAULT 'Authenticator';
ALTER TABLE passkeys ADD COLUMN label text NOT NULL DEFAULT '';
