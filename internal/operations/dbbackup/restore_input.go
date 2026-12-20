package dbbackup

import (
	"archive/tar"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"

	"github.com/campusos/CampusOS/pkg/database"
)

type VerifiedDump struct {
	Manifest   Manifest
	ArchiveSHA string
	file       *os.File
	reader     *tar.Reader
}

func (d *VerifiedDump) Read(b []byte) (int, error) { return d.reader.Read(b) }
func (d *VerifiedDump) Close() error               { return d.file.Close() }

// The verified descriptor stays pinned throughout restore. There is no shell,
// path extraction, or reopening an attacker-replaceable archive pathname.
func OpenVerifiedDump(archive string) (*VerifiedDump, error) {
	f, e := os.Open(archive)
	if e != nil {
		return nil, ErrInvalid
	}
	ok := false
	defer func() {
		if !ok {
			f.Close()
		}
	}()
	m, e := verify(f, io.Discard)
	if e != nil {
		return nil, e
	}
	i, e := f.Stat()
	if e != nil {
		return nil, ErrInvalid
	}
	hash := sha256.New()
	if _, e = io.Copy(hash, io.NewSectionReader(f, 0, i.Size())); e != nil {
		return nil, e
	}
	_, tr, _, e := manifestReader(f)
	if e != nil {
		return nil, e
	}
	ok = true
	return &VerifiedDump{Manifest: m, ArchiveSHA: hex.EncodeToString(hash.Sum(nil)), file: f, reader: tr}, nil
}
func RuntimeSchemaDigest(directory string) (string, error) {
	files, e := filepath.Glob(filepath.Join(directory, "*.up.sql"))
	if e != nil || len(files) == 0 {
		return "", ErrInvalid
	}
	sort.Strings(files)
	parts := make([]string, 0, len(files))
	for _, file := range files {
		version, _, ok := strings.Cut(filepath.Base(file), "_")
		if !ok || len(version) != 6 {
			return "", ErrInvalid
		}
		b, e := os.ReadFile(file)
		if e != nil {
			return "", ErrInvalid
		}
		hash := sha256.Sum256(b)
		parts = append(parts, version+":"+hex.EncodeToString(hash[:]))
	}
	h := sha256.Sum256([]byte(strings.Join(parts, "\n")))
	return hex.EncodeToString(h[:]), nil
}

// PostgreSQLRestorer is used only behind recovery's empty-target and maintenance checks.
type PostgreSQLRestorer struct {
	executable, dsn string
	environment     []string
}

// PreparePostgreSQLRestore checks client availability and freezes the resolved
// connection before recovery writes its quarantine marker or replaces any file.
func PreparePostgreSQLRestore(connection database.Connection) (*PostgreSQLRestorer, error) {
	executable, err := exec.LookPath("pg_restore")
	if err != nil {
		return nil, ErrUnavailable
	}
	dsn, err := connection.ClientDSN()
	if err != nil {
		return nil, ErrUnavailable
	}
	return &PostgreSQLRestorer{executable: executable, dsn: dsn, environment: connection.ClientEnvironment()}, nil
}
func (r *PostgreSQLRestorer) Restore(ctx context.Context, input io.Reader) error {
	cmd := exec.CommandContext(ctx, r.executable, "--exit-on-error", "--single-transaction", "--no-owner", "--no-privileges", "--dbname", r.dsn)
	cmd.Env = append([]string(nil), r.environment...)
	cmd.Stdin = input
	cmd.Stdout = io.Discard
	cmd.Stderr = io.Discard
	if cmd.Run() != nil {
		return ErrUnavailable
	}
	return nil
}
