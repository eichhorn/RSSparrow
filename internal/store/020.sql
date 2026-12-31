ALTER TABLE feeds ADD COLUMN cleanup text NOT NULL DEFAULT 'off'
 CHECK (cleanup IN ('off', 'ads', 'labels'));
