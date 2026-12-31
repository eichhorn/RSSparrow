-- Scheduling is account-wide. Device subscriptions still narrow the categories.
CREATE TABLE notice_preferences (
 owner bigint PRIMARY KEY REFERENCES users ON DELETE CASCADE,
 revision bigint NOT NULL, config jsonb NOT NULL
);
ALTER TABLE notices ADD COLUMN cadence text NOT NULL DEFAULT 'instant',
 ADD COLUMN release_at timestamptz;
UPDATE notices SET release_at=occurred;
CREATE INDEX notice_batches ON notices(owner,release_at DESC) WHERE cadence IN ('daily','weekly');

-- Half-open local intervals. PostgreSQL resolves repeated wall times to the
-- later occurrence, so one scheduled slot cannot fire twice in autumn.
CREATE FUNCTION notice_allowed_at(p jsonb, moment timestamptz) RETURNS timestamptz
LANGUAGE plpgsql STABLE AS $$
DECLARE
 wall timestamp;
 lo time;
 hi time;
BEGIN
 IF NOT coalesce((p->>'quiet')::boolean,false) THEN RETURN moment; END IF;
 wall:=moment AT TIME ZONE (p->>'zone');
 lo:=(p->>'start')::time;
 hi:=(p->>'end')::time;
 IF (lo<hi AND wall::time>=lo AND wall::time<hi)
 OR (lo>hi AND (wall::time>=lo OR wall::time<hi)) THEN
  RETURN ((wall::date + (wall::time>=hi)::int) + hi) AT TIME ZONE (p->>'zone');
 END IF;
 RETURN moment;
END $$;

CREATE FUNCTION notice_slot(p jsonb, mode text, moment timestamptz) RETURNS timestamptz
LANGUAGE plpgsql STABLE AS $$
DECLARE
 local_day date;
 slot timestamptz;
BEGIN
 IF mode='inbox' THEN RETURN NULL; END IF;
 IF mode='instant' THEN RETURN notice_allowed_at(p,moment); END IF;
 local_day:=(moment AT TIME ZONE (p->>'zone'))::date;
 IF mode='weekly' THEN
  local_day:=local_day+((7+(p->>'weekday')::int-extract(isodow FROM local_day)::int)%7);
 END IF;
 slot:=(local_day+(p->>'clock')::time) AT TIME ZONE (p->>'zone');
 IF slot<=moment THEN
  local_day:=local_day+CASE WHEN mode='weekly' THEN 7 ELSE 1 END;
  slot:=(local_day+(p->>'clock')::time) AT TIME ZONE (p->>'zone');
 END IF;
 RETURN notice_allowed_at(p,slot);
END $$;

CREATE FUNCTION schedule_notice() RETURNS trigger LANGUAGE plpgsql AS $$
DECLARE p jsonb;
BEGIN
 SELECT config INTO p FROM notice_preferences WHERE owner=NEW.owner;
 NEW.cadence:=coalesce(p->>(CASE NEW.kind WHEN 'rule' THEN 'rules' WHEN 'brief' THEN 'briefs' ELSE 'health' END),'instant');
 NEW.release_at:=notice_slot(p,NEW.cadence,NEW.occurred);
 RETURN NEW;
END $$;
CREATE TRIGGER schedule_notice BEFORE INSERT ON notices FOR EACH ROW EXECUTE FUNCTION schedule_notice();

CREATE OR REPLACE FUNCTION enqueue_notice() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
 IF NEW.release_at IS NOT NULL AND NOT NEW.seen THEN
 INSERT INTO push_queue(device,notice)
 SELECT d.session_key,NEW.id FROM push_devices d JOIN sessions s ON s.digest=d.session_key
 WHERE s.owner=NEW.owner AND s.expires>now() AND
 CASE NEW.kind WHEN 'rule' THEN d.rules WHEN 'brief' THEN d.briefs ELSE d.health END;
 END IF;
 RETURN NEW;
END $$;
