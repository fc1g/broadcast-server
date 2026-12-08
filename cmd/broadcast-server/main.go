package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/fc1g/broadcast-server/internal/config"
	"github.com/fc1g/broadcast-server/internal/server"
)

const (
	cmdStart   = "start"
	cmdConnect = "connect"
)

var errUsage = errors.New("usage: broadcast-server <start|connect>")

func main() {
	if err := run(os.Args[1:]); err != nil {
		if errors.Is(err, errUsage) {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(2)
		}
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	if len(args) != 1 {
		return errUsage
	}

	if args[0] != cmdStart && args[0] != cmdConnect {
		return errUsage
	}

	cfg, err := config.Load()
	if err != nil {
		return err
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	switch args[0] {
	case cmdStart:
		if err := server.Run(ctx, cfg); err != nil {
			return fmt.Errorf("start server: %w", err)
		}
		log.Println("Server stopped")
	case cmdConnect:
		fmt.Println(cmdConnect)
	}

	return nil
}
