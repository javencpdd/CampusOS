-- Owner: community. Personal lists include owner-only and archived posts.
-- Build in a maintenance window. The table scan blocks concurrent writes
-- and needs workspace and WAL for non-post items in published state only.
-- Verify EXPLAIN for a missing type filtered by author, including deep pages.
-- No data changes. A transaction abort preserves the previous indexes.
-- After commit use a forward migration to drop the index if needed.
CREATE INDEX threads_mine_kind ON community.threads(author_id,kind,created_at DESC,id DESC)
    WHERE status='published' AND kind<>'post';
