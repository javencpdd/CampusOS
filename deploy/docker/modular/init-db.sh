#!/bin/sh
# Invoked by the PostgreSQL entrypoint only for a new data volume. Keep
# settings and the application password inside the bootstrap subprocess.
(
    set -eu
    application_password="$(cat /run/secrets/application_password)"
    case "$application_password" in
        ''|*[!0-9a-f]*) echo "invalid application password file" >&2; exit 1 ;;
    esac
    [ "${#application_password}" = 64 ] || exit 1
    export application_password
    psql -X -v ON_ERROR_STOP=1 --username "$POSTGRES_USER" --dbname postgres <<'SQL'
\getenv pwd application_password
CREATE ROLE campusos LOGIN NOSUPERUSER NOCREATEDB NOCREATEROLE PASSWORD :'pwd';
CREATE DATABASE campusos OWNER campusos TEMPLATE template0 ENCODING 'UTF8';
REVOKE CONNECT ON DATABASE campusos FROM PUBLIC;
GRANT CONNECT ON DATABASE campusos TO campusos;
SQL
)
