-- Owner: appearance. Metadata-only nullable additions to two small tables.
-- Existing palettes stay usable. Apply offline with the single-writer lock.
-- One document per immutable package version. State transitions only add
-- release pointers. Drafts are private to an administrator and independently
-- versioned. Verify package_id, target and edition association through:
-- SELECT count(*) FROM appearance.releases r JOIN appearance.editions e
-- ON e.id=r.edition_id WHERE e.theme_id<>r.theme_id; expect zero.
-- Failure aborts the migration transaction. After publication roll forward
-- or restore a complete pre-upgrade snapshot, never remove version history.
CREATE TABLE appearance.packages (
    theme_id uuid PRIMARY KEY REFERENCES appearance.themes(id),
    target text NOT NULL CHECK (target IN ('web','admin','personal-space')),
    slug text NOT NULL CHECK (slug ~ '^[a-z][a-z0-9-]{1,39}$'),
    removed boolean NOT NULL DEFAULT false,
    UNIQUE(target,slug)
);
CREATE TABLE appearance.editions (
    id uuid PRIMARY KEY,
    theme_id uuid NOT NULL REFERENCES appearance.packages(theme_id),
    version text NOT NULL,
    version_code integer NOT NULL CHECK (version_code BETWEEN 0 AND 999999999),
    author text NOT NULL,
    document jsonb NOT NULL CHECK (jsonb_typeof(document)='object'),
    UNIQUE(theme_id,version_code)
);
ALTER TABLE appearance.releases
    ADD COLUMN edition_id uuid REFERENCES appearance.editions(id),
    ADD COLUMN action text CHECK (action IN ('install','update','enable','disable','rollback','remove','restore')),
    ADD CONSTRAINT release_kind CHECK ((edition_id IS NULL)=(action IS NULL));
ALTER TABLE appearance.site
    ADD COLUMN admin_theme_id uuid REFERENCES appearance.packages(theme_id),
    ADD COLUMN space_theme_id uuid REFERENCES appearance.packages(theme_id);
CREATE TABLE appearance.drafts (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    owner_id uuid NOT NULL UNIQUE,
    theme_id uuid REFERENCES appearance.packages(theme_id),
    base_revision bigint NOT NULL CHECK (base_revision >= 0),
    revision bigint NOT NULL CHECK (revision > 0),
    document jsonb CHECK (jsonb_typeof(document)='object'),
    updated_at timestamptz NOT NULL DEFAULT clock_timestamp(),
    CHECK ((theme_id IS NULL)=(base_revision=0))
);
