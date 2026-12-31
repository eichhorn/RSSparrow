ALTER TABLE settings ADD COLUMN mail_config bytea;
CREATE TABLE mail_limits(owner bigint PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE,period timestamptz NOT NULL,total int NOT NULL);
