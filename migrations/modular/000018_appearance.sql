-- Owner: appearance. The default site uses the bundled style with no
-- dependency on any theme. New tables only, no locks on business tables.
-- Retain every published version. One small metadata row per change.
-- Validate the effective reference and release after install or restore:
-- SELECT count(*) FROM appearance.site s LEFT JOIN appearance.themes t
-- ON s.theme_id=t.id WHERE s.theme_id IS NOT NULL AND t.id IS NULL;
-- Expect zero. Roll back a failed transaction. After publishing, use a new
-- revision to restore a prior style, or restore the whole instance.
CREATE SCHEMA appearance;
CREATE TABLE appearance.themes (
    id uuid PRIMARY KEY,
    revision bigint NOT NULL CHECK (revision>0)
);
CREATE TABLE appearance.releases (
    theme_id uuid NOT NULL REFERENCES appearance.themes(id),
    revision bigint NOT NULL CHECK (revision>0),
    name text NOT NULL CHECK (length(name) BETWEEN 1 AND 24),
    accent text NOT NULL CHECK (accent ~ '^#[0-9a-f]{6}$'),
    corners text NOT NULL CHECK (corners IN ('soft','compact')),
    enabled boolean NOT NULL,
    created_at timestamptz NOT NULL DEFAULT clock_timestamp(),
    PRIMARY KEY(theme_id,revision)
);
ALTER TABLE appearance.themes ADD CONSTRAINT current_release_exists
    FOREIGN KEY (id,revision) REFERENCES appearance.releases(theme_id,revision)
    DEFERRABLE INITIALLY DEFERRED;
CREATE TABLE appearance.site (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    singleton boolean NOT NULL DEFAULT true UNIQUE CHECK (singleton),
    brand text NOT NULL CHECK (length(brand) BETWEEN 1 AND 24),
    theme_id uuid REFERENCES appearance.themes(id),
    revision bigint NOT NULL DEFAULT 1 CHECK (revision>0)
);
INSERT INTO appearance.site (brand) VALUES ('CampusOS');
