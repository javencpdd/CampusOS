#!/usr/bin/env bash
set -euo pipefail

script_dir="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
python_bin="$(command -v python3 || command -v python)"
exec "$python_bin" -I -B -X utf8 "$script_dir/check_task.py" "$@"
