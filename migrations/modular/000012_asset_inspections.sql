-- Owner: assets. Append aggregate results of explicit local inspections.
-- Small fixed-size records and one chronological index. No backfill or
-- existing table changes. No path, filename, owner or object ID collected.
-- Verify with instance status and instance assets check on an isolated copy.
-- A failed migration leaves no table. After success repair forward or
-- restore database and originals together, preserving later audit history.
CREATE TABLE assets.inspections (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    checked_at timestamptz NOT NULL DEFAULT clock_timestamp(),
    examined bigint NOT NULL CHECK (examined>=0),
    missing bigint NOT NULL CHECK (missing>=0),
    corrupt bigint NOT NULL CHECK (corrupt>=0),
    untracked bigint NOT NULL CHECK (untracked>=0),
    quota_drift bigint NOT NULL CHECK (quota_drift>=0),
    pending bigint NOT NULL CHECK (pending>=0),
    broken_bindings bigint NOT NULL CHECK (broken_bindings>=0),
    CHECK (missing+corrupt<=examined)
);
CREATE INDEX inspections_recent ON assets.inspections(checked_at DESC,id DESC);
