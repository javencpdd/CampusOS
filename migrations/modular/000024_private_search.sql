-- Owner: knowledge. Consent is scoped to one account and one exact
-- document revision. No text, file name, search terms or local index keys
-- enter the database. The owner and document IDs are logical references.
-- New table only, one row per owner/document pair and an index on the
-- currently selected subset. Upgrading does not opt in existing members.
-- Check SELECT mode,count(*) FROM knowledge.document_grants GROUP BY mode;
-- and SELECT owner_id FROM knowledge.document_grants WHERE mode<>'off'
-- GROUP BY owner_id HAVING count(*)>32; expect no over-limit rows.
-- Restore with permissions off until post-snapshot changes are accounted
-- for. Rebuild local filters lazily from authorized originals only.
CREATE TABLE knowledge.document_grants (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    owner_id uuid NOT NULL,
    document_id uuid NOT NULL UNIQUE,
    document_revision bigint NOT NULL CHECK(document_revision>0),
    revision bigint NOT NULL DEFAULT 1 CHECK(revision>0),
    mode text NOT NULL CHECK(mode IN ('off','title','text')),
    changed_at timestamptz NOT NULL DEFAULT clock_timestamp()
);
CREATE INDEX document_grants_active ON knowledge.document_grants(owner_id,document_id) WHERE mode<>'off';

INSERT INTO events.routes(consumer,event_name) VALUES
 ('knowledge','documents.item.renamed'),
 ('knowledge','documents.item.trashed'),
 ('knowledge','documents.item.restored'),
 ('knowledge','documents.item.purged'),
 ('knowledge','documents.version.added'),
 ('knowledge','documents.version.removed'),
 ('knowledge','documents.version.selected');
