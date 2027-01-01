-- Owners: mutualaid, notifications and platform/events.
-- The previous release has no current notification targets. Start at the
-- next change, without replaying historical invitations. Both new columns
-- remain null together when the latest action has no counterparty.
-- Requires short exclusive DDL locks, plus CHECK validation scans of
-- requests and inbox. Allow for WAL and one delivery per future change.
-- Verify by checking events.routes, a fresh acceptance and the recipient
-- inbox. Roll back before commit or restore the entire snapshot afterwards.
ALTER TABLE mutualaid.requests
    ADD COLUMN notify_user_id uuid,
    ADD COLUMN notify_thread_revision bigint,
    ADD CONSTRAINT current_update_target CHECK (
        (notify_user_id IS NULL AND notify_thread_revision IS NULL)
        OR (notify_user_id IS NOT NULL AND notify_thread_revision IS NOT NULL AND notify_thread_revision>0)
    );
ALTER TABLE notifications.inbox DROP CONSTRAINT inbox_kind_check,
    ADD CONSTRAINT inbox_kind_check CHECK (kind IN ('reply','like','decision','report','aid'));
ALTER TABLE notifications.preferences ADD COLUMN aid boolean NOT NULL DEFAULT true;
INSERT INTO events.routes(consumer,event_name) VALUES ('notifications','mutualaid.request.changed');
