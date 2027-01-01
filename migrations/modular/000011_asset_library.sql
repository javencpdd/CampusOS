-- Owner: assets. Only empty tables plus a fresh storage identity, with no
-- changes to existing rows or user files. Logical account and source IDs
-- have separate lifetimes. Physical refs restrict removal of local records.
-- Space is proportional to users, attempted uploads, and retained references.
-- Reserve object storage outside web roots, including quota for in-flight data.
-- Verify instance status, volume marker and quota reconciliation before use.
-- Rollback before commit is atomic. After enabling uploads restore database
-- and originals from the same snapshot, or repair forward without renaming IDs.
CREATE SCHEMA assets;
CREATE TABLE assets.volume (
    singleton boolean PRIMARY KEY DEFAULT true CHECK (singleton),
    id uuid NOT NULL DEFAULT gen_random_uuid(),
    created_at timestamptz NOT NULL DEFAULT clock_timestamp()
);
INSERT INTO assets.volume DEFAULT VALUES;

CREATE TABLE assets.quotas (
    owner_id uuid PRIMARY KEY,
    capacity bigint NOT NULL CHECK (capacity BETWEEN 1 AND 9007199254740991),
    reserved bigint NOT NULL DEFAULT 0 CHECK (reserved >= 0),
    used bigint NOT NULL DEFAULT 0 CHECK (used >= 0),
    CHECK (reserved+used<=capacity)
);

CREATE TABLE assets.objects (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    owner_id uuid NOT NULL REFERENCES assets.quotas(owner_id) ON DELETE RESTRICT,
    name text NOT NULL CHECK (length(name) BETWEEN 1 AND 120),
    media_type text NOT NULL CHECK (media_type IN ('application/pdf','image/png','image/jpeg','text/plain')),
    size_bytes bigint NOT NULL CHECK (size_bytes BETWEEN 1 AND 8388608),
    expected_sha256 text NOT NULL DEFAULT '' CHECK (expected_sha256='' OR expected_sha256 ~ '^[a-f0-9]{64}$'),
    sha256 text NOT NULL DEFAULT '' CHECK (sha256='' OR sha256 ~ '^[a-f0-9]{64}$'),
    state text NOT NULL CHECK (state IN ('reserved','writing','ready','trash','cancelled','purging','gone')),
    revision bigint NOT NULL DEFAULT 1 CHECK (revision>0),
    deadline timestamptz,
    created_at timestamptz NOT NULL DEFAULT clock_timestamp(),
    updated_at timestamptz NOT NULL DEFAULT clock_timestamp(),
    CHECK ((deadline IS NULL) = (state IN ('ready','gone'))),
    CHECK (state='gone' OR ((state IN ('ready','trash','purging')) = (sha256<>''))),
    CHECK (expected_sha256='' OR sha256='' OR sha256=expected_sha256)
);
CREATE INDEX library_by_owner ON assets.objects(owner_id,state,created_at DESC,id DESC);
CREATE INDEX object_cleanup_due ON assets.objects(deadline,id) WHERE deadline IS NOT NULL;

-- A link tracks physical retention only. Permission belongs to the source.
CREATE TABLE assets.bindings (
    id uuid PRIMARY KEY,
    object_id uuid NOT NULL REFERENCES assets.objects(id) ON DELETE RESTRICT,
    source text NOT NULL CHECK (source ~ '^[a-z][a-z0-9_]{0,47}$'),
    created_at timestamptz NOT NULL DEFAULT clock_timestamp()
);
CREATE INDEX bindings_by_object ON assets.bindings(object_id);
