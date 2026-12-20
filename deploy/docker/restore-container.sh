#!/usr/bin/env bash
set -euo pipefail
umask 077
archive="${1:-}"
[[ -n "$archive" && "${2:-}" == --confirm ]] || { echo 'usage: docker-restore.sh <v3.tar.gz> --confirm' >&2; exit 2; }
source /app/scripts/database-env.sh
export CAMPUSOSCTL=/app/bin/campusosctl PSQL_MODE=host
campusos_database_environment psql false true
exec /app/bin/campusosctl recovery apply --archive "$archive" --data-root /app/data \
  --migrations /app/migrations --database "${PGDATABASE:?resolved database required}" --confirm-offline
