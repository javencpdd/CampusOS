# Web and administration regression matrix

Use `apps/web/src/features` or `apps/admin/src/features`. Start from the actual route, component, model and generated request method. Verify the corresponding audience, domain and storage. Keep synthetic evidence only.

| Surface | Compare | Regression folders under `tests/browser` |
| --- | --- | --- |
| Posts and discovery | Board, normalized tags, private visibility, cursor invalidation, author edits, conflicts | `community`, `publishing` |
| File and document selection | Object versus document rights, quotas, references, version conflicts, downloads | `assets`, `documents`, `knowledge` |
| Profile, home and themes | Watch route changes, hidden fields, enabled theme targets, shared layout, safe fallback | `space`, `appearance`, `visual` |
| Credentials | Independent browser sessions, logout, recovery, one-time display, rotation and revocation | `identity` and admin cases |
| Report prompts | Authorized board versus another queue, switch during fetch, stale revisions, role removal | `extensions`, `moderation` |
| Models | No dispatch before confirmation, cancellation, stale target, error handling, plain text and quota | `inference` |
| Notifications | Recipient, source visibility, read status and repeated events | `notifications` |
| Public docs | Linked help excerpts, local search, keyboard tabs, mobile overflow, contrast | `docs/check.mjs` |

## Validation

1. Exercise the owning package and request, including a denied or changed state. `scripts/with-test-postgres.sh` creates a temporary database container for a single command.
2. Check the affected client and actual route first. For cross-client or authorization changes, run `make ui-test browser` once for the production pair. Install missing workspaces via `make install`. Set `CAMPUSOS_BROWSER` to an available local Chrome executable.
3. Run `make theme-test visual` for layout or theme changes. Inspect the generated offline gallery and representative light, dark, compact, narrow and desktop views.
4. Run `make docs-browser` for public documentation. The static site is served by the Playwright test without external requests.
5. Check `docs-site/deployment/docker-development.md` before testing development proxies. Record environment limits and untested devices.
