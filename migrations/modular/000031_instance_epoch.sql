-- Owner: operations. One row identifies the installation and its current
-- writer epoch. Stop the service before upgrading. No existing row is changed.
-- New or upgraded installations start active. A restore must atomically assign
-- a fresh epoch and quarantine it, before permitting any login or job dispatch.
-- Verify that the singleton is present and active after a normal installation.
-- Roll back before commit, otherwise restore via a verified full snapshot.
CREATE TABLE operations.instance (
    singleton boolean PRIMARY KEY DEFAULT true CHECK (singleton),
    id uuid NOT NULL DEFAULT gen_random_uuid(),
    epoch uuid NOT NULL DEFAULT gen_random_uuid(),
    state text NOT NULL DEFAULT 'active' CHECK (state IN ('active','quarantined','sealed')),
    snapshot_id uuid,
    manifest_digest text CHECK (manifest_digest ~ '^[0-9a-f]{64}$'),
    counterpart uuid,
    changed_at timestamptz NOT NULL DEFAULT clock_timestamp(),
    CHECK ((snapshot_id IS NULL) = (manifest_digest IS NULL)),
    CHECK ((snapshot_id IS NULL) = (counterpart IS NULL)),
    CHECK (state = 'active' OR snapshot_id IS NOT NULL),
    CHECK (counterpart IS NULL OR counterpart <> epoch)
);
INSERT INTO operations.instance DEFAULT VALUES;
