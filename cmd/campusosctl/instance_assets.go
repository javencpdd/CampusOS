package main

import (
	"context"
	"fmt"
	"io"

	"github.com/campusos/CampusOS/internal/app/maintenance"
	"github.com/campusos/CampusOS/internal/platform/db"
)

func runAssetCheck(ctx context.Context, d *db.Database, dir string, args []string, stdout, stderr io.Writer) int {
	if (len(args) != 1 && len(args) != 2) || args[0] != "check" || len(args) == 2 && args[1] != "--record" {
		fmt.Fprintln(stderr, "usage: campusosctl instance assets check [--record]")
		return 2
	}
	result, err := maintenance.Inspect(ctx, d, dir, len(args) == 2)
	if err != nil {
		fmt.Fprintln(stderr, "inspection incomplete, verify CAMPUSOS_DATA_DIR, storage permissions and database availability")
		return 1
	}
	fmt.Fprintf(stdout, "examined=%d missing=%d corrupt=%d untracked=%d quota_drift=%d pending=%d broken_bindings=%d\n",
		result.Examined, result.Missing, result.Corrupt, result.Untracked, result.QuotaDrift, result.Pending, result.BrokenBindings)
	if !result.Clean() {
		fmt.Fprintln(stderr, "inspection found mismatches or pending work, recheck with writes suspended")
		return 1
	}
	return 0
}
