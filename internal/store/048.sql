-- Unconfirmed addresses are never used for account lookup or recovery.
ALTER TABLE users ADD COLUMN pending_email text;
