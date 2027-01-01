-- Owner: platform/events. Only new, initially empty routes and deliveries.
-- Each registered consumer adds a small reference row per subscribed event,
-- with one due-work index and one receipt/dead-letter history per consumer.
-- The outbox FK takes a brief lock. Events remain immutable, no cascades.
-- Add subscriptions with a transactional backfill in the consumer migration.
-- Verify instance status and SELECT consumer,state,count(*) FROM events.deliveries GROUP BY consumer,state.
-- Before commit rollback is atomic. Afterwards use a verified full snapshot
-- or a forward migration, never reset acknowledged deliveries in place.
CREATE TABLE events.routes (
    consumer text NOT NULL CHECK (length(consumer) BETWEEN 1 AND 100),
    event_name text NOT NULL CHECK (event_name <> ''),
    PRIMARY KEY (event_name,consumer)
);

CREATE TABLE events.deliveries (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    event_id uuid NOT NULL REFERENCES events.outbox(event_id) ON DELETE RESTRICT,
    consumer text NOT NULL CHECK (length(consumer) BETWEEN 1 AND 100),
    state text NOT NULL DEFAULT 'ready' CHECK (state IN ('ready','leased','done','dead')),
    generation bigint NOT NULL DEFAULT 0 CHECK (generation>=0),
    attempts integer NOT NULL DEFAULT 0 CHECK (attempts BETWEEN 0 AND 32),
    available_at timestamptz NOT NULL DEFAULT clock_timestamp(),
    updated_at timestamptz NOT NULL DEFAULT clock_timestamp(),
    completed_at timestamptz,
    reason text NOT NULL DEFAULT '' CHECK (reason IN ('','failed','expired','unsupported')),
    UNIQUE (consumer,event_id),
    CHECK ((state='done')=(completed_at IS NOT NULL)),
    CHECK (state<>'dead' OR reason<>'')
);
CREATE INDEX deliveries_due ON events.deliveries(consumer,available_at,id)
    WHERE state IN ('ready','leased');
CREATE INDEX deliveries_dead ON events.deliveries(updated_at DESC,id DESC)
    WHERE state='dead';
