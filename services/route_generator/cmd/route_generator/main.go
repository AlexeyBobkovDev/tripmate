package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	core_config "github.com/AlexeyBobkovDev/tripmate/services/route_generator/config"
	core_app "github.com/AlexeyBobkovDev/tripmate/services/route_generator/internal/core/app"
)

// main runs the service and exits non-zero on failure.
func main() {
	if err := run(); err != nil {
		log.Printf("application failed: %v", err)
		os.Exit(1)
	}
}

// run loads the app config, sets time.Local, and runs the application until
// SIGINT or SIGTERM.
func run() error {
	cfg := core_config.NewAppConfigMust()
	time.Local = cfg.TimeZone

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	// Unregister the signal handler once shutdown has started so a second
	// signal terminates the process immediately instead of being swallowed.
	context.AfterFunc(ctx, stop)

	app, err := core_app.NewApplication(ctx)
	if err != nil {
		return fmt.Errorf("initialize the application: %w", err)
	}
	defer func() {
		if closeErr := app.Close(); closeErr != nil {
			log.Printf("failed to close the application: %v", closeErr)
		}
	}()

	return app.Run(ctx)
}
