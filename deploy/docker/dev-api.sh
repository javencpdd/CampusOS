#!/bin/bash
# Disposable development service only. No implicit access to a host database.
set -euo pipefail
umask 077
password="$(cat /run/secrets/application_password)"
[[ "$password" =~ ^[0-9a-f]{64}$ ]] || exit 2
export CAMPUSOS_DATABASE_URL="postgres://campusos:$password@database:5432/campusos?sslmode=disable"
unset password
cd /src
mkdir -p /tmp/bin
if [[ "$#" != 0 ]]; then
    go build -o /tmp/bin/ctl ./cmd/campusosctl
    exec /tmp/bin/ctl "$@"
fi

worker=""
stop_worker() {
    if [[ -n "$worker" ]]; then
        kill -TERM "$worker" 2>/dev/null || true
        wait "$worker" || true
        worker=""
    fi
}
trap 'exit 0' INT TERM
trap stop_worker EXIT
fingerprint() {
    find ./cmd ./internal ./contracts ./sdk ./migrations/modular -type f \
      \( -name '*.go' -o -name '*.sql' -o -name 'module.yaml' \) -not -name '*_test.go' \
      -printf '%p %s %T@\n' | LC_ALL=C sort | sha256sum
}
last=""
while :; do
    current="$(fingerprint)"
    if [[ "$current" != "$last" ]]; then
        last="$current"
        if go build -o /tmp/bin/next ./cmd/server && go build -o /tmp/bin/ctl ./cmd/campusosctl; then
            stop_worker
            /tmp/bin/ctl instance init
            mv /tmp/bin/next /tmp/bin/server
            /usr/local/bin/dev-management /run/secrets/management /tmp/bin/server &
            worker="$!"
        else
            echo "Development build failed. Waiting for source edits." >&2
        fi
    fi
    if [[ -n "$worker" ]] && ! kill -0 "$worker" 2>/dev/null; then
        wait "$worker"
        exit 1
    fi
    sleep 2
done
