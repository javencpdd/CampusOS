// Command architecture checks the default Go package graph and every
// checked-in or untracked source file, including nested modules and build tags.
package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"go/parser"
	"go/token"
	"io"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/campusos/CampusOS/internal/app"
	"github.com/campusos/CampusOS/internal/platform/descriptor"
	"github.com/campusos/CampusOS/tools/architecture/policy"
)

type graph struct {
	defs        descriptor.Catalog
	prod, tests map[string]bool
	failures    []string
}

func (g *graph) check(pkg, target string, test bool, file string) {
	set := g.prod
	if test {
		set = g.tests
	}
	set[pkg+" -> "+target] = true
	if reason := violation(g.defs, pkg, target, test); reason != "" {
		g.failures = append(g.failures, fmt.Sprintf("%s imports %s: %s", file, target, reason))
	}
}

func (g *graph) packages() error {
	cmd := exec.Command("go", "list", "-deps", "-json=ImportPath,Imports,TestImports,XTestImports", "./...")
	cmd.Stderr = os.Stderr
	data, err := cmd.Output()
	if err != nil {
		return err
	}
	dec := json.NewDecoder(bytes.NewReader(data))
	production := make(imports)
	count := 0
	for {
		var p struct {
			ImportPath                         string
			Imports, TestImports, XTestImports []string
		}
		if err := dec.Decode(&p); errors.Is(err, io.EOF) {
			break
		} else if err != nil {
			return err
		}
		from, ok := strings.CutPrefix(p.ImportPath, host)
		if !ok {
			continue
		}
		count++
		production[from] = p.Imports
		for _, imp := range p.Imports {
			g.check(from, imp, false, from)
		}
		for _, imp := range append(p.TestImports, p.XTestImports...) {
			g.check(from, imp, true, from+" tests")
		}
	}
	fmt.Printf("Go: %d host packages\n", count)
	for _, entry := range policy.Commands() {
		if err := production.checkArtifact(entry); err != nil {
			return err
		}
	}
	if count == 0 {
		return errors.New("empty Go package graph")
	}
	return nil
}

func (g *graph) file(name string, source any) error {
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, name, source, parser.ImportsOnly)
	if err != nil {
		return err
	}
	pkg := path.Dir(name)
	if owner, layer := domain(pkg); owner != "" {
		if _, ok := g.defs[owner]; !ok {
			return fmt.Errorf("unregistered domain %s", owner)
		}
		if owner == "connectors" {
			if !under(pkg, "internal/connectors") || !(layer == "" || layer == "api" || under(layer, "internal") || slices.Contains([]string{"webhook", "message", "mcp", "mail"}, layer)) {
				return fmt.Errorf("unexpected connector package %s", pkg)
			}
		} else if owner == "extensions" {
			if !under(pkg, "internal/extensions") || !slices.Contains([]string{"", "api", "install", "catalog", "grants", "host", "rules"}, layer) {
				return fmt.Errorf("unexpected extension package %s", pkg)
			}
		} else if layer != "" && layer != "api" && !under(layer, "internal") {
			return fmt.Errorf("unexpected public domain package %s", pkg)
		}
	}
	test := strings.HasSuffix(name, "_test.go")
	for _, imp := range f.Imports {
		value, err := strconv.Unquote(imp.Path.Value)
		if err != nil {
			return err
		}
		g.check(pkg, value, test, fset.Position(imp.Pos()).String())
	}
	return nil
}

func run() error {
	defs, err := app.Definitions()
	if err != nil {
		return err
	}
	dirs, err := os.ReadDir("internal/domains")
	if err != nil {
		return err
	}
	for _, d := range dirs {
		if !d.IsDir() {
			continue
		}
		if _, ok := defs[d.Name()]; !ok {
			return fmt.Errorf("domain missing from assembly: %s", d.Name())
		}
	}
	for id := range defs {
		dir := filepath.Join("internal/domains", id)
		if id == "operations" {
			dir = filepath.Join("internal", "operations", "overview")
		} else if id == "extensions" || id == "connectors" {
			dir = filepath.Join("internal", id)
		}
		if _, err := os.Stat(filepath.Join(dir, "module.yaml")); err != nil {
			return err
		}
	}
	g := graph{defs: defs, prod: map[string]bool{}, tests: map[string]bool{}}
	files, err := exec.Command("git", "ls-files", "-co", "--exclude-standard", "-z", "--", "*.go").Output()
	if err != nil {
		return err
	}
	n := 0
	for _, file := range strings.Split(string(files), "\x00") {
		if file == "" {
			continue
		}
		if err := g.file(file, nil); err != nil {
			if errors.Is(err, os.ErrNotExist) {
				continue
			}
			return err
		}
		n++
	}
	if err := g.packages(); err != nil {
		return err
	}
	fmt.Printf("Go: %d files, %d production and %d test edges, %d modules\n", n, len(g.prod), len(g.tests), len(defs))
	if n == 0 || len(g.tests) == 0 {
		return errors.New("incomplete Go source scan")
	}
	slices.Sort(g.failures)
	if len(g.failures) != 0 {
		return errors.New(strings.Join(slices.Compact(g.failures), "\n"))
	}
	return nil
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
