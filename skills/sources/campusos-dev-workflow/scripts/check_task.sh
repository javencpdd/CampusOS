#!/usr/bin/env bash
set -euo pipefail

# Both entry points only validate. Staging and committing stay separate.
script_dir="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
exec bash "$script_dir/../../campusos-dev-nocommit/scripts/check_task.sh" "$@"
