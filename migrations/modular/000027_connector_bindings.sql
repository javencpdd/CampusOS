-- Owner: connectors. One approved public collection revision per machine
-- and protocol. No machine credentials, queries, article bodies or client
-- payloads in this schema. An old receipt confers no reading permission.
-- New objects only. Each machine request stores up to five references and
-- their revisions. Verify the unique binding and request indexes, then
-- SELECT protocol,count(*) FROM connectors.bindings GROUP BY protocol;
-- In recovery keep all bindings disabled until independently confirmed.
CREATE SCHEMA connectors;
CREATE TABLE connectors.bindings (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    protocol text NOT NULL CHECK(protocol IN ('mcp','message')),
    machine_id uuid NOT NULL,
    machine_digest text NOT NULL CHECK(machine_digest ~ '^[0-9a-f]{64}$'),
    collection_id uuid NOT NULL,
    collection_revision bigint NOT NULL CHECK(collection_revision>0),
    channel text NOT NULL,
    allow_read boolean NOT NULL DEFAULT false,
    enabled boolean NOT NULL DEFAULT true,
    revision bigint NOT NULL DEFAULT 1 CHECK(revision>0),
    changed_at timestamptz NOT NULL DEFAULT clock_timestamp(),
    UNIQUE(machine_id,protocol),
    CHECK ((protocol='message' AND channel ~ '^[A-Za-z0-9_.-]{1,64}$' AND NOT allow_read)
        OR (protocol='mcp' AND channel=''))
);
CREATE TABLE connectors.receipts (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    binding_id uuid NOT NULL REFERENCES connectors.bindings(id) ON DELETE RESTRICT,
    binding_revision bigint NOT NULL CHECK(binding_revision>0),
    request_id uuid NOT NULL,
    operation text NOT NULL CHECK(operation IN ('search','open','message')),
    input_digest bytea NOT NULL CHECK(octet_length(input_digest)=32),
    sources jsonb NOT NULL CHECK(jsonb_typeof(sources)='array' AND jsonb_array_length(sources)<=5),
    correlation_id uuid NOT NULL,
    recorded_at timestamptz NOT NULL DEFAULT clock_timestamp(),
    UNIQUE(binding_id,request_id)
);
CREATE INDEX receipts_recent ON connectors.receipts(recorded_at DESC,id DESC);
