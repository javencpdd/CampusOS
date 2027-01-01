---
name: campusos-webui-regression
description: Reproduce, diagnose, fix, and verify CampusOS Web/Admin UI regressions across Vue routes/components, HTTP handlers, Go services/repositories, PostgreSQL data, permissions, and Docker hot reload. Use when a user reports empty lists, unexpected refreshes, missing notifications or fields, form/price problems, avatar/storage behavior, module navigation issues, or a UI result that disagrees with current data or documentation.
---

# CampusOS WebUI Regression

> 更新时间：2027-01-01

## Outcome

Prove the failing layer before editing, preserve API/data/security contracts, add the narrowest regression test, and verify
the same user-visible path against the running application when possible.

Read [regression matrix](references/regression-matrix.md) when the issue crosses navigation, structured content, identity,
notifications, personal storage, Admin projections, or Docker runtime behavior.

## Workflow

1. Preserve unrelated worktree changes and record the exact page, actor, action, expected result, actual result, and whether
   the issue happens once or consistently.
2. Inspect the frontend route, query parameters, API wrapper, component state, loading/error branch, and route watcher.
3. Reproduce the request with authorized synthetic data on an isolated service. Compare one working control request and inspect
   the server log/request ID. Do not infer “no data” from an empty UI until the API status/body is known.
4. Trace the request through handler, service/port, repository, migration/schema, permissions, and stored data. Check ID
   types, feature/thread types, visibility states, pagination, category scopes, transactions, cache keys, and ignored local
   configuration.
5. Fix the owning layer. Do not weaken authorization, public projections, sanitization, quotas, transaction boundaries, or
   migration immutability merely to satisfy the UI.
6. Add a regression test at the lowest layer that reproduced the cause, plus a frontend test when rendering or navigation
   logic contributed. Prefer existing test harnesses and fixtures.
7. Verify in this order: focused backend test, focused frontend test, exact HTTP request, then interactive browser path when
   a browser is available. If no browser exists, report that limitation and provide HTTP/runtime evidence instead of
   claiming a visual pass.
8. Update affected Help/API documentation, official `docs-site` and generated contracts when applicable. Share validation and the current task record with the [main development workflow](../campusos-dev-nocommit/references/campusos-versioned-dev.md). State whether Docker hot reload applied the fix or a rebuild is required.

## Guardrails

- Check `apps/web/src/features` and `apps/admin/src/features` for separate route ownership. Validate the exact audience contract in `contracts/http/`. Keep the member, administrative, personal and machine credential paths separate.
- Test an allowed action and a denied action with isolated identities. Check stale responders, abandoned dialogs, board or account changes, revocation and error recovery.
- Preserve privacy, revisions, quotas, transactional writes, notification deduplication and source visibility. Avoid reloading the entire application to hide stale state.
- Use `docs/help/模块化风格包.md` for style changes. Review both light and dark views. Confirm text contrast, keyboard access, focus return and destructive action confirmations.

## Validation

See [the regression matrix](references/regression-matrix.md). Use a temporary PostgreSQL instance for server changes. Start with affected client tests and the reported browser path. For cross-client or authorization changes run `make ui-test browser` with `CAMPUSOS_BROWSER` set to a local Chrome executable. Add `visual` for the style or layout matrix and `docs-browser` for public documentation changes. Report exactly which environments were tested.

## Report

Report reproduction, root cause, changed owner, regression tests, exact runtime response, visual-browser status, reload or
rebuild requirement, documentation updates, and remaining risk.
