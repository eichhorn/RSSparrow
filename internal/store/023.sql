CREATE TABLE backup_plan (
 id int PRIMARY KEY CHECK(id=1), hours int NOT NULL DEFAULT 0 CHECK(hours IN(0,6,12,24,168)),
 retain int NOT NULL DEFAULT 7 CHECK(retain BETWEEN 1 AND 90), due timestamptz NOT NULL DEFAULT now(),
 requested boolean NOT NULL DEFAULT false, heartbeat timestamptz
);
INSERT INTO backup_plan(id) VALUES(1);
CREATE TABLE backup_runs (
 id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY, started timestamptz DEFAULT now(), finished timestamptz,
 status text NOT NULL, filename text NOT NULL UNIQUE, bytes bigint, schema_version int NOT NULL
);
