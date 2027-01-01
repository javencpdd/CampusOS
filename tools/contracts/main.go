// Command contracts generates the modular OpenAPI and browser client from
// the handlers that the application actually binds. Run from repository root.
package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"

	"github.com/campusos/CampusOS/internal/app"
	"github.com/campusos/CampusOS/internal/transport/http/registry"
)

func main() {
	write := flag.Bool("write", false, "regenerate checked-in HTTP artifacts")
	flag.Parse()
	if flag.NArg() != 0 {
		flag.Usage()
		os.Exit(2)
	}
	if err := run(".", *write); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(root string, write bool) error {
	operations, err := app.Operations()
	if err != nil {
		return err
	}
	if err := emit(root, operations, write); err != nil {
		return err
	}
	fmt.Printf("modular HTTP: %d operations, OpenAPI and TypeScript match\n", len(operations))
	return nil
}

var factories = map[string]string{
	"admin": "createAdminAPI", "web": "createAPI", "machine": "createMachineAPI",
}

func emit(root string, ops []registry.Operation, write bool) error {
	groups, err := groupOperations(ops)
	if err != nil {
		return err
	}
	save := func(name string, data []byte) error {
		path := filepath.Join(root, name)
		if write {
			if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
				return err
			}
			return os.WriteFile(path, data, 0644)
		}
		actual, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		if !bytes.Equal(actual, data) {
			return fmt.Errorf("contract drift in %s; inspect the declarations and run make modular-contracts", path)
		}
		return nil
	}
	saveDoc := func(name string, group []registry.Operation) error {
		schema := openapi(group)
		if name != "" {
			allowed := map[string]bool{}
			for _, op := range group {
				allowed[string(op.Audience)] = true
			}
			schemes := schema["components"].(object)["securitySchemes"].(object)
			for key := range schemes {
				if !allowed[key] {
					delete(schemes, key)
				}
			}
		}
		doc, err := json.MarshalIndent(schema, "", "  ")
		if err != nil {
			return err
		}
		return save("contracts/http/"+name+"openapi.json", append(doc, '\n'))
	}
	if err = saveDoc("", ops); err != nil {
		return err
	}
	for _, name := range []string{"web", "admin", "machine", "personal-v1"} {
		group := groups[name]
		if len(group) == 0 {
			return fmt.Errorf("missing audience %s", name)
		}
		if err = saveDoc(name+".", group); err != nil {
			return err
		}
		if name == "personal-v1" {
			continue
		}
		client, err := typescript(group, factories[name])
		if err != nil {
			return err
		}
		if err = save("packages/api-client/src/"+name+"/generated.ts", client); err != nil {
			return err
		}
	}
	return nil
}
