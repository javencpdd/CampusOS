-- Owner: community. Apply offline, taking a reference lock on threads.
-- Existing threads have no tags. At most five entries per edited ordinary
-- post, with one reverse index for exact membership. No data backfill.
-- Verify by filtering a temporary member post by tag in both clients.
-- Use the pre-upgrade instance snapshot or a forward repair after commit.
CREATE TABLE community.thread_tags (
    thread_id uuid NOT NULL REFERENCES community.threads(id) ON DELETE CASCADE,
    tag_norm text COLLATE "C" NOT NULL CHECK (length(tag_norm) BETWEEN 1 AND 96),
    display text NOT NULL CHECK (length(display) BETWEEN 1 AND 24),
    PRIMARY KEY (thread_id, tag_norm)
);
CREATE INDEX thread_tags_by_name ON community.thread_tags(tag_norm, thread_id);
