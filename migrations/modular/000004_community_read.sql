-- Owner: community. Sort active member-visible threads and filter an
-- author's own board using keyset pagination without loading every row.
-- Two btree indexes proportional to the published subsets. Building inside
-- the installation transaction takes a SHARE lock and blocks writes on
-- community.threads. Stop writers before upgrading, reserve index space.
-- Check with instance status and EXPLAIN (ANALYZE,BUFFERS) on list queries.
-- On failure the transaction rolls back. After commit use a forward fix or
-- restore the full installation snapshot, never edit migration history.
CREATE INDEX threads_member_feed ON community.threads(created_at DESC,id DESC)
    WHERE status='published' AND visibility='members';
CREATE INDEX threads_mine_board ON community.threads(author_id,board_id,created_at DESC,id DESC)
    WHERE status='published';
