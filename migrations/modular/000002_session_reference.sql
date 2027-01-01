-- identity: expose a non-credential reference for rechecking the session
-- inside domain operations. Existing sessions receive distinct references.
-- Adding the volatile default rewrites identity.sessions with an exclusive
-- lock and builds one unique index, so run during the maintenance window.
-- Verify with instance status and the session lifecycle tests. Forward-only.
ALTER TABLE identity.sessions ADD COLUMN id uuid NOT NULL DEFAULT gen_random_uuid();
ALTER TABLE identity.sessions ADD CONSTRAINT sessions_id_unique UNIQUE (id);
