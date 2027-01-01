# CampusOS current project status

Use `config/project-status.json` to find the active plan and progress directory. Check the last numbered progress record and working tree before starting. The [roadmap](../../../../docs/plan/04-实施路线与验收.md) distinguishes planned outcomes from recorded evidence. Check [current sources](../../../../docs/architecture/源码物理布局与重构路线.md) when paths differ.

## What runs today

| Component | Start reading | Verification |
| --- | --- | --- |
| Linux site and CLI | `cmd/server`, `cmd/campusosctl`, `internal/app` | `make server-build test lineages` |
| Data and ownership | `internal/domains`, `internal/flows`, `internal/operations`, `migrations/modular` | `make database-check architecture-check` |
| Member and administrator browsers | `apps/web`, `apps/admin`, `packages`, `sdk/typescript` | `make install ui-test browser` |
| Site governance | `contracts/admin-plugins`, `internal/extensions`, `internal/flows/reviewhints`, `internal/domains/inference` | Server tests and real browser suites use local fixtures |
| Personal access | `contracts/http/personal-v1.openapi.json`, `sdk/personal-api/dotnet` | `make personal-check` |
| Windows client | `apps/windows`, `plugins/windows`, `tools/clientpack`, `deploy/windows` | `make windows-check desktop-integration` plus native verification |
| Appearance | `resources/themes`, `sdk/theme`, `tools/theme` | `make theme-test visual` |
| Public docs | `docs-site`, `integrations/napcat-campusos/tools/catalog.mjs` | `make docs-browser qqbot-check` |

Web handles the forum, search, files, documents and device authorization. Only the administrator app accepts management extensions. The personal client uses delegated v1 grants. Its plugin host, desktop model connections and credentials do not ship in the site. Treat `archive/` and `backups/source/` as separate historical material.

## Verification boundaries

1. Follow the [development guide](../../../../docs/help/模块化实例开发.md) or the [separate Docker development setup](../../../../docs-site/deployment/docker-development.md). Keep process settings, databases, originals and backups private. Test changes against isolated fixtures.
2. The service checks migration history on startup. Use the explicit CLI only on an authorized instance. See [recovery](../../../../docs/help/模块化备份与恢复.md).
3. The [native and container release](../../../../docs/help/模块化部署.md) uses one independently verified Linux candidate. A local dirty candidate proves the recorded tests only.
4. Review [Windows packaging](../../../../deploy/windows/README.md). Cross-building and verifying an unsigned MSIX cannot establish DPAPI, AppContainer, interactive UI, identity trust or lifecycle behavior. Keep those items open until a signed Windows 11 x64 standard-user run supplies evidence.

## Resuming work

Preserve uncommitted changes. Use `git status --short --branch` and local test results to decide what remains. Select the next unmet prerequisite in the roadmap. Record actual changes, commands, results and outstanding limitations under `docs/进度/<stage>/`. Commit or publish only when requested.
