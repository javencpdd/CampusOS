-- Owners: assets and documents. Offline additive migration. One nullable
-- grant field per document, one purpose row per personal upload. Never infer
-- grants from ownership. Existing objects and documents receive no new rights.
-- Verify isolation of raw file and current-version accesses, including trash.
-- Restore a complete stopped snapshot or repair forward after deployment.
CREATE TABLE assets.personal_uploads (
    object_id uuid PRIMARY KEY REFERENCES assets.objects(id) ON DELETE CASCADE,
    grant_ref uuid NOT NULL,
    purpose text NOT NULL CHECK (purpose IN ('file','new-document','version')),
    target_id uuid,
    bound_id uuid,
    CHECK ((purpose='version')=(target_id IS NOT NULL)),
    CHECK (bound_id IS NULL OR purpose='new-document')
);
CREATE INDEX personal_objects_by_grant ON assets.personal_uploads(grant_ref,object_id) WHERE purpose='file';
ALTER TABLE documents.items ADD COLUMN creator_grant uuid;
CREATE INDEX created_by_grant ON documents.items(creator_grant,id) WHERE creator_grant IS NOT NULL;
