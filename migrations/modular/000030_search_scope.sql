-- Owner: knowledge. Ordered public-collection / board retrieval, also
-- used when a caller can only search one approved scope. No row changes.
-- Build under the migration lock with writers stopped. Allow temporary
-- sort space plus one B-tree entry per indexed source. Verify with
-- EXPLAIN (ANALYZE, BUFFERS) ... WHERE scope_id=... AND kind=...
-- ORDER BY source_time DESC,id DESC LIMIT 32 and measure total index size.
-- Rollback prior to commit. If necessary drop via a new forward migration.
CREATE INDEX search_items_scope ON knowledge.search_items(scope_id,source_time DESC,id DESC);
