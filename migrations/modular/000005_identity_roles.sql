-- Owner: identity. New, initially empty grants for instance administration
-- and board review. No role is inferred from an existing login or account.
-- The board ID is a logical reference. Disabling a board removes its use
-- immediately; stable IDs are kept for review history. Account FKs restrict
-- removal while a grant or its responsible administrator is retained.
-- A new table, primary and unique indexes, and one filtered index, plus brief FK locks on identity.accounts.
-- Verify via instance status and SELECT role,count(*) FROM identity.role_bindings GROUP BY role.
-- Roll back a failed install atomically. After commit only restore a verified
-- complete snapshot or apply a forward correction. Do not drop grants alone.
CREATE TABLE identity.role_bindings (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    account_id uuid NOT NULL REFERENCES identity.accounts(id) ON DELETE RESTRICT,
    role text NOT NULL CHECK (role IN ('owner','reviewer','moderator')),
    board_id uuid,
    active boolean NOT NULL DEFAULT true,
    revision bigint NOT NULL DEFAULT 1 CHECK (revision > 0),
    changed_by uuid NOT NULL REFERENCES identity.accounts(id) ON DELETE RESTRICT,
    changed_at timestamptz NOT NULL DEFAULT clock_timestamp(),
    CHECK ((role='owner') = (board_id IS NULL)),
    UNIQUE NULLS NOT DISTINCT (account_id,role,board_id)
);
CREATE INDEX roles_by_board ON identity.role_bindings(board_id,role,account_id)
    WHERE active AND board_id IS NOT NULL;
