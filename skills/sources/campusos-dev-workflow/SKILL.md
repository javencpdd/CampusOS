---
name: campusos-dev-workflow
description: Complete and locally commit one coherent CampusOS version-stage implementation or documentation task with progress evidence and impact-based validation. Use only when the user explicitly invokes this Skill or explicitly requests a Git commit; do not use it for ordinary uncommitted development work.
---

# CampusOS Dev Workflow

> 更新时间：2027-01-01

## Core Rule

Complete one coherent CampusOS development task at a time for the active version stage. For each completed task:

1. Identify the requested work and read the development stage and plan entry in `config/project-status.json`.
2. Read the relevant milestone in `docs/plan/` and the latest progress evidence for the selected stage.
3. Implement the scoped code or documentation change.
4. Add or update one progress document under `docs/进度/<stage>/`.
5. Run validation appropriate to the touched files.
6. Commit locally with a focused commit message.
7. Do not push unless the user explicitly requests it.

Read `references/campusos-versioned-dev.md` when selecting a stage, choosing the next task, writing progress docs, or deciding validation scope.

## Repository Assumptions

Use the active CampusOS workspace or derive the repository root from this Skill directory. Never assume a particular
drive, home directory, or operating system.

Plan and progress paths

```text
docs/plan/README.md
docs/进度/<stage>/
```

If a future stage does not have a directory yet, create it only when the task requires a progress document for that stage.

## Workflow

### 1. Pre-flight

Run:

```bash
git status -sb
git branch --show-current
```

If the worktree is dirty, distinguish existing user changes from changes needed for the current task. Do not revert unrelated changes.

Use the requested stage if specified. Otherwise `development_stage` in `config/project-status.json`
selects the progress directory. The `plan` field points to the single architecture plan. Stages A (admin and Web), B (personal API) and C (Windows)
are planned independently of runtime versions and historical delivery records.

### 2. Read Context

Read the plan entry and the latest progress for the selected stage. For the current working tree:

```bash
cat config/project-status.json
cat docs/plan/README.md
cat docs/plan/04-实施路线与验收.md
find docs/进度/v1.2-dev -maxdepth 1 -type f | sort -V | tail -n 5
```

Historical reports in `docs/evidence/` and prior progress describe the versions they tested.

### 3. Select Scope

Follow the user's requested scope. For a continuation, select work using the milestone dependencies, actual
implementation and acceptance evidence. Check the target paths in `docs/plan/02-源码与部署布局.md` against
the current source map before deciding where to edit.

Start with the physical source map in `docs/architecture/源码物理布局与重构路线.md`.

- `cmd/server` and `internal/app` assemble the site. Domain code lives in `internal/domains` and cross-domain use cases in `internal/flows`. Check the single `migrations/modular` chain with `make database-check`.
- `apps/web` and `apps/admin` are separate browser clients. Verify audience-specific HTTP interfaces under `contracts/http`. Use `make theme-test visual` for the style matrix.
- Admin rules live in `internal/extensions`, `sdk/admin-plugins` and `plugins/admin`. The only site model path is `internal/domains/inference` for confirmed administrator text.
- Personal tools use `contracts/http/personal-v1.openapi.json` and `sdk/personal-api`. Personal plugins and AI belong to `apps/windows`. Consult `deploy/windows/README.md` before making distribution claims.
- Docker development starts at `scripts/docker-dev.sh` or `scripts/docker-dev.ps1`. Deployment and recovery use the independently verified server package.
- Progress documentation belongs under `docs/进度/<stage>/`.
- Keep target architecture and acceptance changes in the relevant chapter of `docs/plan/`.

### 4. Progress Documentation

Create or update exactly one task progress document for each completed task:

```text
docs/进度/<stage>/<stage-without-dev>.<task-number>-dev.md
```

Examples:

```text
docs/进度/v1.2-dev/v1.2.333-dev.md
```

Use the next available task number in that stage. Add one dated link in `docs/进度/README.md` using the same Asia/Shanghai date, and refresh the index date. Keep the standard sections:

```markdown
# CampusOS v1.2.N-dev 进度说明

> YYYY-MM-DD · 简述本次工作和验收范围

## 1. 本次目标
## 2. 完成内容
## 3. 修改文件
## 4. 验证结果
## 5. 后续任务
```

Use concrete file paths and exact validation commands. If a validation step was not run, state why.

### 5. Validation

Always run the non-destructive base checks:

```bash
git diff --check
python3 scripts/check-line-endings.py --include-untracked
```

Run targeted and then broader tests according to the touched surface. Use a workspace-local `GOCACHE` on Windows and
a disk-backed workspace cache on Linux. Do not treat a documentation-only change as authority to run stateful migrations.

Add validation based on changed files:

```bash
make web-build admin-build ui-test
make database-check lineages
make architecture-check test browser
make docs-browser
python3 - <<'PY'
from pathlib import Path
import yaml
for p in Path('.github/workflows').glob('*.yml'):
    yaml.safe_load(p.read_text())
    print(p, 'ok')
PY
```

Optional helper:

```bash
skills/sources/campusos-dev-workflow/scripts/check_task.sh
skills/sources/campusos-dev-workflow/scripts/check_task.sh v1.2-dev
```

### 6. Commit

Commit only because this Skill is explicitly selected or the user explicitly requested a commit, and only after validation
passes:

```bash
git status -sb
git add <changed-files>
git commit -m "<type>: <short CampusOS task summary>"
```

Use one focused commit per completed task. Do not commit unrelated dirty files.

Common commit types:

- `feat:` for implementation features.
- `fix:` for bug fixes.
- `docs:` for documentation-only tasks.
- `test:` for test-only changes.
- `chore:` for scripts, skill updates, or workflow maintenance.

## Output Summary

After committing, report:

- Completed task.
- Target stage.
- Progress doc path, if one was created or updated.
- Validation commands and result.
- Commit hash and message.
- Whether the branch is ahead of upstream.
