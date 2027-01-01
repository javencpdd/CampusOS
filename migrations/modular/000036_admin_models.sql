-- Owner: inference. Forward only. New indexes operate only on new tables.
-- No member configuration, permit, prompt or provider secret is imported.
-- Reconcile outstanding billing on the source before archival. Restore an
-- entire snapshot with scenes disabled. Validate daily use by day_utc,
-- excluding cancelled, explicitly rejected and confirmed unbilled runs.
CREATE TABLE inference.admin_scenes (
 id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
 scene_id text NOT NULL UNIQUE CHECK (scene_id='admin.manual-draft'),
 revision bigint NOT NULL DEFAULT 1 CHECK (revision>0),
 enabled boolean NOT NULL DEFAULT false,
 provider_id text NOT NULL DEFAULT '',
 model_id text NOT NULL DEFAULT '',
 target_digest text NOT NULL DEFAULT '',
 daily_limit integer NOT NULL DEFAULT 100 CHECK (daily_limit BETWEEN 1 AND 10000),
 per_admin integer NOT NULL DEFAULT 5 CHECK (per_admin BETWEEN 1 AND daily_limit),
 concurrent_limit integer NOT NULL DEFAULT 2 CHECK (concurrent_limit BETWEEN 1 AND 16),
 timeout_seconds integer NOT NULL DEFAULT 15 CHECK (timeout_seconds BETWEEN 1 AND 20),
 output_tokens integer NOT NULL DEFAULT 512 CHECK (output_tokens BETWEEN 32 AND 2048),
 approved_by uuid,
 changed_at timestamptz NOT NULL DEFAULT clock_timestamp(),
 CHECK (NOT enabled OR (provider_id<>'' AND model_id<>'' AND target_digest ~ '^[0-9a-f]{64}$' AND approved_by IS NOT NULL))
);
INSERT INTO inference.admin_scenes(scene_id) VALUES ('admin.manual-draft');

CREATE TABLE inference.admin_runs (
 id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
 admin_id uuid NOT NULL,
 command_id uuid NOT NULL,
 scene_id text NOT NULL REFERENCES inference.admin_scenes(scene_id),
 scene_revision bigint NOT NULL CHECK (scene_revision>0),
 provider_id text NOT NULL CHECK (provider_id<>''),
 model_id text NOT NULL CHECK (model_id<>''),
 target_digest text NOT NULL CHECK (target_digest ~ '^[0-9a-f]{64}$'),
 day_utc date NOT NULL,
 state text NOT NULL CHECK (state IN ('reserved','sending','cancelled','completed','failed','discarded','unknown')),
 reason text NOT NULL DEFAULT '' CHECK (reason IN ('','provider','access','timeout','expired','stopped','interrupted')),
 input_bytes integer NOT NULL CHECK (input_bytes BETWEEN 1 AND 65536),
 output_tokens integer NOT NULL CHECK (output_tokens BETWEEN 32 AND 2048),
 output_bytes integer NOT NULL DEFAULT 0 CHECK (output_bytes BETWEEN 0 AND 32768),
 revision bigint NOT NULL DEFAULT 1 CHECK (revision>0),
 created_at timestamptz NOT NULL DEFAULT clock_timestamp(),
 expires_at timestamptz NOT NULL,
 sent_at timestamptz,
 finished_at timestamptz,
 resolution text NOT NULL DEFAULT '' CHECK (resolution IN ('','billed','unbilled')),
 evidence_id text NOT NULL DEFAULT '',
 review_reason text NOT NULL DEFAULT '',
 reviewed_by uuid,
 reviewed_at timestamptz,
 UNIQUE(admin_id,command_id),
 CHECK ((state IN ('reserved','cancelled'))=(sent_at IS NULL)),
 CHECK ((state IN ('reserved','sending'))=(finished_at IS NULL)),
 CHECK ((resolution='' AND evidence_id='' AND review_reason='' AND reviewed_by IS NULL AND reviewed_at IS NULL)
   OR (resolution<>'' AND state='unknown' AND evidence_id ~ '^[a-zA-Z0-9][a-zA-Z0-9._/-]{2,79}$'
     AND review_reason IN ('provider-statement','gateway-receipt') AND reviewed_by IS NOT NULL AND reviewed_at IS NOT NULL))
);
CREATE INDEX admin_runs_active ON inference.admin_runs(expires_at,id) WHERE state IN ('reserved','sending');
CREATE INDEX admin_runs_open ON inference.admin_runs(created_at DESC,id DESC) WHERE state='unknown' AND resolution='';
CREATE INDEX admin_runs_recent ON inference.admin_runs(created_at DESC,id DESC);
CREATE INDEX admin_runs_usage ON inference.admin_runs(day_utc,admin_id) WHERE state NOT IN ('cancelled','failed') AND resolution<>'unbilled';
