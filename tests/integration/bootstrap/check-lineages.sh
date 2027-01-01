#!/usr/bin/env bash
# Exercise the installed CLI on disposable databases. A pre-existing public
# schema is never used for an in-place upgrade.
set -euo pipefail
cd "$(dirname "$0")/../../.."
ctl="$PWD/build/site/bin/campusosctl"
if (($# == 0)); then
    test -x "$ctl"
    for kind in new legacy; do
        ./scripts/with-test-postgres.sh bash tests/integration/bootstrap/check-lineages.sh "$kind"
    done
    exit
fi
: "${CAMPUSOS_TEST_DATABASE_URL:?}" "${CAMPUSOS_TEST_POSTGRES_CONTAINER:?}"
id="$CAMPUSOS_TEST_POSTGRES_CONTAINER"
[[ "$CAMPUSOS_DATABASE_URL" == "$CAMPUSOS_TEST_DATABASE_URL" ]]
[[ "$CAMPUSOS_TEST_DATABASE_URL" =~ @127\.0\.0\.1:[0-9]+/(campusos_test_[0-9a-f]+)\?sslmode=disable$ ]]
database="${BASH_REMATCH[1]}"
[[ "$(docker inspect --format '{{ index .Config.Labels "campusos.purpose" }}' "$id")" == isolated-test ]]
sql() {
    docker exec "$id" psql -U postgres -d "$database" -X -At -v ON_ERROR_STOP=1 -c "$1"
}
reject() {
    local output
    if output="$("$ctl" instance "$1" 2>&1)"; then
        echo "unexpected success" >&2
        exit 1
    fi
    [[ "$output" == *"$2"* ]] || { echo "wrong rejection for $1" >&2; exit 1; }
}
case "$1" in
    new)
        reject status "database not initialized"
        "$ctl" instance init
        "$ctl" instance init | grep 'applied 0'
        "$ctl" instance status
        [[ "$(sql "SELECT count(*) FROM pg_tables WHERE schemaname='public'")" = 0 ]]
        ;;
    legacy)
        sql "CREATE TABLE public.users (id bigint PRIMARY KEY);
             INSERT INTO public.users VALUES (41);
             CREATE TABLE public.schema_migrations (version bigint);
             INSERT INTO public.schema_migrations VALUES (38)"
        reject init "not an empty modular installation target"
        [[ "$(sql "SELECT count(*) FROM pg_namespace WHERE nspname IN ('operations','identity')")" = 0 ]]
        [[ "$(sql 'SELECT id FROM public.users')" = 41 ]]
        [[ "$(sql 'SELECT version FROM public.schema_migrations')" = 38 ]]
        echo 'Foreign schema and rows unchanged'
        ;;
    *) exit 2 ;;
esac
