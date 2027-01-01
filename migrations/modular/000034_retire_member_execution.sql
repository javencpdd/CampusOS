-- Forward only. Disable the former member chain before introducing admin
-- packages and models. Keep package bytes and billing history for review.
-- Run under the exclusive migration lock, with no live pre-split process.
UPDATE extensions.installations SET status='disabled',revision=revision+1 WHERE status='enabled';
DELETE FROM extensions.permissions;
UPDATE extensions.consents SET allowed=false,revision=revision+1 WHERE allowed;
UPDATE knowledge.answer_permits
SET revoked_at=greatest(clock_timestamp(),consumed_at,approved_at),revision=revision+1
WHERE revoked_at IS NULL;
UPDATE inference.policy SET enabled=false,allow_private=false,revision=revision+1,changed_at=clock_timestamp()
WHERE enabled;
UPDATE inference.runs
SET state=CASE WHEN state='reserved' THEN 'cancelled' ELSE 'unknown' END,
    reason='interrupted',finished_at=clock_timestamp(),revision=revision+1
WHERE state IN ('reserved','sending');
