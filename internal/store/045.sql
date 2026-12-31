-- An incremental feed can be empty even for a populated account.
-- Rebuild the initial snapshot once. Preserve all queued writes, links and grants.
UPDATE instapaper_sync
 SET since_time=0, due=now(), last_success=NULL;
