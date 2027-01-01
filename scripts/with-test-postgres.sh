#!/usr/bin/env bash
# Run one command against a fresh loopback-only PostgreSQL. No .env files,
# host database credentials or existing containers are consulted.
set -euo pipefail
if (( $# == 0 )); then
    printf 'usage: %s command [arg ...]\n' "$0" >&2
    exit 2
fi

db="campusos_test_$(openssl rand -hex 6)"
export POSTGRES_PASSWORD
POSTGRES_PASSWORD="$(openssl rand -hex 24)"
id=""
cleanup() {
    if [[ -n "$id" ]]; then
        docker rm -f "$id" >/dev/null
    fi
}
trap cleanup EXIT
trap 'exit 130' INT
trap 'exit 143' TERM
id="$(docker run -d --rm --label campusos.purpose=isolated-test \
    --tmpfs /var/lib/postgresql/data:rw,size=1024m \
    --publish 127.0.0.1::5432 \
    --env POSTGRES_PASSWORD --env POSTGRES_DB="$db" postgres:16-alpine)"
for ((attempt=0; attempt<90; attempt++)); do
    if docker exec "$id" pg_isready -q -h 127.0.0.1 -U postgres -d "$db"; then
        break
    fi
    sleep 0.25
done
if (( attempt == 90 )); then
    printf 'isolated PostgreSQL did not become ready\n' >&2
    exit 1
fi
endpoint="$(docker port "$id" 5432/tcp)"
[[ "$endpoint" =~ ^127\.0\.0\.1:[0-9]+$ ]] || exit 1
export CAMPUSOS_TEST_POSTGRES_CONTAINER="$id"
export CAMPUSOS_TEST_DATABASE_URL="postgres://postgres:$POSTGRES_PASSWORD@$endpoint/$db?sslmode=disable"
export CAMPUSOS_DATABASE_URL="$CAMPUSOS_TEST_DATABASE_URL"
export CAMPUSOS_HTTP_ADDR="127.0.0.1:0"
unset POSTGRES_PASSWORD
"$@"
