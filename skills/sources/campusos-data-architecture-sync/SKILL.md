---
name: campusos-data-architecture-sync
description: Audit CampusOS migration history and synchronize PostgreSQL structure with the Admin catalog, the generated database guide and documented storage boundaries. Use for schema changes, recovery or compatibility reviews, and the data architecture page.
---

# CampusOS Data Architecture Sync

> 更新时间：2027-01-01

Maintain the source-controlled catalog used by `apps/admin/src/features/architecture/pages/CatalogPage.vue` and `/admin/architecture`. It describes the checked source schema. Never expose a running database, actual rows, secrets, user content or private paths in this view.

## Workflow

1. Confirm the [migration safety contract](references/migration-safety-contract.md) and run `python3 -B skills/sources/campusos-data-architecture-sync/scripts/check_architecture_sync.py --root .`. Investigate pre-existing differences before updating references.
2. Read `migrations/modular/` and the owning domain or operation. Check the schema as it exists after the full chain. Identify new tables, altered columns, explicit indexes, foreign keys and service-level dependencies.
3. Follow the [catalog contract](references/schema-visualization-contract.md). Maintain each table under `apps/admin/src/features/architecture/catalog/domains/<schema>.json`, with a Chinese title, purpose, original migration, ordered fields, indexes and actual foreign keys.
4. Run `make database-er` to refresh `migrations.json` and `docs/architecture/数据库目录.md`. Review both outputs. Update `docs/architecture/数据存储与备份边界.md` and the corresponding operating guide if persistence changed.
5. Run `make database-check lineages architecture-check`. The database check uses an isolated PostgreSQL instance. For Admin changes use `make admin-build ui-test browser`. For upgrades rehearse using the documented isolated release procedures.
6. Report which structures changed, exact validation commands, compatibility, recovery path and any missing evidence. Keep private configuration, data and backups out of version control.
