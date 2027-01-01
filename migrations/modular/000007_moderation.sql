-- Owner: moderation. One active case per target version. Topic, board
-- and actor IDs are logical references: removal must not cascade to history.
-- Only new tables and indexes are locked. Space scales with reports,
-- explanations and decisions, no copy of a post body or user credentials.
-- Validate instance status and SELECT state,count(*) FROM moderation.cases GROUP BY state.
-- Before commit the full change rolls back on error. After commit use a
-- verified instance snapshot or a correcting forward migration, keep history.
CREATE SCHEMA moderation;
CREATE TABLE moderation.cases (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    board_id uuid NOT NULL,
    target_kind text NOT NULL CHECK (target_kind IN ('thread','reply')),
    target_id uuid NOT NULL,
    target_revision bigint NOT NULL CHECK (target_revision > 0),
    author_id uuid NOT NULL,
    state text NOT NULL DEFAULT 'pending' CHECK (state IN ('pending','escalated','dismissed','withdrawn','appealed','restored','upheld')),
    revision bigint NOT NULL DEFAULT 1 CHECK (revision > 0),
    created_at timestamptz NOT NULL DEFAULT clock_timestamp(),
    updated_at timestamptz NOT NULL DEFAULT clock_timestamp()
);
CREATE UNIQUE INDEX active_case_per_target ON moderation.cases(target_kind,target_id,target_revision)
    WHERE state IN ('pending','escalated','appealed');
CREATE INDEX cases_by_board ON moderation.cases(board_id,created_at DESC,id DESC);
CREATE INDEX cases_by_author ON moderation.cases(author_id,created_at DESC,id DESC)
    WHERE state IN ('withdrawn','appealed','restored','upheld');
CREATE TABLE moderation.reports (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    case_id uuid NOT NULL REFERENCES moderation.cases(id) ON DELETE RESTRICT,
    reporter_id uuid NOT NULL,
    reason text NOT NULL CHECK (length(btrim(reason)) BETWEEN 1 AND 500),
    created_at timestamptz NOT NULL DEFAULT clock_timestamp(),
    UNIQUE (case_id,reporter_id)
);
CREATE INDEX reports_by_actor ON moderation.reports(reporter_id,created_at DESC,id DESC);
CREATE TABLE moderation.actions (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    case_id uuid NOT NULL REFERENCES moderation.cases(id) ON DELETE RESTRICT,
    actor_kind text NOT NULL CHECK (actor_kind IN ('admin','user')),
    actor_id uuid NOT NULL,
    action text NOT NULL CHECK (action IN ('dismiss','escalate','withdraw','appeal','restore','uphold')),
    reason text NOT NULL CHECK (length(btrim(reason)) BETWEEN 1 AND 500),
    case_revision bigint NOT NULL CHECK (case_revision > 1),
    target_revision bigint NOT NULL CHECK (target_revision > 0),
    created_at timestamptz NOT NULL DEFAULT clock_timestamp(),
    UNIQUE(case_id,case_revision)
);
