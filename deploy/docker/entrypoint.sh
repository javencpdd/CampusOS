#!/usr/bin/env bash
set -euo pipefail

cd /app

mkdir -p \
  data/config \
  data/dist \
  data/images \
  data/logs \
  data/module_data \
  data/personal-space \
  data/plugin_data \
  data/plugins \
  data/resources \
  data/skills

# Seed only missing files. Installed plugins, user resources and mutable module
# state in the volume always win over image defaults during upgrades.
if [[ -d /app/seed-data ]]; then
  while IFS= read -r -d '' seed_file; do
    relative_path="${seed_file#/app/seed-data/}"
    target_path="/app/data/$relative_path"
    if [[ ! -e "$target_path" ]]; then
      mkdir -p "$(dirname "$target_path")"
      cp -a "$seed_file" "$target_path"
    fi
  done < <(find /app/seed-data -type f -print0)
fi

wait_for_postgres() {
  local attempts="${CAMPUSOS_DATABASE_WAIT_ATTEMPTS:-60}"
  local delay="${CAMPUSOS_DATABASE_WAIT_DELAY:-2}"
  local attempt

  for ((attempt = 1; attempt <= attempts; attempt++)); do
    if pg_isready --dbname "$CAMPUSOS_PG_CLIENT_DSN" >/dev/null 2>&1; then
      return 0
    fi
    echo "==> waiting for PostgreSQL (${attempt}/${attempts})"
    sleep "$delay"
  done

  echo "PostgreSQL did not become ready in time" >&2
  return 1
}

if [[ "${CAMPUSOS_RUN_MIGRATIONS:-true}" == "true" ]]; then
  # shellcheck source=../../scripts/database-env.sh
  source /app/scripts/database-env.sh
  export CAMPUSOSCTL=/app/bin/campusosctl PSQL_MODE=host
  campusos_database_environment psql false
  wait_for_postgres
  CAMPUSOSCTL=/app/bin/campusosctl PSQL_MODE=host /app/scripts/migrate.sh up
fi

mkdir -p "${CAMPUSOS_LOG_DIR:-/app/data/logs}"
exec > >(/app/scripts/bounded-log.sh "${CAMPUSOS_LOG_DIR:-/app/data/logs}/api.log") 2>&1
exec "$@"
