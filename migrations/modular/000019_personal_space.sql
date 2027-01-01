-- Owner: space. One row per opted-in account. Owner, theme and immutable
-- asset references are logical, no locks on another schema. New accounts
-- start with no profile. No existing member is listed automatically.
-- Verify SELECT count(*) FROM space.profiles WHERE (binding_id IS NULL)
-- <> (object_id IS NULL); expect zero. After user edits, restore the same
-- instance snapshot and originals together. Abort a failed transaction.
CREATE SCHEMA space;
CREATE TABLE space.profiles (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    owner_id uuid NOT NULL UNIQUE,
    bio text NOT NULL DEFAULT '' CHECK (length(bio)<=300),
    members boolean NOT NULL DEFAULT false,
    theme_id uuid,
    binding_id uuid UNIQUE,
    object_id uuid,
    revision bigint NOT NULL DEFAULT 1 CHECK (revision>0),
    updated_at timestamptz NOT NULL DEFAULT clock_timestamp(),
    CHECK ((binding_id IS NULL)=(object_id IS NULL))
);
