package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/campusos/CampusOS/internal/app"
	"github.com/campusos/CampusOS/internal/platform/config"
)

func main() {
	if err := run(); err != nil {
		log.Printf("CampusOS stopped: %v", err)
		os.Exit(1)
	}
}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()
	instance, err := app.Start(ctx, cfg)
	if err != nil {
		return err
	}
	log.Printf("CampusOS listening on %s", instance.Addr())
	return instance.Wait()
}
