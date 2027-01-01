#!/usr/bin/env bash
set -euo pipefail

script_dir="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
default_repo="$(cd "$script_dir/../../../.." && pwd)"

repo="$default_repo"
stage=""

if [[ $# -ge 1 ]]; then
  if [[ "$1" =~ ^v[0-9]+\.[0-9]+-dev$ ]]; then
    stage="$1"
  else
    repo="$1"
  fi
fi

if [[ $# -ge 2 ]]; then
  stage="$2"
fi

cd "$repo"

echo "==> repository"
git status -sb

echo "==> branch"
git branch --show-current

python_bin="$(command -v python3 || command -v python)"
"$python_bin" -X utf8 "$script_dir/../../campusos-project-onboarding/scripts/project_context.py" --stage "$stage"

echo "==> diff whitespace check"
git diff --check

echo "==> line endings"
"$python_bin" scripts/check-line-endings.py --include-untracked

echo "==> isolated Go tests"
run_go="${CAMPUSOS_SKILL_RUN_GO:-auto}"
case "$run_go" in
  true|1|yes|auto)
    GOCACHE="${GOCACHE:-$PWD/.cache/go-build}" make test
    ;;
  false|0|no)
    echo "skipped by CAMPUSOS_SKILL_RUN_GO=$run_go"
    ;;
  *)
    echo "invalid CAMPUSOS_SKILL_RUN_GO=$run_go (expected auto, true or false)" >&2
    exit 2
    ;;
esac
