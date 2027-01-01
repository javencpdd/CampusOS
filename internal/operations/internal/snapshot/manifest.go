// Package snapshot owns the versioned, data-only format shared by offline
// export, verification and recovery. It never executes a file as a program.
package snapshot

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"time"

	"github.com/google/uuid"

	"github.com/campusos/CampusOS/internal/platform/version"
	"github.com/campusos/CampusOS/migrations/modular"
)

const Format = "campusos.modular.snapshot.v1"
const MaxManifest = 1 << 20

var (
	ErrInvalid   = errors.New("invalid or incomplete modular snapshot")
	ErrVersion   = errors.New("snapshot requires its matching release and PostgreSQL version")
	ErrDifferent = errors.New("source has changed since the snapshot: keep the restore isolated")
	digest       = regexp.MustCompile("^[a-f0-9]{64}$")
	tableName    = regexp.MustCompile("^[a-z][a-z0-9_]{0,62}[.][a-z][a-z0-9_]{0,62}$")
)

type Manifest struct {
	Format      string     `json:"format"`
	ID          uuid.UUID  `json:"id"`
	Instance    uuid.UUID  `json:"instance"`
	Epoch       uuid.UUID  `json:"epoch"`
	Created     time.Time  `json:"created"`
	Application string     `json:"application"`
	Revision    string     `json:"revision"`
	Schema      int        `json:"schema"`
	Migrations  string     `json:"migrations"`
	Structure   string     `json:"structure"`
	PostgreSQL  int        `json:"postgresql"`
	Encoding    string     `json:"encoding"`
	Collation   string     `json:"collation"`
	CType       string     `json:"ctype"`
	Keys        []string   `json:"keyReferences"`
	Tables      []Table    `json:"tables"`
	Sequences   []Sequence `json:"sequences"`
	Files       Inventory  `json:"files"`
}

type Table struct {
	Name   string `json:"name"`
	Rows   int64  `json:"rows"`
	Bytes  int64  `json:"bytes"`
	SHA256 string `json:"sha256"`
}

type Inventory struct {
	Volume uuid.UUID `json:"volume"`
	Count  int64     `json:"count"`
	Bytes  int64     `json:"bytes"`
	SHA256 string    `json:"sha256"`
}

func Fingerprint() (int, string, error) {
	chain, err := modular.Chain()
	if err != nil {
		return 0, "", err
	}
	h := sha256.New()
	for _, m := range chain {
		fmt.Fprintf(h, "%d %s %s\n", m.Version, m.Name, m.Checksum)
	}
	return len(chain), fmt.Sprintf("%x", h.Sum(nil)), nil
}

func (m Manifest) Validate() error {
	n, signature, err := Fingerprint()
	if err != nil {
		return err
	}
	if m.Format != Format || m.Application != version.Display || m.Revision != version.Revision || m.Schema != n || m.Migrations != signature || m.PostgreSQL != 16 || m.Encoding != "UTF8" {
		return ErrVersion
	}
	if m.ID == uuid.Nil || m.Epoch == uuid.Nil || m.Instance == uuid.Nil || m.Created.IsZero() || !digest.MatchString(m.Structure) || m.Collation == "" || m.CType == "" || len(m.Tables) == 0 || m.Keys == nil || !slices.IsSorted(m.Keys) {
		return ErrInvalid
	}
	if m.Files.Volume == uuid.Nil {
		if m.Files != (Inventory{}) {
			return ErrInvalid
		}
	} else if m.Files.Count < 0 || m.Files.Bytes < 0 || !digest.MatchString(m.Files.SHA256) {
		return ErrInvalid
	}
	for i, k := range m.Keys {
		if !reference.MatchString(k) || i > 0 && m.Keys[i-1] == k {
			return ErrInvalid
		}
	}
	seen := map[string]bool{}
	for _, table := range m.Tables {
		if !tableName.MatchString(table.Name) || seen[table.Name] || table.Rows < 0 || table.Bytes < 0 || !digest.MatchString(table.SHA256) {
			return ErrInvalid
		}
		seen[table.Name] = true
	}
	for _, seq := range m.Sequences {
		if !tableName.MatchString(seq.Name) || seen[seq.Name] || seq.Value < 1 {
			return ErrInvalid
		}
		seen[seq.Name] = true
	}
	return nil
}
