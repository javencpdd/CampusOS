package main

import (
	"context"
	"fmt"
	"io"
	"strconv"

	"github.com/google/uuid"

	"github.com/campusos/CampusOS/internal/platform/db"
	"github.com/campusos/CampusOS/internal/platform/events"
)

func runDeliveries(ctx context.Context, database *db.Database, args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		totals, failures, err := events.Overview(ctx, database)
		if err != nil {
			fmt.Fprintln(stderr, "could not read delivery counts")
			return 1
		}
		fmt.Fprintln(stdout, "consumer state total")
		for _, t := range totals {
			fmt.Fprintln(stdout, t.Consumer, t.State, t.Total)
		}
		fmt.Fprintln(stdout, "latest suspended deliveries (up to 50): id consumer generation attempts reason")
		for _, f := range failures {
			fmt.Fprintln(stdout, f.ID, f.Consumer, f.Generation, f.Attempts, f.Reason)
		}
		return 0
	}
	if len(args) == 3 && args[0] == "replay" {
		id, err := uuid.Parse(args[1])
		n, nErr := strconv.ParseInt(args[2], 10, 64)
		if err == nil && id != uuid.Nil && id.String() == args[1] && nErr == nil && n > 0 {
			if err = events.Replay(ctx, database, id, n); err != nil {
				fmt.Fprintln(stderr, "replay not confirmed; check the delivery state and generation")
				return 1
			}
			fmt.Fprintln(stdout, "delivery queued")
			return 0
		}
	}
	fmt.Fprintln(stderr, "usage: campusosctl instance deliveries [replay ID GENERATION]")
	return 2
}
