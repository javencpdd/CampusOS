-- Owner: community. Stable, optimistic version for owner changes.
-- Brief exclusive lock on community.boards. The constant default needs no
-- rewrite on PostgreSQL 16. CHECK validation scans existing boards.
-- Allow a stop-write window and a bigint per board on subsequent writes.
-- Verify instance status and SELECT min(revision) FROM community.boards.
-- Roll back atomically on error. After commit restore a verified snapshot
-- or apply a forward migration, never lower a version on an active board.
ALTER TABLE community.boards
    ADD COLUMN revision bigint NOT NULL DEFAULT 1 CHECK (revision > 0);
