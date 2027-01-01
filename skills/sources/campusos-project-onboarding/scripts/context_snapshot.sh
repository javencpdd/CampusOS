#!/usr/bin/env bash
set -euo pipefail

script_dir="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
ROOT_DIR="$(cd "$script_dir/../../../.." && pwd)"
cd "$ROOT_DIR"

section() {
  printf '\n== %s ==\n' "$1"
}

section "Repository"
printf 'root: %s\n' "$ROOT_DIR"
printf 'branch: '
git branch --show-current || true
printf 'head: '
git rev-parse --short HEAD 2>/dev/null || true
git status -sb || true

section "Current README status lines"
sed -n '1,40p' README.md

section "Architecture plan and latest progress"
python_bin="$(command -v python3 || command -v python)"
"$python_bin" -X utf8 "$script_dir/project_context.py" --snapshot

section "Migrations"
rg --files migrations/modular -g '*.sql' | sort

section "Help docs"
rg --files docs/help | sort

section "Skill docs"
rg --files skills/guides 2>/dev/null | sort

section "Project skills"
rg --files skills -g 'SKILL.md' | sort

section "Make targets"
grep -E '^[a-z][a-z0-9-]*( [a-z][a-z0-9-]*)*:' Makefile

section "Key implementation directories"
printf '%s\n' cmd internal/app internal/domains internal/flows internal/extensions internal/platform internal/operations apps/web/src apps/admin/src apps/windows/src packages docs-site contracts sdk plugins resources/themes deploy tests skills
