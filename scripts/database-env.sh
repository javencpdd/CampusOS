#!/usr/bin/env bash
# Shared database deployment snapshot. Source this helper; it never sources .env
# as shell code, prints credentials, or changes a target after validation.

campusos_database_environment() {
  local requested_client="${1:-psql}"
  local allow_build="${2:-false}"
  local host_only="${3:-false}"
  local database_repo_root
  database_repo_root="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
  local database_ctl="${CAMPUSOSCTL:-$database_repo_root/bin/campusosctl}"
  local database_scratch
  database_scratch="$(mktemp -d)" || return 1
  chmod 700 "$database_scratch" || { rm -rf -- "$database_scratch"; return 1; }
  local database_protocol=''
  if [[ -x "$database_ctl" ]]; then
    database_protocol="$("$database_ctl" database protocol 2>/dev/null)" || database_protocol=''
  fi
  if [[ "$database_protocol" != campusos.database-environment/v1 ]]; then
    if [[ -n "${CAMPUSOSCTL:-}" || "$allow_build" != true ]] || ! command -v go >/dev/null 2>&1; then
      echo 'current prebuilt campusosctl required; explicitly build ./cmd/campusosctl' >&2
      rm -rf -- "$database_scratch"
      return 127
    fi
    database_ctl="$database_scratch/campusosctl"
    if ! (cd "$database_repo_root" && GOCACHE="${GOCACHE:-$database_repo_root/.cache/go-build}" go build -o "$database_ctl" ./cmd/campusosctl); then
      rm -rf -- "$database_scratch"
      return 1
    fi
    database_protocol="$("$database_ctl" database protocol 2>/dev/null)" || database_protocol=''
  fi
  if [[ "$database_protocol" != campusos.database-environment/v1 ]]; then
    echo 'campusosctl is outdated; explicitly rebuild ./cmd/campusosctl before maintenance' >&2
    rm -rf -- "$database_scratch"
    return 2
  fi
  local database_args=(database environment --file "$database_scratch/environment" --client "$requested_client")
  if [[ "$host_only" == true ]]; then database_args+=(--host-only); fi
  if ! "$database_ctl" "${database_args[@]}"; then
    rm -rf -- "$database_scratch"
    return 1
  fi
  local database_key database_value
  while IFS= read -r -d '' database_key && IFS= read -r -d '' database_value; do
    if [[ ! "$database_key" =~ ^[A-Z_][A-Z0-9_]*$ ]]; then
      echo 'invalid private database environment' >&2
      rm -rf -- "$database_scratch"
      return 1
    fi
    if [[ "$database_key" == PG* && -z "$database_value" ]]; then
      unset "$database_key"
    else
      export "$database_key=$database_value"
    fi
  done <"$database_scratch/environment"
  rm -rf -- "$database_scratch"
}
