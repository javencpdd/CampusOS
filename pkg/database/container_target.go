package database

import (
	"context"
	"crypto/rand"
	"encoding/binary"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"regexp"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
)

var ErrContainerTarget = errors.New("database.container_target_unverified")
var containerName = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9_.-]{0,127}$`)
var containerID = regexp.MustCompile(`^[a-f0-9]{64}$`)

// VerifyContainer proves that local psql in the selected immutable container
// reaches the same database as the canonical API connection. A random advisory
// lock is a database-scoped challenge; no business row or schema is changed.
func (c Connection) VerifyContainer(parent context.Context, name string) (string, error) {
	if c.parsed == nil || !containerName.MatchString(name) {
		return "", ErrContainerTarget
	}
	ctx, cancel := context.WithTimeout(parent, 15*time.Second)
	defer cancel()
	inspect := exec.CommandContext(ctx, "docker", "inspect", "--format", "{{.Id}}", name)
	output, err := inspect.Output()
	if err != nil {
		return "", ErrContainerTarget
	}
	id := strings.TrimSpace(string(output))
	if !containerID.MatchString(id) {
		return "", ErrContainerTarget
	}
	conn, err := pgx.ConnectConfig(ctx, c.parsed.ConnConfig.Copy())
	if err != nil {
		return "", ErrContainerTarget
	}
	defer func() {
		closeContext, closeCancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer closeCancel()
		_ = conn.Close(closeContext)
	}()
	var nonce [8]byte
	if _, err = rand.Read(nonce[:]); err != nil {
		return "", ErrContainerTarget
	}
	key := int64(binary.LittleEndian.Uint64(nonce[:]))
	if _, err = conn.Exec(ctx, "SELECT pg_catalog.pg_advisory_lock($1)", key); err != nil {
		return "", ErrContainerTarget
	}
	// Conninfo quoting prevents a database name containing '=' from becoming
	// connection options. Docker imports PGPASSWORD from env, never argv.
	localDSN, err := c.ContainerDSN()
	if err != nil {
		return "", ErrContainerTarget
	}
	check := exec.CommandContext(ctx, "docker", "exec", "-e", "PGPASSWORD", id, "psql", "-X", "-qAt", "--dbname", localDSN, "-c", fmt.Sprintf("SELECT pg_catalog.pg_try_advisory_lock(%d)", key))
	check.Env = append(os.Environ(), "PGPASSWORD="+c.Password)
	output, err = check.Output()
	if err != nil || strings.TrimSpace(string(output)) != "f" {
		return "", ErrContainerTarget
	}
	return id, nil
}

func quoteConnectionValue(s string) string {
	return "'" + strings.NewReplacer("\\", "\\\\", "'", "\\'").Replace(s) + "'"
}
