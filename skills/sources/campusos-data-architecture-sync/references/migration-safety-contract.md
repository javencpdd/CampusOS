# Migration history and recovery

`migrations/modular/` is the sole active PostgreSQL chain. Six-digit numbered SQL files are embedded by the Go package. Each applied migration has a checksum and a schema fingerprint. Initialization checks the history inside a transaction. The site verifies its expected version at startup.

## Review

- Keep published migrations immutable. Append a forward correction for changes to existing databases. Consider every affected reader, writer, index, constraint, backfill, retained object and permission.
- Check the cumulative structure and actual workload before calling two indexes redundant. Inspect locking time, temporary disk requirements, concurrent writes and operation ordering.
- Test both an empty database and a disposable same-chain prior version with representative content. Confirm a mismatched chain or later database is refused. Check counts, visibility, ownership, audit rows, original hashes and document versions.
- Use `make database-check lineages` and a release exercise against independent checksums. A new schema can make switching binaries unsafe. Failed uncommitted initialization rolls back. After commit, use a forward repair or an independently verified consistent backup.
- For restoration, fence the old writer, review the quarantined target and activate one owner. Never discard new writes. Keep source and target credentials separate. Follow `docs/help/模块化备份与恢复.md`.

Do not run initialization, backup, restoration or failure injection against an unrelated running instance.
