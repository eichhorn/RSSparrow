-- Rebuild strict projections only. Keep the original article and reading state.
UPDATE articles SET filter_pending=true WHERE feed IN
 (SELECT id FROM feeds WHERE ad_policy LIKE 'strict:%');
DELETE FROM article_extracts WHERE feed IN
 (SELECT id FROM feeds WHERE ad_policy LIKE 'strict:%');
