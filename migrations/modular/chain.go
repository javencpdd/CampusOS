// Package modular embeds the ordered, forward-only migration chain of a
// clean installation. Nothing in the existing migrations/*.up.sql lineage
// is included in this package.
package modular

import (
	"crypto/sha256"
	"embed"
	"errors"
	"fmt"
	"io/fs"
	"strings"
)

//go:embed *.sql
var files embed.FS

type Step struct {
	Version  int
	Name     string
	SQL      string
	Checksum string
}

func Chain() ([]Step, error) { return readChain(files) }

func readChain(fsys fs.FS) ([]Step, error) {
	names, err := fs.Glob(fsys, "*.sql")
	if err != nil || len(names) == 0 {
		return nil, errors.New("missing modular migration chain")
	}
	chain := make([]Step, 0, len(names))
	for i, name := range names {
		if !strings.HasPrefix(name, fmt.Sprintf("%06d_", i+1)) {
			return nil, fmt.Errorf("unexpected migration order at %s", name)
		}
		data, err := fs.ReadFile(fsys, name)
		if err != nil {
			return nil, err
		}
		if len(strings.TrimSpace(string(data))) == 0 {
			return nil, fmt.Errorf("empty migration %s", name)
		}
		chain = append(chain, Step{Version: i + 1, Name: name, SQL: string(data), Checksum: fmt.Sprintf("%x", sha256.Sum256(data))})
	}
	return chain, nil
}
