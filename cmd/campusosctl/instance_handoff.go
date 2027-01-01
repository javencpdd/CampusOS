package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"syscall"

	"github.com/google/uuid"

	"github.com/campusos/CampusOS/internal/app/maintenance"
	"github.com/campusos/CampusOS/internal/operations/restore"
	"github.com/campusos/CampusOS/internal/platform/config"
)

func runHandoff(args []string, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet(args[0], flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	var p restore.Approval
	var target string
	name := "epoch"
	action := restore.Review
	if args[0] == "activate" {
		name = "confirm-epoch"
		action = restore.Activate
	}
	flags.StringVar(&p.Path, "snapshot", "", "")
	flags.StringVar(&p.Manifest, "sha256", "", "")
	flags.StringVar(&p.Review, "review", "", "")
	flags.StringVar(&target, name, "", "")
	usage := func() int {
		fmt.Fprintf(stderr, "usage: campusosctl instance %s --snapshot DIR --sha256 MANIFEST_SHA256 --review REVIEW_SHA256 --%s TARGET_EPOCH\n", args[0], name)
		return 2
	}
	if err := flags.Parse(args[1:]); err != nil || flags.NArg() != 0 || p.Path == "" || len(p.Review) != 64 || len(p.Manifest) != 64 {
		return usage()
	}
	id, err := uuid.Parse(target)
	if err != nil || id == uuid.Nil || id.String() != target {
		return usage()
	}
	p.Epoch = id
	cfg, err := config.Load()
	if err != nil {
		return operationError(stderr, err)
	}
	// Never fall back to the runtime URL or infer a source volume. Source
	// credentials are operator inputs and do not enter the process arguments.
	source := config.Config{
		DatabaseURL: os.Getenv("CAMPUSOS_HANDOFF_SOURCE_URL"),
		DataDir:     os.Getenv("CAMPUSOS_HANDOFF_SOURCE_DATA_DIR"),
		HTTPAddr:    "127.0.0.1:0", MaxConnections: 1, StartTimeout: cfg.StartTimeout, ShutdownTimeout: cfg.ShutdownTimeout, ProbeTimeout: cfg.ProbeTimeout,
	}
	if err := source.Validate(); err != nil {
		return operationError(stderr, restore.ErrSource)
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	result, err := action(ctx, source, cfg, p, maintenance.InspectSnapshot)
	if err != nil {
		return operationError(stderr, err)
	}
	if err = json.NewEncoder(stdout).Encode(result); err != nil {
		return operationError(stderr, err)
	}
	return 0
}
