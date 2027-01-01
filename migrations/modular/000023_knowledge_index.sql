-- Owner: knowledge, subscriptions are declared through platform/events.
-- Only new tables and route entries, with one initial sweep per existing
-- source family. Keep space for the GIN postings, one integer per unique
-- two-rune term per indexed source, and a receipt per delivery. Stop writes
-- during upgrade. Initial indexing runs in bounded pages after activation.
-- No private documents or raw excerpts in this index. Term pairs are
-- derived data, not a confidentiality mechanism. Protect like source data.
-- Check SELECT kind,finished,processed FROM knowledge.index_runs;
-- and SELECT kind,count(*) FROM knowledge.search_items GROUP BY kind;
-- Before commit rollback is atomic. Afterwards rebuild via the owner API
-- or use a full snapshot plus a forward migration. Do not replay side effects.
CREATE TABLE knowledge.search_items (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    kind text NOT NULL CHECK (kind IN ('material','thread')),
    source_id uuid NOT NULL,
    revision bigint NOT NULL CHECK (revision>0),
    scope_id uuid NOT NULL,
    scope_revision bigint NOT NULL CHECK (scope_revision>0),
    source_time timestamptz NOT NULL,
    terms bigint[] NOT NULL,
    UNIQUE(kind,source_id)
);
CREATE INDEX search_items_terms ON knowledge.search_items USING gin(terms);
CREATE INDEX search_items_time ON knowledge.search_items(source_time DESC,id DESC);

CREATE TABLE knowledge.index_runs (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    kind text NOT NULL CHECK (kind IN ('material','thread')),
    scope_id uuid NOT NULL,
    revision bigint NOT NULL DEFAULT 1 CHECK (revision>0),
    last_id uuid NOT NULL DEFAULT '00000000-0000-0000-0000-000000000000',
    processed bigint NOT NULL DEFAULT 0 CHECK (processed>=0),
    finished boolean NOT NULL DEFAULT false,
    updated_at timestamptz NOT NULL DEFAULT clock_timestamp(),
    UNIQUE(kind,scope_id)
);

INSERT INTO events.routes(consumer,event_name) VALUES
 ('knowledge','community.thread.published'),
 ('knowledge','community.thread.updated'),
 ('knowledge','community.thread.withdrawn'),
 ('knowledge','community.thread.restored'),
 ('knowledge','community.board.changed'),
 ('knowledge','knowledge.collection.changed'),
 ('knowledge','knowledge.material.changed'),
 ('knowledge','knowledge.index.requested');

-- Upgrade uses two resumable scans rather than one task per past edit.
-- In new installations subsequent publications enqueue their own updates.
WITH runs AS (
    INSERT INTO knowledge.index_runs(kind,scope_id)
    SELECT kind,'00000000-0000-0000-0000-000000000000'::uuid
    FROM (VALUES('thread'),('material')) AS kinds(kind)
    WHERE EXISTS (SELECT 1 FROM events.outbox WHERE name IN ('community.thread.published','knowledge.material.changed'))
    RETURNING id
), queued AS (
    INSERT INTO events.outbox(name,schema_version,resource_id,resource_version,correlation_id)
    SELECT 'knowledge.index.requested',1,id,1,gen_random_uuid() FROM runs
    RETURNING event_id
)
INSERT INTO events.deliveries(event_id,consumer)
SELECT event_id,'knowledge' FROM queued;
