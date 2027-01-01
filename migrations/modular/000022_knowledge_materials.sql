-- Owner: knowledge. Creates a new schema without changing community or identity.
-- Plan for one text copy per material revision, member rows and two listing
-- indexes. Member IDs and editor IDs are logical references to identity.
-- The two deferred links keep current and visible copies in one material
-- without requiring publication of a draft. Members never read the history.
-- Validate SELECT count(*) FROM knowledge.materials m JOIN knowledge.material_versions v
-- ON (m.id,m.published_revision)=(v.material_id,v.revision) WHERE v.action<>'publish';
-- Expected 0. Before first write an isolated instance may be recreated.
-- Once written, preserve all revisions and roll forward or restore the full snapshot.
CREATE SCHEMA knowledge;
CREATE TABLE knowledge.collections (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    name text NOT NULL UNIQUE CHECK (length(name) BETWEEN 1 AND 64),
    audience text NOT NULL CHECK (audience IN ('public','campus','selected')),
    enabled boolean NOT NULL,
    revision bigint NOT NULL DEFAULT 1 CHECK (revision>0)
);
CREATE TABLE knowledge.members (
    collection_id uuid NOT NULL REFERENCES knowledge.collections(id),
    account_id uuid NOT NULL,
    PRIMARY KEY (collection_id,account_id)
);
CREATE TABLE knowledge.materials (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    collection_id uuid NOT NULL REFERENCES knowledge.collections(id),
    revision bigint NOT NULL DEFAULT 1 CHECK (revision>0),
    published_revision bigint CHECK (published_revision BETWEEN 1 AND revision),
    updated_at timestamptz NOT NULL DEFAULT clock_timestamp(),
    published_at timestamptz,
    CHECK ((published_revision IS NULL)=(published_at IS NULL))
);
CREATE INDEX materials_edited ON knowledge.materials(collection_id,updated_at DESC,id DESC);
CREATE INDEX materials_visible ON knowledge.materials(collection_id,published_at DESC,id DESC) WHERE published_revision IS NOT NULL;

CREATE TABLE knowledge.material_versions (
    material_id uuid NOT NULL REFERENCES knowledge.materials(id),
    revision bigint NOT NULL CHECK (revision>0),
    action text NOT NULL CHECK (action IN ('draft','publish','withdraw')),
    title text NOT NULL CHECK (length(title) BETWEEN 1 AND 160),
    origin text NOT NULL CHECK (length(origin) BETWEEN 1 AND 160),
    body text NOT NULL CHECK (length(body) BETWEEN 1 AND 20000),
    editor_id uuid NOT NULL,
    recorded_at timestamptz NOT NULL DEFAULT clock_timestamp(),
    PRIMARY KEY (material_id,revision)
);
ALTER TABLE knowledge.materials
    ADD FOREIGN KEY (id,revision) REFERENCES knowledge.material_versions(material_id,revision) DEFERRABLE INITIALLY DEFERRED,
    ADD FOREIGN KEY (id,published_revision) REFERENCES knowledge.material_versions(material_id,revision) DEFERRABLE INITIALLY DEFERRED;
