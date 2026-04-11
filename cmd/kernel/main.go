package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	"stockbroker-agent/internal/kernel"
	"stockbroker-agent/internal/log"
)

func main() {
	// Parse command-line flags
	flags := parseFlags()

	// Load configuration from YAML
	cfg, err := kernel.LoadConfig(flags.ConfigPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to load config: %v\n", err)
		os.Exit(1)
	}

	// Initialize logger with config
	if err := log.Init(flags.LogLevel, cfg.Logging.Format, os.Stdout); err != nil {
		fmt.Fprintf(os.Stderr, "Failed to initialize logger: %v\n", err)
		os.Exit(1)
	}

	// Create base context with kernel component
	ctx := log.WithComponent(context.Background(), "kernel")

	// Log startup info
	log.Info(ctx, "Starting stockbroker-agent",
		"config", flags.ConfigPath,
		"log-level", flags.LogLevel,
		"port", flags.Port)

	// Log loaded config
	log.Info(ctx, "Loaded config",
		"db_path", cfg.Kernel.DBPath,
		"broker", cfg.Kernel.Broker,
		"http_port", cfg.Kernel.HTTPPort,
		"max_daily_drawdown_pct", cfg.Risk.MaxDailyDrawdownPct,
		"poll_interval_seconds", cfg.Eyes.PollIntervalSeconds)

	// Create Kernel
	k, err := kernel.NewKernel(cfg, "0.1.0-phase1")
	if err != nil {
		log.Error(ctx, "Failed to create kernel", "error", err)
		os.Exit(1)
	}

	// Create a context that can be cancelled on signal
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	// Set up signal handling
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		sig := <-sigChan
		log.Info(ctx, "Received signal", "signal", sig.String())
		cancel()
		k.Cancel()
	}()

	// Start kernel (blocks until context is canceled)
	if err := k.Start(ctx); err != nil {
		log.Error(ctx, "Kernel start error", "error", err)
	}

	// Shutdown with 5-second timeout
	log.Info(ctx, "Shutting down gracefully...")
	if err := k.Shutdown(5 * time.Second); err != nil {
		log.Error(ctx, "Shutdown error", "error", err)
	}

	log.Info(ctx, "Shutdown complete")
	os.Exit(0)
}
