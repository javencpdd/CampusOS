#!/usr/bin/env bash
set -euo pipefail

drop_to_developer() {
  [[ "$(id -u)" == "0" ]] || return 0
  local uid="${CAMPUSOS_DEV_UID:-1000}"
  local gid="${CAMPUSOS_DEV_GID:-1000}"
  local home_dir="/tmp/campusos-dev-home"
  mkdir -p /go-cache/build /go-cache/modules /tmp/campusos-dev "$home_dir"
  chown -R "$uid:$gid" /go-cache/build /go-cache/modules /tmp/campusos-dev "$home_dir"
  export HOME="$home_dir"
  exec setpriv --reuid="$uid" --regid="$gid" --clear-groups "$0" "$@"
}

drop_to_developer "$@"

cd /workspace

# Development maintenance commands share the application's non-root user and
# initialized Go caches without starting the API watcher.
if [[ "$#" -gt 0 ]]; then
  exec "$@"
fi

log_dir="${CAMPUSOS_LOG_DIR:-/workspace/.campusos/logs}"
mkdir -p "$log_dir"
exec > >(/workspace/deploy/docker/bounded-log.sh "$log_dir/api.log") 2>&1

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

source_fingerprint() {
  {
    # Go test fixtures may leave ignored .campusos directories below a package.
    # They are not source inputs and can be owned by a different container UID,
    # so prune them instead of letting the hot-reload watcher emit permission errors.
    # Some test fixtures use ignored data/ directories that can be owned by a
    # different container UID. They are never compilation inputs, so prune
    # them along with per-package .campusos state before scanning Go source.
    find cmd internal pkg sdk -type d \( -name '.campusos' -o -name '.cache' -o -name data \) -prune -o -type f -name '*.go' -print0
    find migrations modules -type f \( -name '*.sql' -o -name '*.yaml' -o -name '*.yml' \) -print0
    printf '%s\0' go.mod go.sum
  } | sort -z | xargs -0 sha256sum | sha256sum | cut -d' ' -f1
}

source_metadata() {
  {
    find cmd internal pkg sdk -type d \( -name '.campusos' -o -name '.cache' -o -name data \) -prune -o -type f -name '*.go' -printf '%p %s %T@ %C@ %i\0'
    find migrations modules -type f \( -name '*.sql' -o -name '*.yaml' -o -name '*.yml' \) -printf '%p %s %T@ %C@ %i\0'
    stat -c '%n %s %y %z %i' go.mod go.sum
  } | sort -z | sha256sum | cut -d' ' -f1
}

server_pid=''
stop_server() {
  if [[ -n "$server_pid" ]] && kill -0 "$server_pid" >/dev/null 2>&1; then
    kill -TERM "$server_pid"
    wait "$server_pid" || true
  fi
  server_pid=''
}

start_server() {
  /tmp/campusos-dev/server &
  server_pid="$!"
}

rebuild_server() {
  local candidate="/tmp/campusos-dev/server.new"
  echo "==> building CampusOS API"
  if ! go build -buildvcs=false -trimpath -o "$candidate" ./cmd/server; then
    echo "==> build failed; the last successful API process remains available" >&2
    return 1
  fi
  if ! go build -buildvcs=false -trimpath -o /tmp/campusos-dev/campusosctl ./cmd/campusosctl; then
    echo "==> maintenance CLI build failed; the last successful API process remains available" >&2
    return 1
  fi
  # Pin one deployment connection for readiness, migrations and the next API.
  # shellcheck source=../../scripts/database-env.sh
  source /workspace/scripts/database-env.sh
  export CAMPUSOSCTL=/tmp/campusos-dev/campusosctl PSQL_MODE=host
  if ! campusos_database_environment psql false || ! wait_for_postgres; then
    echo "==> database preflight failed; the last successful API remains available" >&2
    return 1
  fi
  if ! ./scripts/migrate.sh up; then
    echo "==> migration failed; the last successful API process remains available" >&2
    return 1
  fi
  stop_server
  mv "$candidate" /tmp/campusos-dev/server
  start_server
  echo "==> CampusOS API restarted"
}

shutdown() {
  stop_server
  exit 0
}

trap 'stop_server' EXIT
trap 'shutdown' INT TERM

mkdir -p /tmp/campusos-dev data/logs
rebuild_server

fingerprint="$(source_fingerprint)"
metadata="$(source_metadata)"
poll_interval="${CAMPUSOS_DEV_POLL_INTERVAL:-1}"

while sleep "$poll_interval"; do
  next_metadata="$(source_metadata)"
  next_fingerprint="$fingerprint"
  if [[ "$next_metadata" != "$metadata" ]]; then
    next_fingerprint="$(source_fingerprint)"
  fi
  if [[ "$next_fingerprint" != "$fingerprint" ]]; then
    if rebuild_server; then
      fingerprint="$next_fingerprint"
      metadata="$next_metadata"
    fi
    continue
  fi
  metadata="$next_metadata"

  if ! kill -0 "$server_pid" >/dev/null 2>&1; then
    echo "==> API process exited; restarting the last successful build" >&2
    wait "$server_pid" || true
    start_server
  fi
done
