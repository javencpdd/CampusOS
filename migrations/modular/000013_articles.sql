-- Owners: community (threads.kind), publishing (article versions and current
-- reference metadata). Thread IDs and object IDs are logical across owners.
-- Constant default assigns existing plain posts without a rewrite. The CHECK
-- scans existing rows under a DDL lock. Plan a maintenance window on large
-- deployments. Budget for JSON revisions, text projections and references.
-- Verify status and SELECT kind,count(*) FROM community.threads GROUP BY kind.
-- Roll back DDL before commit. After publishing restore originals and database
-- together or repair forward. Never drop revisions to downgrade a writer.
ALTER TABLE community.threads ADD COLUMN kind text NOT NULL DEFAULT 'post'
    CHECK (kind IN ('post','article','mutualaid','secondhand'));

CREATE SCHEMA publishing;
CREATE TABLE publishing.articles (
    thread_id uuid PRIMARY KEY,
    current_revision bigint NOT NULL CHECK (current_revision>0),
    updated_at timestamptz NOT NULL DEFAULT clock_timestamp()
);
-- Revision numbers follow the associated community version at save time.
-- Moderation can advance thread versions without changing the document.
CREATE TABLE publishing.revisions (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    thread_id uuid NOT NULL REFERENCES publishing.articles(thread_id) ON DELETE RESTRICT,
    revision bigint NOT NULL CHECK (revision>0),
    blocks jsonb NOT NULL CHECK (jsonb_typeof(blocks)='array' AND jsonb_array_length(blocks) BETWEEN 1 AND 300),
    created_at timestamptz NOT NULL DEFAULT clock_timestamp(),
    UNIQUE(thread_id,revision)
);
CREATE TABLE publishing.attachments (
    id uuid PRIMARY KEY,
    thread_id uuid NOT NULL REFERENCES publishing.articles(thread_id) ON DELETE RESTRICT,
    object_id uuid NOT NULL,
    position integer NOT NULL CHECK (position BETWEEN 0 AND 7),
    name text NOT NULL,
    media_type text NOT NULL,
    size_bytes bigint NOT NULL CHECK (size_bytes>0),
    caption text NOT NULL CHECK (length(caption)<=120),
    inline_image boolean NOT NULL,
    UNIQUE(thread_id,position),
    UNIQUE(thread_id,object_id)
);
CREATE INDEX attachments_by_object ON publishing.attachments(object_id);
