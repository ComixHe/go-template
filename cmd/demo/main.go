// Package main is the entry point for the demo application.
package main

import (
	"context"
	"flag"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/ComixHe/go-template/internal/metadata"
)

func main() {
	showVersion := flag.Bool("version", false, "print version information and exit")
	flag.Parse()

	if *showVersion {
		fmt.Println(metadata.String())
		return
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	run(ctx)
}

// run starts the application and blocks until ctx is canceled.
// Cleanup registered with defer runs before returning.
func run(ctx context.Context) {
	slog.Info("starting",
		"app", metadata.AppName,
		"version", metadata.Version,
		"commit", metadata.Commit,
	)

	<-ctx.Done()

	slog.Info("shutting down", "reason", context.Cause(ctx))
}
