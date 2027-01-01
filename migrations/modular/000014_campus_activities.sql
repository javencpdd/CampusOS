-- Owners: community (feed hints), mutualaid (participants and progress),
-- secondhand (terms and availability). Cross-owner IDs are logical.
-- Constant defaults do not change the visibility of existing posts.
-- ALTER requires an ACCESS EXCLUSIVE lock. Build the partial type index
-- during maintenance with space for one entry per public, active thread.
-- Check status, active counts and EXPLAIN filtered pages after installation.
-- Transactional failure leaves the old schema. After use restore matching
-- database and objects together or repair forward, preserving participants.
ALTER TABLE community.threads
    ADD COLUMN feed_label text NOT NULL DEFAULT '' CHECK (length(feed_label)<=24),
    ADD COLUMN archived boolean NOT NULL DEFAULT false,
    ADD CONSTRAINT thread_activity CHECK (kind IN ('mutualaid','secondhand') OR (NOT archived AND feed_label=''));
CREATE INDEX threads_feed_kind ON community.threads(kind,created_at DESC,id DESC)
    WHERE status='published' AND visibility='members' AND NOT archived;

CREATE SCHEMA mutualaid;
CREATE TABLE mutualaid.requests (
    thread_id uuid PRIMARY KEY,
    category text NOT NULL CHECK (category IN ('request','offer','volunteer','resource_share')),
    location text NOT NULL CHECK (length(location)<=80),
    state text NOT NULL CHECK (state IN ('open','in_progress','resolved','closed')),
    participant_id uuid,
    revision bigint NOT NULL DEFAULT 1 CHECK (revision>0),
    changed_at timestamptz NOT NULL DEFAULT clock_timestamp(),
    CHECK ((state IN ('in_progress','resolved'))=(participant_id IS NOT NULL))
);

CREATE SCHEMA secondhand;
CREATE TABLE secondhand.listings (
    thread_id uuid PRIMARY KEY,
    price_fen bigint NOT NULL CHECK (price_fen BETWEEN 0 AND 100000000),
    condition text NOT NULL CHECK (condition IN ('new','like_new','good','fair')),
    method text NOT NULL CHECK (method IN ('in_person','campus_dropoff')),
    location text NOT NULL CHECK (length(location)<=80),
    state text NOT NULL CHECK (state IN ('available','reserved','sold','closed')),
    revision bigint NOT NULL DEFAULT 1 CHECK (revision>0),
    changed_at timestamptz NOT NULL DEFAULT clock_timestamp()
);
