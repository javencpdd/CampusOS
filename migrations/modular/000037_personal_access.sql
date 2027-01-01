-- Owner: identity. Apply offline. Short exclusive DDL lock on accounts.
-- Existing accounts start at epoch one. No device or token is imported.
-- Capacity follows issued devices and grants, active tokens have short TTLs.
-- Verify policy OFF, no secrets in audit/outbox and separate per-device usage.
-- Roll back the whole instance before admitting traffic or repair forward.
ALTER TABLE identity.accounts ADD COLUMN personal_epoch bigint NOT NULL DEFAULT 1 CHECK (personal_epoch > 0);

-- A disable/re-enable pair must not bring back any device, including when a
-- maintenance operation disables the account without changing its revision.
CREATE FUNCTION identity.invalidate_personal() RETURNS trigger
LANGUAGE plpgsql SET search_path = pg_catalog AS $$
BEGIN
    IF (OLD.enabled AND NOT NEW.enabled) OR OLD.password_hash IS DISTINCT FROM NEW.password_hash THEN
        NEW.personal_epoch := OLD.personal_epoch + 1;
    END IF;
    RETURN NEW;
END;
$$;
CREATE TRIGGER expire_devices BEFORE UPDATE OF enabled,password_hash ON identity.accounts
FOR EACH ROW EXECUTE FUNCTION identity.invalidate_personal();

CREATE TABLE identity.personal_policy (
    singleton boolean PRIMARY KEY DEFAULT true CHECK (singleton),
    id uuid NOT NULL UNIQUE DEFAULT gen_random_uuid(),
    revision bigint NOT NULL DEFAULT 1 CHECK (revision>0),
    epoch bigint NOT NULL DEFAULT 1 CHECK (epoch>0),
    enabled boolean NOT NULL DEFAULT false,
    reads integer NOT NULL DEFAULT 120 CHECK (reads BETWEEN 1 AND 600),
    searches integer NOT NULL DEFAULT 20 CHECK (searches BETWEEN 1 AND 120),
    writes integer NOT NULL DEFAULT 30 CHECK (writes BETWEEN 1 AND 120),
    concurrent_downloads integer NOT NULL DEFAULT 2 CHECK (concurrent_downloads BETWEEN 1 AND 8),
    daily_bytes bigint NOT NULL DEFAULT 134217728 CHECK (daily_bytes BETWEEN 1 AND 10737418240),
    changed_at timestamptz NOT NULL DEFAULT clock_timestamp()
);
INSERT INTO identity.personal_policy DEFAULT VALUES;

-- Count the cost of reauthentication across sessions and server processes.
-- Separate from personal API usage as the caller is a Web or admin session.
CREATE TABLE identity.personal_attempts (
    account_id uuid PRIMARY KEY REFERENCES identity.accounts(id) ON DELETE CASCADE,
    started_at timestamptz NOT NULL DEFAULT clock_timestamp(),
    attempts integer NOT NULL DEFAULT 1 CHECK (attempts BETWEEN 1 AND 20)
);

CREATE TABLE identity.personal_keys (
    id uuid PRIMARY KEY,
    account_id uuid NOT NULL REFERENCES identity.accounts(id) ON DELETE RESTRICT,
    account_revision bigint NOT NULL CHECK (account_revision>0),
    account_epoch bigint NOT NULL CHECK (account_epoch>0),
    policy_epoch bigint NOT NULL CHECK (policy_epoch>0),
    revision bigint NOT NULL DEFAULT 1 CHECK (revision>0),
    label text NOT NULL CHECK (length(label) BETWEEN 1 AND 60),
    digest bytea NOT NULL CHECK (octet_length(digest)=32),
    suffix text NOT NULL CHECK (length(suffix)=6),
    allowed jsonb NOT NULL CHECK (jsonb_typeof(allowed)='object'),
    created_at timestamptz NOT NULL DEFAULT clock_timestamp(),
    expires_at timestamptz NOT NULL CHECK (expires_at>created_at),
    rotated_at timestamptz,
    revoked_at timestamptz,
    last_used_at timestamptz,
    last_operation text NOT NULL DEFAULT ''
);
CREATE INDEX personal_by_user ON identity.personal_keys(account_id,created_at DESC,id DESC);
CREATE INDEX valid_devices ON identity.personal_keys(account_id,policy_epoch,account_epoch,expires_at) WHERE revoked_at IS NULL;

CREATE TABLE identity.personal_grants (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    device_id uuid NOT NULL REFERENCES identity.personal_keys(id) ON DELETE RESTRICT,
    client_id uuid NOT NULL,
    key_revision bigint NOT NULL CHECK (key_revision>0),
    allowed jsonb NOT NULL CHECK (jsonb_typeof(allowed)='object'),
    created_at timestamptz NOT NULL DEFAULT clock_timestamp(),
    revoked_at timestamptz,
    UNIQUE (device_id,client_id)
);
CREATE TABLE identity.personal_tokens (
    id uuid PRIMARY KEY,
    grant_id uuid NOT NULL REFERENCES identity.personal_grants(id) ON DELETE RESTRICT,
    digest bytea NOT NULL CHECK (octet_length(digest)=32),
    issued_at timestamptz NOT NULL DEFAULT clock_timestamp(),
    expires_at timestamptz NOT NULL CHECK (expires_at>issued_at)
);
CREATE INDEX personal_expiry ON identity.personal_tokens(expires_at);
CREATE INDEX tokens_by_grant ON identity.personal_tokens(grant_id,expires_at);

-- Two rows are charged together in a fixed order. One belongs to the member,
-- the other to the current device. No raw query, object name or body is stored.
CREATE TABLE identity.personal_usage (
    account_id uuid NOT NULL REFERENCES identity.accounts(id) ON DELETE RESTRICT,
    subject_id uuid NOT NULL,
    utc_day date NOT NULL,
    minute timestamptz NOT NULL,
    reads integer NOT NULL DEFAULT 0 CHECK (reads>=0),
    searches integer NOT NULL DEFAULT 0 CHECK (searches>=0),
    writes integer NOT NULL DEFAULT 0 CHECK (writes>=0),
    requests bigint NOT NULL DEFAULT 0 CHECK (requests>=0),
    rejected bigint NOT NULL DEFAULT 0 CHECK (rejected>=0),
    bytes_used bigint NOT NULL DEFAULT 0 CHECK (bytes_used>=0),
    PRIMARY KEY(account_id,subject_id)
);
CREATE TABLE identity.personal_downloads (
    id uuid PRIMARY KEY,
    account_id uuid NOT NULL REFERENCES identity.accounts(id) ON DELETE RESTRICT,
    device_id uuid NOT NULL REFERENCES identity.personal_keys(id) ON DELETE RESTRICT,
    expires_at timestamptz NOT NULL
);
CREATE INDEX downloads_by_user ON identity.personal_downloads(account_id,expires_at);
