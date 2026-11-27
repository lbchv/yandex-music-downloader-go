package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"

	"github.com/llistochek/yandex-music-downloader/internal/cli"
)

// version is set at build time via -ldflags "-X main.version=...".
var version = "dev"

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	_ = version
	os.Exit(cli.Run(ctx, os.Args[1:], os.Stdout, os.Stderr))
}
