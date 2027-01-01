-- Owners: identity owns member-recovery facts. connectors owns a sealed,
-- short-lived delivery spool. Only a verified contact address is retained.
-- Existing accounts and sessions are untouched. Size by active addresses,
-- challenges in the last 24 hours and mail receipts. New tables and indexes
-- only. Verify unique digest and address constraints and the due index.
-- On recovery cancel all live challenges, disable unconfirmed addresses,
-- clear pending ciphertext and reconcile prior sends without replaying them.
CREATE TABLE identity.recovery_contacts (
    account_id uuid PRIMARY KEY REFERENCES identity.accounts(id) ON DELETE RESTRICT,
    address text NOT NULL UNIQUE CHECK(length(address) BETWEEN 3 AND 254),
    verified_at timestamptz NOT NULL DEFAULT clock_timestamp(),
    enabled boolean NOT NULL DEFAULT true
);
CREATE TABLE identity.challenges (
    id uuid PRIMARY KEY,
    account_id uuid NOT NULL REFERENCES identity.accounts(id) ON DELETE RESTRICT,
    account_revision bigint NOT NULL CHECK(account_revision>0),
    purpose text NOT NULL CHECK(purpose IN ('verify','reset')),
    token_digest bytea NOT NULL UNIQUE CHECK(octet_length(token_digest)=32),
    address_digest bytea NOT NULL CHECK(octet_length(address_digest)=32),
    issued_at timestamptz NOT NULL DEFAULT clock_timestamp(),
    expires_at timestamptz NOT NULL DEFAULT clock_timestamp()+interval '15 minutes',
    consumed_at timestamptz,
    canceled_at timestamptz,
    CHECK (expires_at>issued_at),
    CHECK (consumed_at IS NULL OR canceled_at IS NULL)
);
CREATE INDEX challenges_account ON identity.challenges(account_id,purpose,issued_at DESC);
CREATE INDEX challenges_address ON identity.challenges(address_digest,purpose,issued_at DESC);
CREATE INDEX challenges_expiry ON identity.challenges(expires_at,id);

CREATE TABLE connectors.mail_queue (
    id uuid PRIMARY KEY,
    relay_digest text NOT NULL CHECK(relay_digest ~ '^[0-9a-f]{64}$'),
    sealed bytea,
    state text NOT NULL DEFAULT 'queued' CHECK(state IN ('queued','sending','accepted','discarded','unknown')),
    attempts integer NOT NULL DEFAULT 0 CHECK(attempts BETWEEN 0 AND 3),
    revision bigint NOT NULL DEFAULT 1 CHECK(revision>0),
    created_at timestamptz NOT NULL DEFAULT clock_timestamp(),
    expires_at timestamptz NOT NULL,
    available_at timestamptz NOT NULL DEFAULT clock_timestamp(),
    resolution text NOT NULL DEFAULT '' CHECK(resolution IN ('','absent','processed')),
    reviewed_at timestamptz,
    CHECK ((state IN ('queued','sending'))=(sealed IS NOT NULL)),
    CHECK (sealed IS NULL OR octet_length(sealed) BETWEEN 32 AND 4096),
    CHECK (state<>'sending' OR attempts>0),
    CHECK (state<>'queued' OR attempts<3),
    CHECK (resolution='' OR state='unknown'),
    CHECK ((resolution='')=(reviewed_at IS NULL))
);
CREATE INDEX mail_due ON connectors.mail_queue(available_at,id) WHERE state IN ('queued','sending');
CREATE INDEX mail_recent ON connectors.mail_queue(created_at DESC,id DESC);
CREATE INDEX mail_unresolved ON connectors.mail_queue(created_at DESC,id DESC) WHERE state='unknown' AND resolution='';
