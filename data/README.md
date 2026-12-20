# CampusOS Data Directory

> Last updated: 2026-11-17 (Asia/Shanghai).

`data/` is the default local data root. Its subdirectories have separate
owners and must not be used interchangeably.

| Directory | Purpose |
| --- | --- |
| `plugins/<id>/` | Legacy external-plugin data, retained for historical recovery; not a v5 source or automatic discovery root. Built-in modules are forbidden here. |
| `plugin_data/v5/packages/` | Current managed compressed v5 packages, addressed by immutable digest. Configured by `PLUGIN_DATA_DIR`. |
| `plugin_data/v5/repository/<publisher>/<key>/<version>/` | Temporary plugin repository: original compressed package, detached signature, manifest and backup metadata. No execution or restored authority. |
| `plugin_data/v5/{prepared,data,checkpoints,restored-data}/` | Host-private configuration capsules, plugin data and recovery views. |
| `plugin_data/<legacy-id>/` | Historical plugin KV, caches and snapshots. |
| `module_data/<feature>/` | Retained module files included in backups. Current modules keep facts in PostgreSQL or User Storage; `MODULE_DATA_DIR` does not relocate those facts. Plugin Manager does not package or remove this directory. |
| `resources/<type>/<id>/` | Runtime-free Theme, Homepage, Space Style, Skill, Prompt, Persona and knowledge metadata packages. Each managed package uses `resource.json`. |
| `personal-space/<user-id>/` | User Storage Core root for avatars, rich-text images, schedules, documents and authorized plugin user files. |
| `images/` | Global local images without a user owner. |
| `dist/` | Rebuildable local release/packaging output, outside ordinary whole-site data backup. |
| `config/` | Ordinary local configuration. The managed Logo source follows `dirname(RESOURCE_DIR)/config/branding`; backups normalize it here without dropping this directory. Keep deployment secrets elsewhere. |
| `skills/` | Legacy local/imported Skill storage. Repository development skills remain under the top-level `skills/`. |

Compiled module descriptors live in the repository-level `modules/` directory
and their Go implementations live under `internal/modules/`. They are not data
and are never installed through `data/plugins/`.

PostgreSQL owns system, user, permission and plugin configuration rows in its
separate Docker volume. They are not live per-table files under `data/`.
Administrators can export every table manually or on a schedule to the host's
`backups/database/dev/` or `backups/database/deploy/`; these private archives,
`policy.json` and `status.json` live outside the application file tree. A verified
snapshot replaces the current archive and retains the previous successful one.
The schedule starts disabled. Database-only recovery requires an empty database,
offline authorization quarantine and review; it leaves file data unchanged.
See [backup and recovery](../docs-site/operations/recovery.md) for the separate
whole-site backup and independently held encryption keys.

Validate this boundary with:

```bash
make data-governance-check
make architecture-check
```

Use the prebuilt `bin/campusosctl storage layout --check` to inspect source/owner/archive mappings without creating directories or reading user files. `pkg/storagepaths` supplies the shared defaults and checks; snapshots must stay outside business/resource/key trees. Whole-site restoration requires the target paths to match its normalized data-root and startup barrier. See the [ownership and backup matrix](../docs/architecture/数据存储与备份边界.md).

Resource paths are resolved from process environment or the native working-directory `.env` by `Config.Load`, then injected into Appearance, Logo, themes and personal-space styles at startup. The CLI uses the same configuration for its archive map. Apply directory/mount changes through the deployment and restart; files stay at their existing locations. `MODULES_DIR` describes backup/recovery evidence while runtime descriptors remain embedded in the binary. Deployment paths remain outside the administrator's common runtime-field whitelist.
