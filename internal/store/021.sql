ALTER TABLE feeds
 ADD COLUMN paused boolean NOT NULL DEFAULT false,
 ADD COLUMN adaptive boolean NOT NULL DEFAULT false,
 ADD COLUMN health_alerts boolean NOT NULL DEFAULT false,
 ADD COLUMN last_ok timestamptz,
 ADD COLUMN http_status integer,
 ADD COLUMN latency bigint,
 ADD COLUMN feed_kind text,
 ADD COLUMN feed_encoding text,
 ADD COLUMN redirect_host text,
 ADD COLUMN extraction text,
 ADD COLUMN extracted_at timestamptz,
 ADD COLUMN diagnosis_at timestamptz;

UPDATE feeds SET last_ok=checked WHERE failures=0 AND error IS NULL;

CREATE TABLE feed_hours (
 feed bigint REFERENCES feeds ON DELETE CASCADE,
 bucket timestamptz NOT NULL,
 attempts integer NOT NULL,
 successes integer NOT NULL,
 elapsed bigint NOT NULL,
 slowest bigint NOT NULL,
 last_error text,
 error_at timestamptz,
 PRIMARY KEY(feed,bucket)
);
CREATE INDEX feed_hours_expiry ON feed_hours(bucket);
CREATE INDEX feed_publications ON articles(feed,published DESC);

CREATE FUNCTION reset_health() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
 IF NEW.url IS DISTINCT FROM OLD.url THEN
  DELETE FROM feed_hours WHERE feed=OLD.id;
  NEW.last_ok=NULL; NEW.http_status=NULL; NEW.latency=NULL;
  NEW.feed_kind=NULL; NEW.feed_encoding=NULL; NEW.redirect_host=NULL;
  NEW.extraction=NULL; NEW.extracted_at=NULL; NEW.diagnosis_at=NULL;
  NEW.checked=NULL; NEW.error=NULL; NEW.failures=0;
 END IF;
 RETURN NEW;
END $$;
CREATE TRIGGER feed_health_reset BEFORE UPDATE OF url ON feeds FOR EACH ROW EXECUTE FUNCTION reset_health();

CREATE VIEW feed_diagnostics AS
SELECT f.id,f.owner,f.paused,f.adaptive,f.health_alerts,f.checked,f.last_ok,f.due,
 f.http_status,f.latency,f.feed_kind,f.feed_encoding,f.redirect_host,f.extraction,f.extracted_at,
 f.failures,f.error,f.access_mode,p.latest,p.cadence,
 CASE WHEN f.paused THEN 'paused'
 WHEN f.http_status=410 THEN 'gone'
 WHEN f.http_status=401 THEN 'auth'
 WHEN f.failures>=5 THEN 'unavailable'
 WHEN f.failures>0 OR f.latency>=5000 THEN 'degraded'
 WHEN f.checked IS NULL THEN 'pending'
 WHEN p.cadence IS NOT NULL AND extract(epoch from now())-p.latest>greatest(604800,4*p.cadence) THEN 'inactive'
 ELSE 'healthy' END AS state
FROM feeds f CROSS JOIN LATERAL (
 SELECT max(published) latest,CASE WHEN count(*)>=4 THEN (max(published)-min(published))/greatest(count(*)-1,1) END cadence
 FROM (SELECT DISTINCT published FROM articles WHERE feed=f.id AND published<=extract(epoch from now())::bigint ORDER BY published DESC LIMIT 12) recent
) p;
