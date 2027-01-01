-- Owner: community. Reply authors and like actors are logical identity IDs.
-- Parent references restrict removal. Withdrawing a parent hides children
-- without deleting evidence of actions or modifying personal preferences.
-- Space is proportional to reply bodies, distinct likes, and indexes below.
-- Only creation and brief FK locks on threads, no backfill or table rewrite.
-- Verify status and SELECT count(*) FROM community.likes WHERE num_nonnulls(thread_id, reply_id) <> 1.
-- Failed changes roll back together. After commit restore a verified
-- snapshot or use a forward correction, never delete published interactions.
CREATE TABLE community.replies (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    thread_id uuid NOT NULL REFERENCES community.threads(id) ON DELETE RESTRICT,
    author_id uuid NOT NULL,
    body text NOT NULL CHECK (length(btrim(body)) BETWEEN 1 AND 5000),
    status text NOT NULL DEFAULT 'published' CHECK (status IN ('published','withdrawn')),
    revision bigint NOT NULL DEFAULT 1 CHECK (revision>0),
    created_at timestamptz NOT NULL DEFAULT clock_timestamp(),
    updated_at timestamptz NOT NULL DEFAULT clock_timestamp()
);
CREATE INDEX replies_by_thread ON community.replies(thread_id,created_at DESC,id DESC) WHERE status='published';
CREATE TABLE community.likes (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    actor_id uuid NOT NULL,
    thread_id uuid REFERENCES community.threads(id) ON DELETE RESTRICT,
    reply_id uuid REFERENCES community.replies(id) ON DELETE RESTRICT,
    active boolean NOT NULL DEFAULT true,
    revision bigint NOT NULL DEFAULT 1 CHECK (revision>0),
    changed_at timestamptz NOT NULL DEFAULT clock_timestamp(),
    CHECK (num_nonnulls(thread_id,reply_id)=1),
    UNIQUE NULLS NOT DISTINCT(actor_id,thread_id,reply_id)
);
CREATE INDEX likes_thread ON community.likes(thread_id) WHERE active AND thread_id IS NOT NULL;
CREATE INDEX likes_reply ON community.likes(reply_id) WHERE active AND reply_id IS NOT NULL;
