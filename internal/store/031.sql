ALTER TABLE settings ADD COLUMN push_key bytea;

CREATE TABLE notices (
 id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
 owner bigint NOT NULL REFERENCES users ON DELETE CASCADE,
 kind text NOT NULL CHECK(kind IN ('rule','down','up','brief')),
 event bigint UNIQUE REFERENCES rule_events ON DELETE CASCADE,
 feed bigint REFERENCES feeds ON DELETE CASCADE,
 briefing bigint REFERENCES briefings ON DELETE CASCADE,
 occurred timestamptz NOT NULL DEFAULT now(),
 seen boolean NOT NULL DEFAULT false
);
CREATE INDEX notices_inbox ON notices(owner,id DESC);
CREATE INDEX notices_unread ON notices(owner,id DESC) WHERE NOT seen;
CREATE INDEX notices_expiry ON notices(occurred);
CREATE INDEX notices_feed ON notices(feed);
CREATE INDEX notices_brief ON notices(briefing);

-- Import existing alerts before installing delivery triggers.
INSERT INTO notices(owner,kind,event,occurred,seen)
 SELECT owner,'rule',id,occurred,seen FROM rule_events
 WHERE alert AND occurred>now()-interval '30 days' ORDER BY id;

CREATE TABLE push_devices (
 session_key bytea PRIMARY KEY REFERENCES sessions(digest) ON DELETE CASCADE,
 token bytea UNIQUE NOT NULL, endpoint bytea NOT NULL,
 rules boolean NOT NULL, health boolean NOT NULL, briefs boolean NOT NULL,
 due timestamptz NOT NULL DEFAULT now(), attempts int NOT NULL DEFAULT 0,
 status int NOT NULL DEFAULT 0, tested timestamptz
);
CREATE TABLE push_queue (
 device bytea REFERENCES push_devices ON DELETE CASCADE,
 notice bigint REFERENCES notices ON DELETE CASCADE,
 PRIMARY KEY(device,notice)
);
CREATE INDEX push_notice ON push_queue(notice);

CREATE FUNCTION notify_reader() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
 IF TG_TABLE_NAME='rule_events' THEN
  IF TG_OP='INSERT' AND NEW.alert THEN
   INSERT INTO notices(owner,kind,event,seen) VALUES(NEW.owner,'rule',NEW.id,NEW.seen);
  ELSIF TG_OP='UPDATE' AND NEW.alert THEN
   UPDATE notices SET seen=NEW.seen WHERE event=NEW.id;
  END IF;
 ELSIF TG_TABLE_NAME='briefings' THEN
  INSERT INTO notices(owner,kind,briefing) VALUES(NEW.owner,'brief',NEW.id);
 ELSIF NEW.health_alerts AND NOT NEW.paused AND OLD.url=NEW.url AND
   ((NEW.failures>=5 AND OLD.failures<5) OR (NEW.failures=0 AND OLD.failures>=5)) THEN
  INSERT INTO notices(owner,kind,feed) VALUES(NEW.owner,CASE WHEN NEW.failures=0 THEN 'up' ELSE 'down' END,NEW.id);
 END IF;
 RETURN NEW;
END $$;
CREATE TRIGGER alert_notice AFTER INSERT OR UPDATE OF seen ON rule_events FOR EACH ROW EXECUTE FUNCTION notify_reader();
CREATE TRIGGER brief_notice AFTER INSERT ON briefings FOR EACH ROW EXECUTE FUNCTION notify_reader();
CREATE TRIGGER feed_notice AFTER UPDATE OF failures ON feeds FOR EACH ROW EXECUTE FUNCTION notify_reader();

CREATE FUNCTION enqueue_notice() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
 INSERT INTO push_queue(device,notice)
 SELECT d.session_key,NEW.id FROM push_devices d JOIN sessions s ON s.digest=d.session_key
 WHERE s.owner=NEW.owner AND s.expires>now() AND NOT NEW.seen AND
 CASE NEW.kind WHEN 'rule' THEN d.rules WHEN 'brief' THEN d.briefs ELSE d.health END;
 RETURN NEW;
END $$;
CREATE TRIGGER enqueue_push AFTER INSERT ON notices FOR EACH ROW EXECUTE FUNCTION enqueue_notice();
