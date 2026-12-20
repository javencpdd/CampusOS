package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"time"

	"github.com/campusos/CampusOS/internal/operations/dbbackup"
	"github.com/campusos/CampusOS/internal/operations/recovery"
	"github.com/campusos/CampusOS/pkg/config"
)

func runDatabaseBackup(args []string, stdout, stderr io.Writer) int {
	usage := "usage: campusosctl database-backup <verify|extract|restore> --archive <file> [--destination <new-dir> | --database <empty-db> --data-root <offline-data> --migrations <dir> --confirm-offline]"
	if len(args) == 0 {
		fmt.Fprintln(stderr, usage)
		return 2
	}
	fs := flag.NewFlagSet("database-backup", flag.ContinueOnError)
	fs.SetOutput(stderr)
	archive := fs.String("archive", "", "database-only backup archive")
	destination := fs.String("destination", "", "new private extraction directory")
	database := fs.String("database", "", "exact empty target database")
	root := fs.String("data-root", "data", "offline persistent filesystem root (files are retained)")
	migrations := fs.String("migrations", "migrations", "prebuilt migration directory")
	confirm := fs.Bool("confirm-offline", false, "all application and external writers are stopped")
	if fs.Parse(args[1:]) != nil || fs.NArg() != 0 || *archive == "" {
		fmt.Fprintln(stderr, usage)
		return 2
	}
	var result any
	var e error
	switch args[0] {
	case "verify":
		result, e = dbbackup.Verify(*archive)
	case "extract":
		if *destination == "" {
			fmt.Fprintln(stderr, usage)
			return 2
		}
		result, e = dbbackup.Extract(*archive, *destination)
	case "restore":
		if !*confirm || *database == "" {
			fmt.Fprintln(stderr, "database_backup.offline_empty_database_required")
			return 2
		}
		deployment := config.Load()
		dsn, targetError := deployment.Database.MaintenanceDSN()
		if targetError != nil {
			fmt.Fprintln(stderr, targetError)
			return 1
		}
		if e := deployment.CurrentStorageLayout().ValidateRecoveryRoot(*root); e != nil {
			fmt.Fprintln(stderr, e.Error())
			return 1
		}
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
		defer cancel()
		pool, err := recovery.OpenPool(ctx, dsn)
		if err != nil {
			fmt.Fprintln(stderr, "database_backup.database_unavailable")
			return 1
		}
		defer pool.Close()
		result, e = recovery.ApplyDatabaseSnapshot(ctx, pool, dsn, *archive, recovery.ApplyOptions{DataRoot: *root, Database: *database, Migrations: *migrations})
	default:
		fmt.Fprintln(stderr, usage)
		return 2
	}
	if e != nil {
		fmt.Fprintln(stderr, "database_backup.operation_failed; verify backup and target locally; any recovery barrier remains in place")
		return 1
	}
	if json.NewEncoder(stdout).Encode(result) != nil {
		return 1
	}
	return 0
}
