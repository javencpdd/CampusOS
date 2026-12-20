#!/usr/bin/env bash
# Validate maintenance tools before stopping any application writer.
set -euo pipefail
[[ -x bin/campusosctl ]] || { echo 'Build the current Linux bin/campusosctl in the API shell first.' >&2; exit 2; }
source "$(dirname "${BASH_SOURCE[0]}")/../../scripts/database-env.sh"
export CAMPUSOSCTL="$PWD/bin/campusosctl" PSQL_MODE=host
campusos_database_environment pg_dump false true
bin/campusosctl storage layout --check --backup-output backups >/dev/null
command -v python3 >/dev/null
client="$(pg_dump --version | awk '{print $3}' | cut -d. -f1)"
server="$(psql -X --dbname "$CAMPUSOS_PG_CLIENT_DSN" -v ON_ERROR_STOP=1 -Atqc 'SHOW server_version_num')"
[[ "$client" =~ ^[0-9]+$ && "$server" =~ ^[0-9]+$ ]] || exit 2
if (( client != server / 10000 )); then
  echo "Backup client major $client does not match PostgreSQL major $((server / 10000)); rebuild the API image before maintenance." >&2
  exit 2
fi
echo "Backup preflight: PostgreSQL major $client and maintenance tools verified."
