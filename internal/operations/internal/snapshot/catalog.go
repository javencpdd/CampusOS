package snapshot

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/jackc/pgx/v5"
)

type relation struct {
	name                  string
	columns, key, parents []string
}

func (r relation) id() string {
	return pgx.Identifier(strings.Split(r.name, ".")).Sanitize()
}

func fields(columns []string) string {
	quoted := make([]string, len(columns))
	for i, col := range columns {
		quoted[i] = pgx.Identifier{col}.Sanitize()
	}
	return strings.Join(quoted, ",")
}

// All identifiers in COPY/TRUNCATE come from the verified server schema.
// Restoring uses a freshly installed schema. No DDL or SQL is loaded from disk.
func catalog(ctx context.Context, tx pgx.Tx) ([]relation, error) {
	rows, err := tx.Query(ctx, `SELECT n.nspname||'.'||t.relname,
 ARRAY(SELECT a.attname::text FROM pg_attribute a WHERE a.attrelid=t.oid AND a.attnum>0 AND NOT a.attisdropped ORDER BY a.attnum),
 ARRAY(SELECT a.attname::text FROM pg_constraint c CROSS JOIN LATERAL unnest(c.conkey) WITH ORDINALITY k(num,ord)
 JOIN pg_attribute a ON a.attrelid=c.conrelid AND a.attnum=k.num
 WHERE c.conrelid=t.oid AND c.contype='p' ORDER BY k.ord),
 ARRAY(SELECT p.nspname||'.'||r.relname FROM pg_constraint c JOIN pg_class r ON r.oid=c.confrelid
 JOIN pg_namespace p ON p.oid=r.relnamespace WHERE c.conrelid=t.oid AND c.contype='f' AND NOT c.condeferrable)
 FROM pg_class t JOIN pg_namespace n ON n.oid=t.relnamespace
 WHERE n.nspname !~ '^pg_' AND n.nspname NOT IN ('public','information_schema') AND t.relkind='r'
 AND (n.nspname,t.relname)<>('operations','schema_history')
 ORDER BY n.nspname::text COLLATE "C",t.relname::text COLLATE "C"`)
	if err != nil {
		return nil, err
	}
	tables, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (relation, error) {
		var t relation
		err := row.Scan(&t.name, &t.columns, &t.key, &t.parents)
		return t, err
	})
	if err != nil {
		return nil, err
	}
	return order(tables)
}

func order(tables []relation) ([]relation, error) {
	visited := make(map[string]bool)
	var sorted []relation
	for len(sorted) < len(tables) {
		n := len(sorted)
		for _, tab := range tables {
			if visited[tab.name] || slices.ContainsFunc(tab.parents, func(name string) bool { return !visited[name] }) {
				continue
			}
			if !tableName.MatchString(tab.name) || len(tab.key) == 0 || len(tab.columns) == 0 {
				return nil, fmt.Errorf("unsupported snapshot table %s", tab.name)
			}
			sorted = append(sorted, tab)
			visited[tab.name] = true
		}
		if len(sorted) == n {
			return nil, errors.New("cyclic or missing required relation")
		}
	}
	if len(sorted) == 0 {
		return nil, errors.New("empty snapshot schema")
	}
	return sorted, nil
}

type Sequence struct {
	Name   string `json:"name"`
	Value  int64  `json:"value"`
	Called bool   `json:"called"`
}

func sequences(ctx context.Context, tx pgx.Tx) ([]Sequence, error) {
	rows, err := tx.Query(ctx, `SELECT n.nspname||'.'||r.relname FROM pg_class r JOIN pg_namespace n ON n.oid=r.relnamespace
 WHERE n.nspname !~ '^pg_' AND n.nspname NOT IN ('public','information_schema') AND r.relkind='S'
 ORDER BY 1`)
	if err != nil {
		return nil, err
	}
	names, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		return nil, err
	}
	out := make([]Sequence, len(names))
	for i, name := range names {
		if !tableName.MatchString(name) {
			return nil, ErrInvalid
		}
		out[i].Name = name
		sql := "SELECT last_value,is_called FROM " + pgx.Identifier(strings.Split(name, ".")).Sanitize()
		if err = tx.QueryRow(ctx, sql).Scan(&out[i].Value, &out[i].Called); err != nil {
			return nil, err
		}
	}
	return out, nil
}
