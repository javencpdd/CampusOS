-- Owner: connectors. No secrets or material text. Each delivery is a
-- revocable reference to a single published edition and approved endpoint.
-- No past events are enqueued. The only existing table touched is the route
-- map. Size by active subscriptions times publications, at most 3 attempts
-- per delivery. Verify indexes, the route and zero initial subscriptions.
-- Recovery: disable subscriptions. Never replay unresolved network attempts
-- from a restored snapshot. Reconcile them with independent receiver records.
CREATE TABLE connectors.subscriptions (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    endpoint_id uuid NOT NULL UNIQUE,
    endpoint_digest text NOT NULL CHECK(endpoint_digest ~ '^[0-9a-f]{64}$'),
    collection_id uuid NOT NULL,
    collection_revision bigint NOT NULL CHECK(collection_revision>0),
    idempotent boolean NOT NULL,
    enabled boolean NOT NULL DEFAULT true,
    revision bigint NOT NULL DEFAULT 1 CHECK(revision>0),
    changed_at timestamptz NOT NULL DEFAULT clock_timestamp()
);
CREATE INDEX subscriptions_active ON connectors.subscriptions(collection_id,collection_revision) WHERE enabled;

CREATE TABLE connectors.deliveries (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    subscription_id uuid NOT NULL REFERENCES connectors.subscriptions(id) ON DELETE RESTRICT,
    subscription_revision bigint NOT NULL CHECK(subscription_revision>0),
    endpoint_id uuid NOT NULL,
    endpoint_digest text NOT NULL CHECK(endpoint_digest ~ '^[0-9a-f]{64}$'),
    idempotent boolean NOT NULL,
    event_id uuid NOT NULL,
    occurred_at timestamptz NOT NULL,
    collection_id uuid NOT NULL,
    collection_revision bigint NOT NULL CHECK(collection_revision>0),
    material_id uuid NOT NULL,
    material_revision bigint NOT NULL CHECK(material_revision>0),
    state text NOT NULL DEFAULT 'pending' CHECK(state IN ('pending','sending','retry','sent','skipped','unknown')),
    revision bigint NOT NULL DEFAULT 1 CHECK(revision>0),
    attempts integer NOT NULL DEFAULT 0 CHECK(attempts BETWEEN 0 AND 3),
    created_at timestamptz NOT NULL DEFAULT clock_timestamp(),
    available_at timestamptz NOT NULL DEFAULT clock_timestamp(),
    reason text NOT NULL DEFAULT '' CHECK(reason IN ('','expired','unconfirmed','status','inactive','interrupted','recovery')),
    resolution text NOT NULL DEFAULT '' CHECK(resolution IN ('','absent','processed')),
    reviewed_at timestamptz,
    UNIQUE(subscription_id,event_id),
    CHECK((state IN ('pending','skipped'))=(attempts=0)),
    CHECK(state<>'retry' OR (idempotent AND attempts<3)),
    CHECK(idempotent OR attempts<=1),
    CHECK((resolution='')=(reviewed_at IS NULL)),
    CHECK(resolution='' OR state='unknown')
);
CREATE INDEX deliveries_due ON connectors.deliveries(available_at,id) WHERE state IN ('pending','retry','sending');
CREATE INDEX deliveries_recent ON connectors.deliveries(created_at DESC,id DESC);
CREATE INDEX deliveries_unresolved ON connectors.deliveries(created_at DESC,id DESC) WHERE state='unknown' AND resolution='';

CREATE TABLE connectors.attempts (
    delivery_id uuid NOT NULL REFERENCES connectors.deliveries(id) ON DELETE RESTRICT,
    generation integer NOT NULL CHECK(generation BETWEEN 1 AND 3),
    started_at timestamptz NOT NULL DEFAULT clock_timestamp(),
    finished_at timestamptz,
    result text NOT NULL DEFAULT '' CHECK(result IN ('','sent','expired','unconfirmed','status','interrupted','recovery')),
    http_status integer NOT NULL DEFAULT 0 CHECK(http_status=0 OR http_status BETWEEN 100 AND 599),
    PRIMARY KEY(delivery_id,generation),
    CHECK((result='')=(finished_at IS NULL)),
    CHECK((result='sent')=(http_status BETWEEN 200 AND 299))
);

INSERT INTO events.routes(consumer,event_name) VALUES ('connectors','knowledge.material.changed');
