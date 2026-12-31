-- Keep original definitions for recovery, outside the active rule and search lists.
-- Historical article assignments, styles and examples remain dormant for rollback.
CREATE TABLE retired_036 (
 owner bigint PRIMARY KEY REFERENCES users ON DELETE CASCADE,
 rules jsonb, searches jsonb
);
INSERT INTO retired_036(owner,rules,searches)
 SELECT u.id,r.items,s.items FROM users u
 LEFT JOIN rule_sets r ON r.owner=u.id LEFT JOIN saved_searches s ON s.owner=u.id
 WHERE EXISTS(SELECT FROM jsonb_array_elements(r.items) x WHERE x ? 'seed' OR coalesce(x->>'label','')<>'' OR x->>'query' ~* '(^|[[:space:](-])label:')
 OR EXISTS(SELECT FROM jsonb_array_elements(s.items) x WHERE x->>'query' ~* '(^|[[:space:](-])label:');

-- Remove obsolete actions. If a retired stop rule could have prevented a later
-- action, pause subsequent rules for review. Never drop a condition in isolation.
WITH expanded AS (
 SELECT owner,x,n,coalesce(x->>'seed','0')<>'0'
 OR coalesce(x->>'query','') ~* '(^|[[:space:](-])label:'
 OR (coalesce(x->>'label','')<>'' AND NOT (
 x @> '{"star":true}' OR x @> '{"read":true}' OR x @> '{"archive":true}' OR x @> '{"alert":true}'
 OR x @> '{"offline":true}' OR x @> '{"instapaper":true}' OR x @> '{"notion":true}' OR x @> '{"summary":true}'
 OR coalesce(x->>'mail','')<>'' OR coalesce(x->>'hook','0')<>'0' OR coalesce(x->>'snooze','0')<>'0')) AS retired
 FROM rule_sets CROSS JOIN LATERAL jsonb_array_elements(items) WITH ORDINALITY AS t(x,n)
), marked AS (
 SELECT *,bool_or(retired AND x @> '{"stop":true,"enabled":true}') OVER(PARTITION BY owner ORDER BY n) AS pause FROM expanded
), cleaned AS (
 SELECT owner,coalesce(jsonb_agg((x-'seed'-'label') || CASE WHEN pause THEN '{"enabled":false}' ELSE '{}' END::jsonb ORDER BY n)
 FILTER(WHERE NOT retired),'[]') AS items FROM marked GROUP BY owner
)
UPDATE rule_sets r SET items=c.items,revision=r.revision+1 FROM cleaned c WHERE c.owner=r.owner AND r.items<>c.items;

UPDATE saved_searches s SET items=coalesce((
 SELECT jsonb_agg(CASE WHEN x->>'mode'='semantic' THEN x || '{"mode":"hybrid"}' ELSE x END ORDER BY n)
 FROM jsonb_array_elements(s.items) WITH ORDINALITY AS t(x,n)
 WHERE coalesce(x->>'mode','')<>'' OR coalesce(x->>'query','') !~* '(^|[[:space:](-])label:'
),'[]'),revision=revision+1 WHERE items::text ~* 'label:|semantic';

UPDATE users SET preferences=(preferences-'budget'-'labelsClosed') #- '{keys,budgetView}' #- '{keys,labels}'
 WHERE preferences ?| ARRAY['budget','labelsClosed'] OR preferences->'keys' ?| ARRAY['labels','budgetView'];
ALTER TABLE rule_events ALTER COLUMN label SET DEFAULT '';
