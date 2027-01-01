package bootstrap_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/campusos/CampusOS/migrations/modular"
	"github.com/campusos/CampusOS/tests/fixtures"
)

type table struct {
	Indexes    []string          `json:"indexes"`
	Name       string            `json:"name"`
	Title      string            `json:"title"`
	Purpose    string            `json:"purpose"`
	Fields     []string          `json:"fields"`
	Migration  string            `json:"migration"`
	References map[string]string `json:"references"`
}

func TestModularCatalogReflectsInstalledTables(t *testing.T) {
	_, pool := fixtures.Instance(t)
	ctx := t.Context()
	chain, err := modular.Chain()
	if err != nil {
		t.Fatal(err)
	}
	versions := map[string]bool{}
	for _, m := range chain {
		versions[m.Name] = true
	}
	expected := map[string]table{}
	files, err := filepath.Glob("../../../apps/admin/src/features/architecture/catalog/domains/*.json")
	if err != nil {
		t.Fatal(err)
	}
	for _, path := range files {
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		var tables []table
		if err := json.Unmarshal(data, &tables); err != nil {
			t.Fatal(err)
		}
		for _, def := range tables {
			full := strings.TrimSuffix(filepath.Base(path), ".json") + "." + def.Name
			if _, dup := expected[full]; dup || def.Title == "" || def.Purpose == "" || !versions[def.Migration] {
				t.Fatalf("missing or duplicate ownership: %s", full)
			}
			expected[full] = def
		}
	}
	rows, err := pool.Query(ctx, `SELECT table_schema||'.'||table_name, array_agg(column_name::text ORDER BY ordinal_position)
 FROM information_schema.columns WHERE table_schema NOT IN ('pg_catalog','information_schema')
 GROUP BY table_schema,table_name`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	seen := map[string]bool{}
	for rows.Next() {
		var name string
		var columns []string
		if err := rows.Scan(&name, &columns); err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(expected[name].Fields, columns) {
			t.Errorf("catalog %s should contain %v", name, columns)
		}
		seen[name] = true
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	// Composite foreign keys can share a column pair. The UI documents each pair once.
	fks, err := pool.Query(ctx, `SELECT DISTINCT n.nspname||'.'||r.relname, a.attname, m.nspname||'.'||s.relname||'.'||b.attname
   FROM pg_constraint c
   JOIN pg_class r ON r.oid=c.conrelid JOIN pg_namespace n ON n.oid=r.relnamespace
   JOIN pg_class s ON s.oid=c.confrelid JOIN pg_namespace m ON m.oid=s.relnamespace
   CROSS JOIN LATERAL unnest(c.conkey,c.confkey) AS k(child,parent)
   JOIN pg_attribute a ON a.attrelid=c.conrelid AND a.attnum=k.child
   JOIN pg_attribute b ON b.attrelid=c.confrelid AND b.attnum=k.parent
   WHERE c.contype='f'`)
	if err != nil {
		t.Fatal(err)
	}
	defer fks.Close()
	for fks.Next() {
		var name, field, ref string
		if err := fks.Scan(&name, &field, &ref); err != nil {
			t.Fatal(err)
		}
		if expected[name].References[field] != ref {
			t.Errorf("missing foreign key %s.%s -> %s", name, field, ref)
		}
		delete(expected[name].References, field)
	}
	if err := fks.Err(); err != nil {
		t.Fatal(err)
	}
	indexes, err := pool.Query(ctx, `SELECT n.nspname||'.'||t.relname, i.relname FROM pg_index x
 JOIN pg_class t ON x.indrelid=t.oid JOIN pg_namespace n ON n.oid=t.relnamespace
 JOIN pg_class i ON i.oid=x.indexrelid
 WHERE n.nspname !~ '^pg_' AND n.nspname NOT IN ('public','information_schema')
 AND NOT EXISTS (SELECT 1 FROM pg_constraint c WHERE c.conindid=x.indexrelid AND c.contype IN ('p','u','x'))`)
	if err != nil {
		t.Fatal(err)
	}
	actual := map[string][]string{}
	for indexes.Next() {
		var name, idx string
		if err := indexes.Scan(&name, &idx); err != nil {
			t.Fatal(err)
		}
		actual[name] = append(actual[name], idx)
	}
	indexes.Close()
	if err := indexes.Err(); err != nil {
		t.Fatal(err)
	}
	for name, def := range expected {
		slices.Sort(actual[name])
		slices.Sort(def.Indexes)
		if !slices.Equal(actual[name], def.Indexes) {
			t.Errorf("%s indexes %v, want %v", name, actual[name], def.Indexes)
		}
		if !seen[name] || len(def.References) > 0 {
			t.Errorf("extra catalog table or foreign keys %s %v", name, def.References)
		}
	}
}
