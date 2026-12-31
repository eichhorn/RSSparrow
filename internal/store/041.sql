-- Retry strict cleanup on older entries lacking retained HTML.
UPDATE articles SET filter_pending=true WHERE feed_markup='' AND feed IN
 (SELECT id FROM feeds WHERE ad_policy LIKE 'strict:%');
