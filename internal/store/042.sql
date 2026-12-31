-- A public account alias for native clients. Device passwords remain per-device.
-- Assign it once, including for users created before this migration.
ALTER TABLE users ADD COLUMN reader_username text NOT NULL UNIQUE
 DEFAULT ('rssparrow-' || right(replace(gen_random_uuid()::text, '-', ''), 20))
 CHECK (reader_username ~ '^rssparrow-[0-9a-f]{20}$');
