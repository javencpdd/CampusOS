#!/usr/bin/env bash
# Validate maintenance tools before stopping any application writer.
set -euo pipefail
[[ -x bin/campusosctl ]] || { echo 'Build the current Linux bin/campusosctl in the API shell first.' >&2; exit 2; }
bin/campusosctl storage layout --check --backup-output backups >/dev/null
command -v python3 >/dev/null
client="$(pg_dump --version | awk '{print $3}' | cut -d. -f1)"
server="$(PGPASSWORD="${DB_PASSWORD:-}" psql -h "${DB_HOST:-postgres}" -p "${DB_PORT:-5432}" -U "${DB_USER:-campusos}" -d "${DB_NAME:-campusos}" -Atqc 'SHOW server_version_num')"
[[ "$client" =~ ^[0-9]+$ && "$server" =~ ^[0-9]+$ ]] || exit 2
if (( client != server / 10000 )); then
  echo "Backup client major $client does not match PostgreSQL major $((server / 10000)); rebuild the API image before maintenance." >&2
  exit 2
fi
echo "Backup preflight: PostgreSQL major $client and maintenance tools verified."
