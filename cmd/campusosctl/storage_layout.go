package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"

	"github.com/campusos/CampusOS/pkg/config"
	"github.com/campusos/CampusOS/pkg/storagepaths"
)

func runStorageLayout(args []string, stdout, stderr io.Writer) int {
	f := flag.NewFlagSet("storage layout", flag.ContinueOnError)
	f.SetOutput(stderr)
	check := f.Bool("check", false, "validate custody, source and backup boundaries without writing")
	output := f.String("backup-output", "", "also validate a whole-site backup output directory")
	pairs := f.Bool("archive-sources", false, "emit validated NUL-delimited source/archive path pairs for backup.sh")
	if f.Parse(args) != nil || f.NArg() != 0 || *pairs && !*check || *output != "" && !*check {
		return 2
	}
	l := config.Load().CurrentStorageLayout()
	if *check {
		for _, e := range []error{l.ValidateSources(), l.ValidateBackupDirectory(l.DatabaseBackups)} {
			if e != nil {
				fmt.Fprintln(stderr, e.Error())
				return 1
			}
		}
		if *output != "" {
			if e := l.ValidateBackupDirectory(*output); e != nil {
				fmt.Fprintln(stderr, e.Error())
				return 1
			}
		}
	}
	sources, e := l.Describe()
	if e != nil {
		fmt.Fprintln(stderr, "storage_layout.unavailable")
		return 1
	}
	if *pairs {
		for _, s := range sources {
			if _, e = fmt.Fprintf(stdout, "%s\x00%s\x00", s.Path, s.ArchivePath); e != nil {
				return 1
			}
		}
		return 0
	}
	backup, e := storagepaths.PhysicalPath(l.DatabaseBackups)
	if e != nil {
		fmt.Fprintln(stderr, "storage_layout.invalid_backup_directory")
		return 1
	}
	recoveryRoot, e := storagepaths.PhysicalPath(l.RecoveryRoot())
	if e != nil {
		return 1
	}
	restoreReady := l.ValidateRestoreRoot(l.RecoveryRoot()) == nil
	report := map[string]any{"contract": storagepaths.Contract, "sources": sources, "database_backup_directory": backup, "recovery_root": recoveryRoot, "canonical_restore_ready": restoreReady, "private_key_store_configured": l.PrivateKeys != "", "checked": *check, "read_only": true}
	if json.NewEncoder(stdout).Encode(report) != nil {
		return 1
	}
	return 0
}
