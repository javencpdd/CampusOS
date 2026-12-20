#!/usr/bin/env bash
set -euo pipefail

ACTION="${1:-all}"
database_script_root="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
# shellcheck source=database-env.sh
source "$database_script_root/database-env.sh"
campusos_database_environment psql true

run_file() {
  local file="$1"
  if [[ "$PSQL_MODE" == host ]]; then
    psql -X --dbname "$CAMPUSOS_PG_CLIENT_DSN" -v ON_ERROR_STOP=1 -f "$file"
  else
    docker exec -i -e PGPASSWORD "$POSTGRES_CONTAINER" psql -X --dbname "$CAMPUSOS_PG_CONTAINER_DSN" -v ON_ERROR_STOP=1 <"$file"
  fi
}


case "$ACTION" in
  audit) run_file scripts/database-audit.sql ;;
  schema) run_file scripts/schema-contract.sql ;;
  hygiene) run_file scripts/migration-hygiene.sql ;;
  all)
    run_file scripts/database-audit.sql
    run_file scripts/schema-contract.sql
    run_file scripts/migration-hygiene.sql
    ;;
  *) echo "usage: $0 {audit|schema|hygiene|all}" >&2; exit 2 ;;
esac
