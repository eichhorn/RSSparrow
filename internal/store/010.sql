CREATE TABLE saved_searches (
 owner bigint PRIMARY KEY REFERENCES users ON DELETE CASCADE,
 revision bigint NOT NULL,
 items jsonb NOT NULL
);
