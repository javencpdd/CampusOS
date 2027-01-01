# CampusOS Documentation Routing

Use this reference to select one canonical owner for content removed from `README.md`.

## Routing Table

| Content | Canonical location | README treatment |
| --- | --- | --- |
| Project purpose and current baseline | `README.md` | Keep concise. |
| Minimal first run and primary addresses | `README.md` | Keep concise and link the full guide. |
| Environment and Docker development | `docs-site/deployment/docker-development.md` and `docs/help/模块化实例开发.md` | Keep only prerequisites and first commands |
| Release, migration and recovery | `docs/help/模块化部署.md`, `docs/help/模块化备份与恢复.md` and `deploy/windows/README.md` | Link full operating procedures |
| Admin packages and models | `contracts/admin-plugins/README.md` and `contracts/inference/admin/README.md` | Distinguish installer from reviewer |
| Desktop tools | `apps/windows/README.md` and `sdk/windows-plugins/README.md` | State current validation limits |
| Style packs | `docs/help/模块化风格包.md` and `sdk/theme/README.md` | Keep one user route |
| Skill usage | `skills/guides/` | Link the index from `docs/README.md` |
| Current user workflows | `docs-site/` | Reuse canonical snippets when possible |
| HTTP contracts and permissions | `contracts/http/README.md`, audience-specific OpenAPI files, `sdk/personal-api/dotnet/README.md` | Keep one API entry point |
| Module boundaries, topology, database/file ownership, security design | `docs/architecture/` | Keep one architecture overview link. |
| Completed task evidence and exact verification output | `docs/进度/<stage>/` | Root README links only the latest relevant progress record when useful. |
| Target architecture, priorities, deferred work, acceptance | `docs/plan/README.md` and its admin, personal API and Windows roadmap | Link the single plan entry. |
| Historical machine-readable reports and budgets | `docs/evidence/<version>/` | Refer to the relevant progress record. |
| Release procedures and upgrade evidence | `docs/help/模块化部署.md` and `docs/evidence/README.md` | Link the corresponding progress record. |
| Unscheduled ideas | `docs/Todo/README.md` | Do not present as current product capability. |

## Category Index Rules

`docs/README.md` is the documentation portal. A category may also provide its own `README.md`, for example `skills/guides/README.md`.

When adding a document:

1. Link it from its category index when the category has multiple documents.
2. Link the category index from `docs/README.md` by reader role or documentation type.
3. Link directly from root README only when the document is essential before or immediately after first run.

## Current and retired documents

Maintain active HTTP and plugin contracts under `contracts/`. Link them from `docs/api/README.md`.
Keep Skill guides under `skills/guides/`. Update live references after a move.
For retired notes, preserve any unique source, verify restoration, and keep an index under `archive/legacy/`.
Keep the dates and results of prior tests intact. Current evidence is indexed in `docs/evidence/README.md`.

The `plan` field in `config/project-status.json` selects the architecture plan. Keep a single entry under
`docs/plan/README.md` and route design changes to its chapters. The `development_stage` field selects the
progress directory. Historical measurements under `docs/evidence/` describe the tested versions.
