-- Owner: extensions. New schema only. Package contents (at most 4 MiB
-- apiece) live in PostgreSQL TOAST alongside their immutable signed
-- manifest. Allow space for one payload per release and matching backups.
-- No changes or locks to user or object tables. account_id is a logical ID.
-- Validate SELECT count(*) FROM extensions.permissions p JOIN
-- extensions.installations i ON i.id=p.installation_id WHERE i.status<>'enabled';
-- expect zero. Recheck package signatures with the operator's public keys.
-- Abort the migration on error. After use restore a consistent snapshot
-- with grants quarantined, never revert just consent or installation rows.
CREATE SCHEMA extensions;
CREATE TABLE extensions.packages (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    publisher text NOT NULL CHECK (publisher ~ '^[a-z][a-z0-9-]{0,47}$'),
    plugin text NOT NULL CHECK (plugin ~ '^[a-z][a-z0-9-]{0,47}$'),
    version text NOT NULL CHECK (version ~ '^(0|[1-9][0-9]{0,5})[.](0|[1-9][0-9]{0,5})[.](0|[1-9][0-9]{0,5})$'),
    capability text NOT NULL CHECK (capability IN ('pdf.preview','integer.transform')),
    sha256 text NOT NULL CHECK (sha256 ~ '^[0-9a-f]{64}$'),
    signature text NOT NULL CHECK (length(signature)=88),
    content bytea NOT NULL CHECK (octet_length(content) BETWEEN 1 AND
        CASE capability WHEN 'integer.transform' THEN 262144 ELSE 4194304 END),
    created_at timestamptz NOT NULL DEFAULT clock_timestamp(),
    UNIQUE(publisher,plugin,version)
);
CREATE TABLE extensions.installations (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    package_id uuid NOT NULL REFERENCES extensions.packages(id),
    label text NOT NULL CHECK (length(label) BETWEEN 1 AND 64),
    status text NOT NULL DEFAULT 'disabled' CHECK (status IN ('enabled','disabled','removed')),
    revision bigint NOT NULL DEFAULT 1 CHECK (revision>0)
);
CREATE UNIQUE INDEX active_extension_labels ON extensions.installations(lower(label)) WHERE status<>'removed';
CREATE INDEX installations_by_package ON extensions.installations(package_id);
CREATE TABLE extensions.permissions (
    installation_id uuid NOT NULL REFERENCES extensions.installations(id),
    scope text NOT NULL CHECK (scope IN ('documents','publishing','calculator')),
    PRIMARY KEY(installation_id,scope)
);
CREATE TABLE extensions.consents (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    installation_id uuid NOT NULL REFERENCES extensions.installations(id),
    account_id uuid NOT NULL,
    scope text NOT NULL CHECK (scope IN ('documents','publishing','calculator')),
    installation_revision bigint NOT NULL CHECK (installation_revision>0),
    allowed boolean NOT NULL,
    revision bigint NOT NULL DEFAULT 1 CHECK (revision>0),
    UNIQUE(installation_id,account_id,scope)
);
