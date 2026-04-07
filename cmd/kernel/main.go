package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"syscall"
)

func main() {
	// Parse command-line flags
	flags := parseFlags()

	// Print startup info
	fmt.Printf("Starting stockbroker-agent\n")
	fmt.Printf("  config: %s\n", flags.ConfigPath)
	fmt.Printf("  log-level: %s\n", flags.LogLevel)
	fmt.Printf("  port: %d\n", flags.Port)

	// Create a context that can be cancelled on signal
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Set up signal handling
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		sig := <-sigChan
		fmt.Printf("\nReceived signal: %v\n", sig)
		cancel()
	}()

	// Main loop (placeholder for now)
	fmt.Println("Kernel running... press Ctrl-C to shutdown")
	<-ctx.Done()

	fmt.Println("Shutting down gracefully...")
	fmt.Println("Shutdown complete")
	os.Exit(0)
}
