-- Owner: knowledge. Approval for one model request is independent of
-- selection for local search. Only digests and authority metadata are kept.
-- Logical references to identities, sessions, models and runs have no
-- cross-schema cascade. No prompts, provider responses or file excerpts.
-- New table without backfill. The partial index serves one user's list.
-- Confirm no rows on install and no use after expiration or revocation:
-- SELECT count(*) FROM knowledge.answer_permits WHERE
-- consumed_at>=expires_at OR consumed_at>revoked_at;
-- Revoke every outstanding permit before releasing a restored database.
CREATE TABLE knowledge.answer_permits (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id uuid NOT NULL,
    session_id uuid NOT NULL,
    actor_revision bigint NOT NULL CHECK(actor_revision>0),
    content_digest bytea NOT NULL CHECK(octet_length(content_digest)=32),
    target_id text NOT NULL CHECK(target_id<>''),
    target_digest text NOT NULL CHECK(target_digest ~ '^[0-9a-f]{64}$'),
    policy_revision bigint NOT NULL CHECK(policy_revision>0),
    revision bigint NOT NULL DEFAULT 1 CHECK(revision>0),
    approved_at timestamptz NOT NULL DEFAULT statement_timestamp(),
    expires_at timestamptz NOT NULL DEFAULT statement_timestamp()+interval '2 minutes',
    consumed_at timestamptz,
    revoked_at timestamptz,
    CHECK (expires_at>approved_at AND expires_at<=approved_at+interval '2 minutes'),
    CHECK (consumed_at IS NULL OR (consumed_at>=approved_at AND consumed_at<expires_at)),
    CHECK (revoked_at IS NULL OR consumed_at IS NULL OR consumed_at<=revoked_at)
);
CREATE INDEX answer_permits_recent ON knowledge.answer_permits(user_id,expires_at DESC,id DESC) WHERE revoked_at IS NULL;
