-- Owners: notifications and platform/events. References to principals,
-- resource IDs and event IDs are logical to retain independent lifetimes.
-- No private text or contact details in notifications. Receipt fanout is
-- unique by recipient and event, preferences affect future consumption.
-- Requires a stop-write window for upgrading from 000009. Backfill reads
-- the outbox and writes one delivery and its indexes per eligible event.
-- Budget for delivery rows, WAL and one small reference per recipient.
-- Verify instance status and SELECT consumer,state,count(*) FROM events.deliveries GROUP BY consumer,state.
-- Atomic rollback before commit, afterwards forward fix or restore a full
-- verified snapshot. Do not truncate inbox or re-create successful jobs.
CREATE SCHEMA notifications;
CREATE TABLE notifications.inbox (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    recipient_id uuid NOT NULL,
    event_id uuid NOT NULL,
    kind text NOT NULL CHECK (kind IN ('reply','like','decision','report')),
    resource_id uuid NOT NULL,
    resource_revision bigint NOT NULL CHECK (resource_revision>0),
    occurred_at timestamptz NOT NULL,
    read_at timestamptz,
    UNIQUE(recipient_id,event_id)
);
CREATE INDEX inbox_by_recipient ON notifications.inbox(recipient_id,occurred_at DESC,id DESC);
CREATE INDEX unread_by_recipient ON notifications.inbox(recipient_id,occurred_at DESC,id DESC) WHERE read_at IS NULL;
CREATE TABLE notifications.preferences (
    recipient_id uuid PRIMARY KEY,
    replies boolean NOT NULL DEFAULT true,
    likes boolean NOT NULL DEFAULT true,
    revision bigint NOT NULL DEFAULT 1 CHECK (revision>0),
    updated_at timestamptz NOT NULL DEFAULT clock_timestamp()
);

INSERT INTO events.routes(consumer,event_name) VALUES
 ('notifications','community.reply.published'),
 ('notifications','community.like.changed'),
 ('notifications','moderation.case.decided');

INSERT INTO events.deliveries(event_id,consumer)
SELECT e.event_id,r.consumer FROM events.outbox e JOIN events.routes r ON e.name=r.event_name
WHERE r.consumer='notifications'
ON CONFLICT (consumer,event_id) DO NOTHING;
