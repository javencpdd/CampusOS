-- Owner: inference. A singleton policy serializes UTC call reservations.
-- Stable target IDs refer only to the operator's approved model catalog.
-- No credentials, prompts, document titles or answers enter these tables.
-- This migration locks new objects only and does not turn inference on.
-- Verify a single disabled policy and an empty run ledger after a fresh
-- install. In use check the day and active indexes and group runs by state.
-- During recovery disable the policy, cancel old reservations, and move
-- sending records to unknown. Reconcile independently before enabling.
CREATE SCHEMA inference;
CREATE TABLE inference.policy (
    singleton boolean PRIMARY KEY DEFAULT true CHECK(singleton),
    id uuid NOT NULL UNIQUE DEFAULT gen_random_uuid(),
    revision bigint NOT NULL DEFAULT 1 CHECK(revision>0),
    enabled boolean NOT NULL DEFAULT false,
    target_id text NOT NULL DEFAULT '',
    target_digest text NOT NULL DEFAULT '',
    allow_private boolean NOT NULL DEFAULT false,
    daily_limit integer NOT NULL DEFAULT 100 CHECK(daily_limit BETWEEN 1 AND 10000),
    per_user integer NOT NULL DEFAULT 5 CHECK(per_user BETWEEN 1 AND daily_limit),
    concurrent_limit integer NOT NULL DEFAULT 2 CHECK(concurrent_limit BETWEEN 1 AND 16),
    timeout_seconds integer NOT NULL DEFAULT 15 CHECK(timeout_seconds BETWEEN 1 AND 20),
    output_tokens integer NOT NULL DEFAULT 512 CHECK(output_tokens BETWEEN 32 AND 2048),
    changed_at timestamptz NOT NULL DEFAULT clock_timestamp(),
    CHECK (NOT allow_private OR enabled),
    CHECK ((target_id='' AND target_digest='' AND NOT enabled) OR
      (target_id<>'' AND target_digest ~ '^[0-9a-f]{64}$'))
);
INSERT INTO inference.policy DEFAULT VALUES;

CREATE TABLE inference.runs (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    permit_id uuid NOT NULL UNIQUE,
    user_id uuid NOT NULL,
    policy_revision bigint NOT NULL CHECK(policy_revision>0),
    target_id text NOT NULL CHECK(target_id<>''),
    target_digest text NOT NULL CHECK(target_digest ~ '^[0-9a-f]{64}$'),
    private_document boolean NOT NULL,
    day_utc date NOT NULL,
    revision bigint NOT NULL DEFAULT 1 CHECK(revision>0),
    state text NOT NULL CHECK(state IN ('reserved','sending','completed','failed','cancelled','unknown','discarded')),
    reason text NOT NULL DEFAULT '' CHECK(reason IN ('','timeout','interrupted','stopped','access','provider','invalid','expired')),
    input_bytes integer NOT NULL CHECK(input_bytes BETWEEN 1 AND 131072),
    output_bytes integer NOT NULL DEFAULT 0 CHECK(output_bytes BETWEEN 0 AND 32768),
    output_tokens integer NOT NULL CHECK(output_tokens BETWEEN 32 AND 2048),
    created_at timestamptz NOT NULL,
    expires_at timestamptz NOT NULL CHECK(expires_at>created_at),
    sent_at timestamptz,
    finished_at timestamptz,
    resolution text NOT NULL DEFAULT '' CHECK(resolution IN ('','processed','absent')),
    reviewed_at timestamptz,
    CHECK ((state IN ('reserved','cancelled'))=(sent_at IS NULL)),
    CHECK ((state IN ('reserved','sending'))=(finished_at IS NULL)),
    CHECK ((resolution='')=(reviewed_at IS NULL)),
    CHECK (resolution='' OR state='unknown')
);
CREATE INDEX runs_day ON inference.runs(day_utc,user_id) WHERE state<>'cancelled';
CREATE INDEX runs_active ON inference.runs(expires_at,id) WHERE state IN ('reserved','sending');
CREATE INDEX runs_recent ON inference.runs(created_at DESC,id DESC);
CREATE INDEX runs_unresolved ON inference.runs(created_at DESC,id DESC) WHERE state='unknown' AND resolution='';
