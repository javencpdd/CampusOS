---
name: campusos-project-onboarding
description: Quickly onboard an agent to the CampusOS repository, current version progress, implemented modules, active docs, migrations, validation commands, and known development boundaries. Use when a user asks an agent to quickly understand CampusOS, continue project work after context loss, review current progress, start a new version-stage task, or decide what to read before changing code.
---

# CampusOS Project Onboarding

> 更新时间：2027-01-01

## Purpose

Use this skill before doing CampusOS project work when the agent needs a fast, accurate picture of the repository state.

The snapshot is useful, but it is not a substitute for checking live files. Treat `references/current-project-status.md` as an orientation document and verify details against code, migrations, README, and progress docs before editing.

## Onboarding Workflow

1. Confirm the repository root from the active workspace or derive it from this Skill directory; support Windows and
   Linux paths and do not hardcode a user home directory.
2. Read `references/current-project-status.md`.
3. Run `scripts/context_snapshot.sh` when current git status, migrations, docs, or skill inventory matters.
4. Read only the task-relevant source files after the snapshot:
   - Architecture plan: use the `plan` entry in `config/project-status.json` to open `docs/plan/README.md`. Consult `docs/plan/04-实施路线与验收.md` for the admin, personal API and Windows stages. Read chapters 05 and 06 for their separate plugin and model boundaries.
   - Runtime and release status: verify current code and `README.md`. Read the documentation portal at `docs/README.md`.
   - Current progress: `development_stage` selects `docs/进度/<stage>/`. Check the latest numbered records and treat historical reports under `docs/evidence/` as evidence for the tested scope only.
   - Documentation status: `docs/help/README.md`, `docs/README.md`
   - Runtime setup in `README.md`, `Makefile`, `scripts/docker-dev.*`, `deploy/` and `docs/help/模块化部署.md`.
   - Backend in `cmd/`, `internal/app/`, `internal/domains/`, `internal/flows/`, `internal/operations/`, `internal/extensions/` and `internal/platform/`.
   - Browser applications in `apps/web/src/`, `apps/admin/src/`, `packages/` and `docs-site/`.
   - Windows desktop in `apps/windows/`. Separate examples in `plugins/admin/` and `plugins/windows/`. SDKs and protocols in `sdk/` and `contracts/`. Appearance in `resources/themes/`.
5. Before editing, check `git status --short` and do not overwrite unrelated user changes.
6. Select a task-specific Skill when it applies:
   - Ordinary task without commit: `campusos-dev-nocommit`
   - Explicit local commit: `campusos-dev-workflow`
   - Docker development: `campusos-docker-development`
   - Web/Admin regression: `campusos-webui-regression`
   - Migration/data architecture: `campusos-data-architecture-sync`
   - README/document routing: `campusos-readme-update`
7. After edits, use the [shared validation matrix](../campusos-dev-nocommit/references/campusos-versioned-dev.md) once per task. For a read-only briefing, stop after gathering evidence.
   - Start with focused tests. Critical Go changes use `make test`, migrations add `database-check lineages` on isolated targets.
   - Build affected clients. For cross-client changes use `make ui-test browser`. For theme packages add `make visual theme-test`.
   - Public docs use `make docs-browser qqbot-check`.
   - Personal API uses `make personal-check`. Desktop uses `make windows-check desktop-integration` plus separate Windows evidence.
   - Documentation: `make readme-check && make docs-links`
   - Architecture: `make architecture-check`
   - Docker launcher changes use `make docker-dev-test`. Add `make docker-deploy-check` for shared deployment logic.
   - Cross-platform text: `python scripts/check-line-endings.py --include-untracked`
   - Shell scripts: `bash -n <script>`
   - Release/high-risk changes: run the applicable restore and browser release gates.

## Output Pattern

When using this skill to brief the user or another agent, summarize:

- Current implementation, milestone evidence and the next relevant task.
- Key implemented modules.
- Native and Docker run/validation commands.
- Server domains, administration, browser, personal API, desktop and style boundaries.
- Boundaries that must not be overstated.
- Files or directories the agent should read next for the requested task.

Keep the summary concise and clearly separate verified current state from planned work.
