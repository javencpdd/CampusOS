-- Guest proofs are independent of challenges for existing accounts.
-- Only digests are stored here. The mail queue owns sealed delivery content.
CREATE TABLE identity.registration_challenges (
    id uuid PRIMARY KEY,
    address_digest bytea NOT NULL CHECK(octet_length(address_digest)=32),
    token_digest bytea NOT NULL UNIQUE CHECK(octet_length(token_digest)=32),
    issued_at timestamptz NOT NULL DEFAULT clock_timestamp(),
    expires_at timestamptz NOT NULL DEFAULT clock_timestamp()+interval '15 minutes',
    consumed_at timestamptz,
    canceled_at timestamptz,
    CHECK (expires_at>issued_at),
    CHECK (consumed_at IS NULL OR canceled_at IS NULL)
);
CREATE INDEX registration_challenges_address ON identity.registration_challenges(address_digest,issued_at DESC);
CREATE INDEX registration_challenges_issued ON identity.registration_challenges(issued_at DESC);
CREATE INDEX registration_challenges_expiry ON identity.registration_challenges(expires_at,id);
