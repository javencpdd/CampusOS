-- New installations only. Owned by operations, identity, community and
-- platform/audit, as indicated by the schemas. Empty tables and indexes only,
-- no application data or default credentials. Transactional DDL takes creation
-- locks on new objects. Verify with "campusosctl instance status".
-- Forward-only after a successful commit. Roll back by restoring the whole
-- instance from a checked snapshot, never by dropping individual domains.
CREATE SCHEMA operations;
CREATE TABLE operations.schema_history (
    version integer PRIMARY KEY CHECK (version > 0),
    name text NOT NULL UNIQUE,
    checksum text NOT NULL CHECK (length(checksum) = 64),
    structure text NOT NULL CHECK (length(structure) = 64),
    applied_at timestamptz NOT NULL DEFAULT clock_timestamp()
);

CREATE SCHEMA identity;
CREATE TABLE identity.accounts (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    kind text NOT NULL CHECK (kind IN ('user','admin')),
    login text NOT NULL CHECK (login = lower(btrim(login)) AND length(login) BETWEEN 3 AND 120),
    display_name text NOT NULL CHECK (length(btrim(display_name)) BETWEEN 1 AND 80),
    password_hash text NOT NULL CHECK (password_hash <> ''),
    enabled boolean NOT NULL DEFAULT true,
    revision bigint NOT NULL DEFAULT 1 CHECK (revision > 0),
    created_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (kind, login)
);
CREATE TABLE identity.sessions (
    digest bytea PRIMARY KEY CHECK (octet_length(digest) = 32),
    account_id uuid NOT NULL REFERENCES identity.accounts(id) ON DELETE RESTRICT,
    revision bigint NOT NULL CHECK (revision > 0),
    issued_at timestamptz NOT NULL DEFAULT now(),
    expires_at timestamptz NOT NULL,
    revoked_at timestamptz,
    CHECK (expires_at > issued_at)
);
CREATE INDEX sessions_by_account ON identity.sessions (account_id) WHERE revoked_at IS NULL;
CREATE INDEX sessions_by_expiry ON identity.sessions (expires_at);

CREATE SCHEMA community;
CREATE TABLE community.boards (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    name text NOT NULL UNIQUE CHECK (length(btrim(name)) BETWEEN 1 AND 80),
    enabled boolean NOT NULL DEFAULT true
);
CREATE TABLE community.threads (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    board_id uuid NOT NULL REFERENCES community.boards(id) ON DELETE RESTRICT,
    -- Author identity is owned by identity. An account can be disabled,
    -- but its stable ID remains available to moderation and audit.
    author_id uuid NOT NULL,
    title text NOT NULL CHECK (length(btrim(title)) BETWEEN 1 AND 160),
    body text NOT NULL CHECK (length(btrim(body)) BETWEEN 1 AND 20000),
    visibility text NOT NULL CHECK (visibility IN ('members','owner')),
    status text NOT NULL DEFAULT 'published' CHECK (status IN ('published','withdrawn')),
    revision bigint NOT NULL DEFAULT 1 CHECK (revision > 0),
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX threads_by_board ON community.threads(board_id,created_at DESC,id DESC)
    WHERE status='published' AND visibility='members';
CREATE INDEX threads_by_author ON community.threads(author_id,created_at DESC,id DESC);

CREATE SCHEMA audit;
CREATE TABLE audit.entries (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    actor_kind text NOT NULL CHECK (actor_kind IN ('user','admin','system')),
    actor_id uuid,
    action text NOT NULL CHECK (action <> ''),
    resource_id uuid NOT NULL,
    revision bigint NOT NULL CHECK (revision > 0),
    recorded_at timestamptz NOT NULL DEFAULT now(),
    CHECK ((actor_kind='system') = (actor_id IS NULL))
);
CREATE INDEX entries_by_resource ON audit.entries(resource_id,id DESC);
