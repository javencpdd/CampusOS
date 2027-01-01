-- Owner: documents. Account IDs, immutable asset IDs and hold IDs are
-- logical references to identity and assets. No cross-schema DDL locks.
-- One items row and one versions row per retained original, plus indexes.
-- Only the document head moves. A deferred FK rejects dangling heads even
-- during creation and allows the parent and all versions to be purged.
-- Verify the two-way join below returns zero after installation and restore:
-- SELECT count(*) FROM documents.items i LEFT JOIN documents.versions v
-- ON (v.document_id,v.number)=(i.id,i.current_version) WHERE v.number IS NULL;
-- Abort on any error. Once used, restore the whole instance with its files
-- or repair forward. Dropping the schema would leave unowned physical holds.
CREATE SCHEMA documents;
CREATE TABLE documents.items (
    id uuid PRIMARY KEY,
    owner_id uuid NOT NULL,
    title text NOT NULL CHECK (length(title) BETWEEN 1 AND 100),
    revision bigint NOT NULL DEFAULT 1 CHECK (revision>0),
    current_version bigint NOT NULL DEFAULT 1 CHECK (current_version>0),
    last_version bigint NOT NULL DEFAULT 1 CHECK (last_version>=current_version),
    trashed boolean NOT NULL DEFAULT false,
    created_at timestamptz NOT NULL DEFAULT clock_timestamp(),
    updated_at timestamptz NOT NULL DEFAULT clock_timestamp()
);
CREATE INDEX items_by_owner ON documents.items(owner_id,trashed,created_at DESC,id DESC);

CREATE TABLE documents.versions (
    document_id uuid NOT NULL REFERENCES documents.items(id) ON DELETE CASCADE,
    number bigint NOT NULL CHECK (number>0),
    binding_id uuid NOT NULL UNIQUE,
    object_id uuid NOT NULL,
    name text NOT NULL CHECK (length(name)>0),
    media_type text NOT NULL CHECK (length(media_type)>0),
    size_bytes bigint NOT NULL CHECK (size_bytes>0),
    created_at timestamptz NOT NULL DEFAULT clock_timestamp(),
    PRIMARY KEY(document_id,number),
    UNIQUE(document_id,object_id)
);
ALTER TABLE documents.items ADD CONSTRAINT current_version_exists
    FOREIGN KEY (id,current_version) REFERENCES documents.versions(document_id,number)
    DEFERRABLE INITIALLY DEFERRED;
