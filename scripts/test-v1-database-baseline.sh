#!/usr/bin/env bash
# 用法：POSTGRES_CONTAINER=campusos-dev-postgres-1 ./scripts/test-v1-database-baseline.sh
# 在专用临时数据库中验证冻结的 v1.1 000001–000003，不执行后续 v1.2 migration。
set -euo pipefail

repo_root="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$repo_root"

POSTGRES_CONTAINER="${POSTGRES_CONTAINER:-campusos-postgres}"
DB_USER="${DB_USER:-campusos}"
DB_PASSWORD="${DB_PASSWORD:-campusos_dev}"
drill_db="${CAMPUSOS_V1_DRILL_DB:-campusos_v1_database_baseline_drill}"
if [[ ! "$drill_db" =~ ^campusos_[a-z0-9_]+$ || ${#drill_db} -gt 63 ]]; then
  echo 'invalid CampusOS baseline fixture database name' >&2
  exit 2
fi
if [[ -z "${DB_PORT:-}" ]]; then
  DB_PORT="$(docker port "$POSTGRES_CONTAINER" 5432/tcp | awk -F: '/^(127\.0\.0\.1|0\.0\.0\.0):[0-9]+$/{print $NF;exit}')"
fi
if [[ -z "$DB_PORT" ]]; then
  echo 'publish the selected fixture PostgreSQL port before running this drill' >&2
  exit 2
fi
export POSTGRES_CONTAINER DB_USER DB_PASSWORD DB_PORT DB_HOST="${DB_HOST:-127.0.0.1}"
export CAMPUSOS_SKIP_DOTENV=true PSQL_MODE=docker DB_NAME=postgres
unset DATABASE_DSN
source scripts/database-env.sh
campusos_database_environment psql true
admin_dsn="$CAMPUSOS_PG_CONTAINER_DSN"
drill_created=false
baseline_migrations="$(mktemp -d)"
drift_migrations=""
cp migrations/00000[1-3]_v1_1_*.sql "$baseline_migrations/"

cleanup() {
  rm -rf -- "$baseline_migrations"
  if [[ -n "$drift_migrations" && -d "$drift_migrations" ]]; then
    rm -rf -- "$drift_migrations"
  fi
  if [[ "$drill_created" == true ]]; then
    docker exec -e PGPASSWORD "$POSTGRES_CONTAINER" \
      psql -X --dbname "$admin_dsn" -q -c "DROP DATABASE $drill_db WITH (FORCE);" >/dev/null
  fi
}
trap cleanup EXIT

psql_scalar() {
  docker exec -e PGPASSWORD "$POSTGRES_CONTAINER" \
    psql -X --dbname "$CAMPUSOS_PG_CONTAINER_DSN" -qAtc "$1"
}

require_equals() {
  local label="$1" actual="$2" expected="$3"
  if [[ "$actual" != "$expected" ]]; then
    echo "$label: expected '$expected', got '$actual'" >&2
    exit 1
  fi
}

run_migrate() {
  # Export explicitly instead of relying on temporary assignment prefixes:
  # Git Bash launched from PowerShell has historically dropped those prefixes
  # when the child script is a shebang executable.
  export CAMPUSOS_SKIP_DOTENV=true PSQL_MODE=docker
  export POSTGRES_CONTAINER DB_USER DB_PASSWORD
  export DB_NAME="$drill_db" CAMPUSOS_ENV=test CAMPUSOS_RESET_CONFIRM="$drill_db"
  export MIGRATIONS_DIR="$baseline_migrations"
  ./scripts/migrate.sh "$@"
}

docker exec -e PGPASSWORD "$POSTGRES_CONTAINER" \
  psql -X --dbname "$admin_dsn" -v ON_ERROR_STOP=1 -c "CREATE DATABASE $drill_db;" >/dev/null
drill_created=true
export DB_NAME="$drill_db"
unset DATABASE_DSN
campusos_database_environment psql true

run_migrate reset >/dev/null
run_migrate check >/dev/null

require_equals "migration count" "$(psql_scalar "SELECT count(*) FROM schema_migrations;")" "3"
require_equals "public table count" "$(psql_scalar "SELECT count(*) FROM information_schema.tables WHERE table_schema='public';")" "91"
require_equals "v1.1 audit actor ID type" "$(psql_scalar "SELECT data_type FROM information_schema.columns WHERE table_schema='public' AND table_name='authorization_audits' AND column_name='actor_id';")" "bigint"
require_equals "v1.1 audit actor kind absent" "$(psql_scalar "SELECT count(*) FROM information_schema.columns WHERE table_schema='public' AND table_name='authorization_audits' AND column_name='actor_kind';")" "0"
require_equals "legacy permission table removed" "$(psql_scalar "SELECT to_regclass('public.permissions') IS NULL;")" "t"
require_equals "raw session secret columns removed" "$(psql_scalar "SELECT count(*) FROM information_schema.columns WHERE table_schema='public' AND table_name='sessions' AND column_name IN ('refresh_token','ip_address');")" "0"
require_equals "refresh digest required" "$(psql_scalar "SELECT is_nullable FROM information_schema.columns WHERE table_schema='public' AND table_name='sessions' AND column_name='refresh_token_digest';")" "NO"
require_equals "user rows are not seeded" "$(psql_scalar "SELECT count(*) FROM users;")" "0"
require_equals "account rows are not seeded" "$(psql_scalar "SELECT count(*) FROM accounts;")" "0"
require_equals "admin admission rows are not seeded" "$(psql_scalar "SELECT count(*) FROM identity_admin_accounts;")" "0"
require_equals "system role count" "$(psql_scalar "SELECT count(*) FROM roles WHERE is_system;")" "4"
require_equals "permission definition count" "$(psql_scalar "SELECT count(*) FROM permission_definitions;")" "78"
require_equals "admin permission count" "$(psql_scalar "SELECT count(*) FROM role_permissions WHERE role_id=1 AND deleted_at IS NULL;")" "78"
require_equals "timestamp normalization" "$(psql_scalar "SELECT count(*) FROM information_schema.columns WHERE table_schema='public' AND data_type='timestamp without time zone';")" "0"
require_equals "v1 plugin foundation" "$(psql_scalar "SELECT count(*) FROM information_schema.tables WHERE table_schema='public' AND table_name IN ('plugin_publishers','plugin_versions','plugin_capability_declarations','plugin_admin_grants','plugin_user_consents','plugin_delegations','plugin_secret_values','plugin_authorization_decisions');")" "8"
require_equals "v1.1 attachment foundation" "$(psql_scalar "SELECT count(*) FROM information_schema.tables WHERE table_schema='public' AND table_name IN ('user_assets','richtext_article_attachments','plugin_ui_invocations');")" "3"
require_equals "v1.1 asset governance" "$(psql_scalar "SELECT count(*) FROM information_schema.tables WHERE table_schema='public' AND table_name='asset_lifecycle_audits';")" "1"
require_equals "v1.1 personal document PDF invocation column" "$(psql_scalar "SELECT count(*) FROM information_schema.columns WHERE table_schema='public' AND table_name='plugin_ui_invocations' AND column_name='personal_document_id';")" "1"
require_equals "v1.1 personal document PDF invocation foreign key" "$(psql_scalar "SELECT count(*) FROM pg_constraint WHERE conname='fk_plugin_ui_invocations_personal_document' AND conrelid='public.plugin_ui_invocations'::regclass;")" "1"
require_equals "v1.1 personal document PDF invocation index" "$(psql_scalar "SELECT count(*) FROM pg_indexes WHERE schemaname='public' AND tablename='plugin_ui_invocations' AND indexname='idx_plugin_ui_invocations_personal_document';")" "1"
require_equals "v1.1 trusted market source table" "$(psql_scalar "SELECT count(*) FROM information_schema.tables WHERE table_schema='public' AND table_name='plugin_market_sources';")" "1"
require_equals "process runtime accepted" "$(psql_scalar "INSERT INTO plugins(id,name,display_name,version,runtime,status,config,installed_at,updated_at) VALUES(900000000001,'runtime-contract-probe','Runtime Contract Probe','1.0.0','process','installed','{}'::jsonb,NOW(),NOW()); DELETE FROM plugins WHERE id=900000000001; SELECT 'ok';")" "ok"
require_equals "foreign-key leading index coverage" "$(psql_scalar "SELECT count(*) FROM pg_constraint fk WHERE fk.contype='f' AND fk.connamespace='public'::regnamespace AND NOT EXISTS (SELECT 1 FROM pg_index idx WHERE idx.indrelid=fk.conrelid AND idx.indisvalid AND (idx.indkey::smallint[])[0:cardinality(fk.conkey)-1] @> fk.conkey);")" "0"

# The live schema contract advances with v1.2. Keep this historical gate on
# v1.1 data integrity/index hygiene and its explicit assertions above.
CAMPUSOS_SKIP_DOTENV=true PSQL_MODE=docker POSTGRES_CONTAINER="$POSTGRES_CONTAINER" DB_USER="$DB_USER" DB_PASSWORD="$DB_PASSWORD" DB_NAME="$drill_db" \
  ./scripts/database-check.sh audit >/dev/null
CAMPUSOS_SKIP_DOTENV=true PSQL_MODE=docker POSTGRES_CONTAINER="$POSTGRES_CONTAINER" DB_USER="$DB_USER" DB_PASSWORD="$DB_PASSWORD" DB_NAME="$drill_db" \
  ./scripts/database-check.sh hygiene >/dev/null

drift_migrations="$(mktemp -d)"
cp "$baseline_migrations"/*.sql "$drift_migrations/"
printf '\n-- intentional checksum drift\n' >>"$drift_migrations/000001_v1_1_schema_baseline.up.sql"
if CAMPUSOS_SKIP_DOTENV=true PSQL_MODE=docker POSTGRES_CONTAINER="$POSTGRES_CONTAINER" \
   DB_USER="$DB_USER" DB_PASSWORD="$DB_PASSWORD" DB_NAME="$drill_db" MIGRATIONS_DIR="$drift_migrations" \
   ./scripts/migrate.sh check >/dev/null 2>&1; then
  echo "checksum drift was not rejected" >&2
  exit 1
fi
rm -rf -- "$drift_migrations"
drift_migrations=""

require_equals "trusted market rollback guard setup" "$(psql_scalar "INSERT INTO plugin_market_sources(id,display_name,catalog_url,public_key,status) VALUES('drill-market','Drill Market','https://market.example/catalog','drill-key','enabled'); SELECT 'ok';")" "ok"
if run_migrate down >/dev/null 2>&1; then
  echo "trusted market rollback guard was not enforced" >&2
  exit 1
fi
require_equals "trusted market rollback guard cleanup" "$(psql_scalar "DELETE FROM plugin_market_sources WHERE id='drill-market'; SELECT 'ok';")" "ok"

run_migrate down >/dev/null
run_migrate down >/dev/null
run_migrate down >/dev/null
require_equals "full rollback migration count" "$(psql_scalar "SELECT count(*) FROM schema_migrations;")" "0"
require_equals "full rollback keeps only migration metadata" "$(psql_scalar "SELECT count(*) FROM information_schema.tables WHERE table_schema='public';")" "2"

run_migrate up >/dev/null
require_equals "up/down/up migration count" "$(psql_scalar "SELECT count(*) FROM schema_migrations;")" "3"
require_equals "up/down/up public table count" "$(psql_scalar "SELECT count(*) FROM information_schema.tables WHERE table_schema='public';")" "91"

echo "v1.1 clean database baseline reset/checksum/up-down-up drill passed (PostgreSQL container: $POSTGRES_CONTAINER)"
