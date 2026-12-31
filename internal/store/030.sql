CREATE TABLE classifiers(
 owner bigint REFERENCES users ON DELETE CASCADE,
 seed bigint REFERENCES articles ON DELETE CASCADE,
 label text NOT NULL, threshold int NOT NULL CHECK(threshold BETWEEN 50 AND 99),
 PRIMARY KEY(owner,seed)
);
CREATE INDEX sessions_by_owner ON sessions(owner,expires);
CREATE INDEX link_expiry ON access_links(expires);
CREATE INDEX limit_expiry ON request_limits(until_at);
