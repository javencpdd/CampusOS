package bootstrap

import (
	"context"
	"crypto/sha256"
	"fmt"

	"github.com/jackc/pgx/v5"
)

// Fingerprint DDL, never row contents, sequence counters, OIDs, storage size
// or ownership. The stable search_path is set by the transaction. This check
// runs at startup and during migrations only, never on a liveness request.
func structure(ctx context.Context, tx pgx.Tx) (string, error) {
	rows, err := tx.Query(ctx, `
  WITH scopes AS (
    SELECT oid,nspname FROM pg_namespace
    WHERE nspname !~ '^pg_' AND nspname NOT IN ('information_schema','public')
  ), relations AS (
    SELECT c.oid,c.relname,c.relkind,n.nspname
    FROM pg_class c JOIN scopes n ON c.relnamespace=n.oid
  ), definitions AS (
    SELECT json_build_array('schema',nspname)::text AS item FROM scopes
    UNION ALL SELECT json_build_array('relation',nspname,relname,relkind)::text FROM relations
    UNION ALL SELECT json_build_array('column',r.nspname,r.relname,a.attname,
        format_type(a.atttypid,a.atttypmod),a.attnotnull,a.attidentity,a.attgenerated,
        pg_get_expr(d.adbin,d.adrelid))::text
      FROM relations r JOIN pg_attribute a ON a.attrelid=r.oid
      LEFT JOIN pg_attrdef d ON d.adrelid=r.oid AND d.adnum=a.attnum
      WHERE a.attnum>0 AND NOT a.attisdropped AND r.relkind IN ('r','p')
    UNION ALL SELECT json_build_array('constraint',r.nspname,r.relname,c.conname,
       pg_get_constraintdef(c.oid))::text FROM relations r JOIN pg_constraint c ON c.conrelid=r.oid
    UNION ALL SELECT json_build_array('index',pg_get_indexdef(r.oid),i.indisvalid)::text
       FROM relations r JOIN pg_index i ON i.indexrelid=r.oid
    UNION ALL SELECT json_build_array('trigger',r.nspname,r.relname,t.tgenabled,
        pg_get_triggerdef(t.oid),pg_get_functiondef(t.tgfoid))::text
      FROM relations r JOIN pg_trigger t ON t.tgrelid=r.oid WHERE NOT t.tgisinternal
  ) SELECT item FROM definitions ORDER BY item COLLATE "C"`)
	if err != nil {
		return "", err
	}
	defer rows.Close()
	sum := sha256.New()
	for rows.Next() {
		var line string
		if err := rows.Scan(&line); err != nil {
			return "", err
		}
		fmt.Fprintln(sum, line)
	}
	return fmt.Sprintf("%x", sum.Sum(nil)), rows.Err()
}
