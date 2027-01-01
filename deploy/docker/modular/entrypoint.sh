#!/bin/sh
set -eu
umask 077

case "${1:-}" in
    version|help|--help) exec ./bin/campusosctl "$@" ;;
esac
if [ "$(./bin/campusosctl version --revision)" != "${CAMPUSOS_EXPECTED_REVISION:?missing image revision}" ]; then
    echo "unexpected CampusOS image revision" >&2
    exit 1
fi

database_url() {
    case "$1" in
        ''|*[!0-9a-z-]*) echo "invalid private database host" >&2; exit 1 ;;
    esac
    password="$(cat "$2")"
    case "$password" in
        ''|*[!0-9a-f]*) echo "invalid database credential file" >&2; exit 1 ;;
    esac
    [ "${#password}" = 64 ] || exit 1
    printf 'postgres://campusos:%s@%s:5432/campusos?sslmode=disable' "$password" "$1"
}

CAMPUSOS_DATABASE_URL="$(database_url "$CAMPUSOS_DB_HOST" /run/secrets/application_password)"
export CAMPUSOS_DATABASE_URL
unset CAMPUSOS_HANDOFF_SOURCE_URL CAMPUSOS_HANDOFF_SOURCE_DATA_DIR
case "${1:-} ${2:-}" in
    "instance review"|"instance activate")
        CAMPUSOS_HANDOFF_SOURCE_URL="$(database_url "${CAMPUSOS_SOURCE_DB_HOST:?missing source}" /run/secrets/source_password)"
        CAMPUSOS_HANDOFF_SOURCE_DATA_DIR=/mnt/campusos-source
        export CAMPUSOS_HANDOFF_SOURCE_URL CAMPUSOS_HANDOFF_SOURCE_DATA_DIR
        ;;
esac

case "${1:-}" in
    server) [ "$#" = 1 ] && exec ./bin/server ;;
    instance) exec ./bin/campusosctl "$@" ;;
esac
echo "expected server, version or instance command" >&2
exit 2
