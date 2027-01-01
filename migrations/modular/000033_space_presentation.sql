-- Owner: space. Optional member-page settings have no asset references.
-- Existing profiles keep their current visibility and empty overrides.
-- The constant default avoids rewriting rows on PostgreSQL 16. Install
-- under the normal offline migration lock. On failure abort the transaction.
-- Verify SELECT count(*) FROM space.profiles WHERE jsonb_typeof(presentation)
-- <> 'object'; expect zero. Restore a complete snapshot after live writes.
ALTER TABLE space.profiles ADD COLUMN presentation jsonb NOT NULL DEFAULT '{}'::jsonb
    CHECK (jsonb_typeof(presentation)='object' AND octet_length(presentation::text)<=8192);
