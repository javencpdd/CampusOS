# CampusOS Versioned Development Reference

> 更新时间：2027-01-01（Asia/Shanghai）

## Plan, milestones and progress

Use `config/project-status.json` for the active `plan` and `development_stage`. A stage named by the user
selects the relevant progress history. It does not select a separate plan. Use `docs/plan/README.md` to
locate the milestone and distinguish the intended architecture from existing code.

| Question | Repository location |
| --- | --- |
| Which product area owns a capability? | `docs/plan/01-业务与模块边界.md` |
| Where should its code and deployable files live? | `docs/plan/02-源码与部署布局.md` |
| How do domains exchange data? | `docs/plan/03-数据与交互合同.md` |
| Which frontend and style package paths apply? | `docs/plan/02-源码与部署布局.md`, `docs/help/模块化风格包.md` and `sdk/theme/README.md` |
| Which deliverables and checks apply to A, B and C? | `docs/plan/04-实施路线与验收.md` |
| How are admin extensions and models separated? | `docs/plan/05-管理端插件与模型.md` |
| How are local plugins and models isolated? | `docs/plan/06-Windows客户端.md` |
| What runs today? | `docs/architecture/当前架构概览.md`, current code and configuration |
| What has been tested? | `docs/进度/<stage>/` and associated records under `docs/evidence/` |

## Task Selection

Follow the user's scope. When asked to continue, check milestone dependencies against the current worktree
and latest progress. Choose a coherent deliverable whose prerequisites are met. Keep planning, implementation
and verified deployment outcomes distinct. Historical test reports apply to their original scope.

## Progress Document Numbering

Use the next available numeric suffix for the selected stage.

Examples:

```bash
find docs/进度/v1.2-dev -maxdepth 1 -type f -name 'v1.2.*-dev.md' | sort -V
```

If no numbered progress document exists for a new stage, start at:

```text
v<major>.<minor>.0-dev.md
```

Do not rename existing progress documents unless explicitly requested.

## Validation Matrix

| Change type | Required validation |
| --- | --- |
| Go server and CLI | Focused Go tests, then `make test` using an isolated PostgreSQL container |
| Admin extensions and models | `make architecture-check test browser`, simulated providers only |
| Personal API and SDK | `make personal-check` with the pinned .NET SDK |
| Desktop and personal plugins | `make windows-check desktop-integration` and targeted Windows acceptance on an interactive standard account |
| Migration | `make database-check lineages`, isolated upgrade and recovery where relevant |
| Frontend | `make web-build admin-build ui-test browser`. For styles add `make theme-test visual` |
| Docker dev | `make docker-dev-test docker-deploy-check` and relevant isolated runtime HTTP checks |
| Workflow | Python YAML parse; `git diff --check` |
| Docs only | `python scripts/check-doc-links.py`, README/Skill-specific checks, `git diff --check` |
| Skill updates | `quick_validate.py <skill-dir>`; run relevant bundled scripts |

Always run the base checks:

```bash
git diff --check
python3 scripts/check-line-endings.py --include-untracked
```

If validation is skipped, record the reason in the progress document or final summary.

## Documentation Standard

Each progress document should record:

- Objective.
- Actual changes.
- Files changed.
- Validation commands and pass/fail result.
- Risks or follow-up tasks.
- Commit hash after committing, if updating the doc after commit is not required by the user.

Prefer concise tables over long prose.

## Current Baseline

Use `config/project-status.json` and `README.md`. Run `make contracts-check` to verify generated files and `make docs-browser` for public documentation changes. Check the commands in the current Makefile. Only `migrations/modular/` owns the running instance. The site and Windows client have separate delivery and verification procedures.
