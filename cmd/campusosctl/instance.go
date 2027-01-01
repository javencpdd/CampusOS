package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/signal"
	"syscall"

	"github.com/campusos/CampusOS/internal/operations/bootstrap"
	"github.com/campusos/CampusOS/internal/platform/config"
	"github.com/campusos/CampusOS/internal/platform/db"
)

const instanceUsage = "init|status|admin-init|deliveries|assets|backup|verify|restore|review|activate"

func runInstance(args []string, stdout, stderr io.Writer) int {
	if len(args) > 0 {
		switch args[0] {
		case "admin-init":
			return runInstanceAdmin(args[1:], os.Stdin, stdout, stderr)
		case "review", "activate":
			return runHandoff(args, stdout, stderr)
		case "backup", "verify", "restore":
			return runSnapshot(args, stdout, stderr)
		}
	}
	if len(args) == 0 || (args[0] != "assets" && args[0] != "deliveries" && (len(args) != 1 || args[0] != "init" && args[0] != "status")) {
		fmt.Fprintln(stderr, "usage: campusosctl instance "+instanceUsage)
		return 2
	}
	cfg, err := config.Load()
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	parent, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()
	ctx, stop := context.WithTimeout(parent, cfg.StartTimeout)
	defer stop()
	open := db.Open
	switch args[0] {
	case "init":
		open = db.OpenMaintenance
	case "assets", "deliveries":
		open = bootstrap.OpenWriter
	}
	pool, err := open(ctx, cfg)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	defer pool.Close()
	var state bootstrap.Status
	switch args[0] {
	case "init":
		state, err = bootstrap.Apply(ctx, pool)
	case "status", "deliveries", "assets":
		state, err = bootstrap.Check(ctx, pool)
	}
	if err != nil {
		for _, reason := range []error{bootstrap.ErrUninitialized, bootstrap.ErrNotEmpty, bootstrap.ErrPending, bootstrap.ErrDrift, bootstrap.ErrQuarantined, bootstrap.ErrSealed, context.DeadlineExceeded, context.Canceled} {
			if errors.Is(err, reason) {
				fmt.Fprintln(stderr, reason)
				return 1
			}
		}
		fmt.Fprintln(stderr, "instance schema check or migration failed")
		return 1
	}
	if args[0] == "assets" {
		return runAssetCheck(parent, db.New(pool), cfg.DataDir, args[1:], stdout, stderr)
	}
	if args[0] == "deliveries" {
		return runDeliveries(ctx, db.New(pool), args[1:], stdout, stderr)
	}
	fmt.Fprintf(stdout, "modular schema %06d, applied %d\n", state.Version, state.Applied)
	return 0
}
