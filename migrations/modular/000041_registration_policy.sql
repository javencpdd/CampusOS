-- Owner: identity. New and upgraded sites require email verification unless
-- deployment explicitly pins another mode. Existing accounts are untouched.
CREATE TABLE identity.registration_policy (
    singleton boolean PRIMARY KEY DEFAULT true CHECK (singleton),
    id uuid NOT NULL UNIQUE DEFAULT gen_random_uuid(),
    mode text NOT NULL DEFAULT 'email' CHECK (mode IN ('email','open','closed')),
    revision bigint NOT NULL DEFAULT 1 CHECK (revision>0),
    changed_at timestamptz NOT NULL DEFAULT clock_timestamp()
);
INSERT INTO identity.registration_policy DEFAULT VALUES;
