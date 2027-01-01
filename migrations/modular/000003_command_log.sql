-- Owners: platform/commands and platform/events. Append alongside a business
-- write in its transaction. Creation locks on new objects only, one receipt,
-- audit and outbox record per accepted publishing command, no backfill.
-- Keep receipts for the lifetime of their resources until a retention contract
-- is defined. Cross-domain stable IDs intentionally have no cascading FKs.
-- Verify with instance status and SELECT count(*) FROM commands.receipts.
-- Prior to commit rollback is atomic. After commit restore a complete snapshot
-- or apply a correcting migration, never discard a queue independently.
CREATE SCHEMA commands;
CREATE TABLE commands.receipts (
    actor_kind text NOT NULL CHECK (actor_kind IN ('user','admin')),
    actor_id uuid NOT NULL,
    operation text NOT NULL CHECK (operation <> ''),
    command_id uuid NOT NULL,
    input_digest bytea NOT NULL CHECK (octet_length(input_digest) = 32),
    resource_id uuid NOT NULL,
    revision bigint NOT NULL CHECK (revision > 0),
    correlation_id uuid NOT NULL,
    recorded_at timestamptz NOT NULL DEFAULT clock_timestamp(),
    PRIMARY KEY (actor_kind,actor_id,operation,command_id)
);

CREATE SCHEMA events;
CREATE TABLE events.outbox (
    event_id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    name text NOT NULL CHECK (name <> ''),
    schema_version integer NOT NULL CHECK (schema_version > 0),
    resource_id uuid NOT NULL,
    resource_version bigint NOT NULL CHECK (resource_version > 0),
    occurred_at timestamptz NOT NULL DEFAULT clock_timestamp(),
    correlation_id uuid NOT NULL,
    UNIQUE (name, resource_id, resource_version)
);
CREATE INDEX outbox_order ON events.outbox(occurred_at,event_id);
