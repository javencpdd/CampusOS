-- Owner: extensions. Forward only, additive tables. No execution grant is
-- copied from legacy installations. Up to 64 live envelopes of 384 KiB.
-- Restore only as a complete snapshot, run the offline quarantine and
-- re-approve. Check no active approvals reference a disabled installation.
CREATE TABLE extensions.admin_packages (
 id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
 publisher text NOT NULL CHECK (publisher ~ '^[a-z][a-z0-9-]{0,47}$'),
 plugin text NOT NULL CHECK (plugin ~ '^[a-z][a-z0-9-]{0,47}$'),
 version text NOT NULL CHECK (version ~ '^(0|[1-9][0-9]{0,8})([.](0|[1-9][0-9]{0,8})){2}$'),
 capability text NOT NULL CHECK (capability='moderation.queue-hints'),
 digest text NOT NULL CHECK (digest ~ '^[0-9a-f]{64}$'),
 content bytea CHECK (octet_length(content) BETWEEN 1 AND 393216),
 revision bigint NOT NULL DEFAULT 1 CHECK (revision>0),
 created_at timestamptz NOT NULL DEFAULT clock_timestamp(),
 UNIQUE(publisher,plugin,version),
 UNIQUE(id,digest,capability)
);
CREATE TABLE extensions.admin_installations (
 id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
 label text NOT NULL CHECK (length(label) BETWEEN 1 AND 64),
 package_id uuid NOT NULL REFERENCES extensions.admin_packages(id),
 status text NOT NULL DEFAULT 'disabled' CHECK (status IN ('disabled','approved','enabled','removed')),
 revision bigint NOT NULL DEFAULT 1 CHECK (revision>0),
 grant_epoch bigint NOT NULL DEFAULT 1 CHECK (grant_epoch>0),
 last_result text NOT NULL DEFAULT '' CHECK (last_result IN ('','completed','discarded','failed')),
 last_run_at timestamptz
);
CREATE UNIQUE INDEX admin_active_labels ON extensions.admin_installations(lower(label)) WHERE status<>'removed';
CREATE INDEX admin_installations_by_package ON extensions.admin_installations(package_id);
CREATE TABLE extensions.admin_approvals (
 installation_id uuid NOT NULL REFERENCES extensions.admin_installations(id),
 grant_epoch bigint NOT NULL CHECK (grant_epoch>0),
 package_id uuid NOT NULL,
 digest text NOT NULL,
 capability text NOT NULL,
 board_id uuid NOT NULL,
 approved_by uuid NOT NULL,
 approved_at timestamptz NOT NULL DEFAULT statement_timestamp(),
 active boolean NOT NULL DEFAULT false,
 PRIMARY KEY(installation_id,grant_epoch,board_id),
 FOREIGN KEY(package_id,digest,capability) REFERENCES extensions.admin_packages(id,digest,capability)
);
CREATE UNIQUE INDEX admin_active_capability ON extensions.admin_approvals(board_id,capability) WHERE active;
CREATE INDEX admin_approvals_by_package ON extensions.admin_approvals(package_id,installation_id);
