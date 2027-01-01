# Catalog verification

The offline checker in `scripts/schema_catalog.py` reads `migrations/modular/*.sql` in order, verifies the schema-qualified tables and creation migrations, and compares the domain JSON describing them. The Admin view uses the same JSON.

- One file per schema under `apps/admin/src/features/architecture/catalog/domains`. A table keeps the SQL filename that created it, even after field changes.
- Keep `fields` in effective database order. Document explicit indexes in `indexes`. Record actual foreign keys in `references`. Keep logical relationships in the domain and storage guides.
- Generate the migration timeline, database catalog, and schema diagrams with `make database-er`. Never repair drift by editing only the generated output.
- `make catalog-check` compares repository files. `make database-check` also checks PostgreSQL after initialization. The database determines actual columns, target columns and indexes.
- Preserve owner boundaries and recovery instructions in the data storage guide. No credentials, row content, runtime path values or database access are required to render the catalog.
