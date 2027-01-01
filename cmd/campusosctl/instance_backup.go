package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/campusos/CampusOS/internal/app/maintenance"
	"github.com/campusos/CampusOS/internal/operations/backup"
	"github.com/campusos/CampusOS/internal/operations/bootstrap"
	"github.com/campusos/CampusOS/internal/operations/restore"
	"github.com/campusos/CampusOS/internal/platform/config"
	"github.com/campusos/CampusOS/internal/platform/db"
)

func runSnapshot(args []string, out, stderr io.Writer) int {
	flags := flag.NewFlagSet(args[0], flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	var dir, want string
	usage := "--snapshot DIR --sha256 MANIFEST_SHA256"
	if args[0] == "backup" {
		flags.StringVar(&dir, "output", "", "")
		usage = "--output NEW_DIRECTORY"
	} else {
		flags.StringVar(&dir, "snapshot", "", "")
		flags.StringVar(&want, "sha256", "", "")
	}
	if err := flags.Parse(args[1:]); err != nil || flags.NArg() != 0 || dir == "" || args[0] != "backup" && want == "" {
		fmt.Fprintln(stderr, "usage: campusosctl instance "+args[0]+" "+usage)
		return 2
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if args[0] == "verify" {
		report, err := backup.Verify(ctx, dir, want)
		return printSnapshot(report, err, out, stderr)
	}
	cfg, err := config.Load()
	if err != nil {
		return operationError(stderr, err)
	}
	if args[0] == "restore" {
		report, err := restore.Restore(ctx, cfg, dir, want, maintenance.InspectSnapshot, maintenance.RecoveryPolicy())
		if err != nil {
			return operationError(stderr, err)
		}
		if err = json.NewEncoder(out).Encode(report); err != nil {
			return operationError(stderr, err)
		}
		return 0
	}
	report, err := backup.Create(ctx, cfg, dir, maintenance.InspectSnapshot)
	return printSnapshot(report, err, out, stderr)
}

func printSnapshot(report backup.Report, err error, out, stderr io.Writer) int {
	if err != nil {
		return operationError(stderr, err)
	}
	m := report.Manifest
	result := struct {
		Snapshot    string    `json:"snapshot"`
		Instance    string    `json:"instance"`
		Epoch       string    `json:"epoch"`
		Created     time.Time `json:"created"`
		Schema      int       `json:"schema"`
		Tables      int       `json:"tables"`
		Objects     int64     `json:"objects"`
		ObjectBytes int64     `json:"objectBytes"`
		Digest      string    `json:"sha256"`
	}{m.ID.String(), m.Instance.String(), m.Epoch.String(), m.Created, m.Schema, len(m.Tables), m.Files.Count, m.Files.Bytes, report.Digest}
	if err = json.NewEncoder(out).Encode(result); err != nil {
		return operationError(stderr, err)
	}
	return 0
}

// Surface only curated operator messages. Raw COPY errors may include rows,
// private paths or connection parameters.
func operationError(out io.Writer, err error) int {
	for _, reason := range []error{
		context.Canceled, context.DeadlineExceeded, db.ErrBusy, db.ErrConfig, db.ErrUnavailable,
		bootstrap.ErrUninitialized, bootstrap.ErrPending, bootstrap.ErrNotEmpty, bootstrap.ErrDrift,
		bootstrap.ErrChanged, bootstrap.ErrQuarantined, bootstrap.ErrSealed,
		restore.ErrApproval, restore.ErrDifferent, restore.ErrSource, restore.ErrDirectory, backup.ErrPath, backup.ErrStorage, backup.ErrExists, backup.ErrObjects, backup.ErrVersion, backup.ErrInvalid,
	} {
		if errors.Is(err, reason) {
			fmt.Fprintln(out, reason)
			return 1
		}
	}
	fmt.Fprintln(out, "offline operation failed; check configuration, database and storage before retrying")
	return 1
}
