// umbela-desktop is umbela-cli with a window.
package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"umbela-server/cmd/umbela-desktop/ui"
	"umbela-server/internal/core"
	"umbela-server/internal/daemon"
)

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "Error:", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	// The background server and the startup program run this same executable,
	// with the arguments of umbela-cli and without a window.
	switch {
	case len(args) == 2 && args[0] == "start" && args[1] == "--daemon":
		return core.RunDaemon(context.Background())
	case len(args) == 3 && args[0] == "startup" && args[1] == "--boot":
		ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
		defer stop()
		_, err := core.BootServer(ctx, args[2])
		return err
	}

	// The window holds the KEK while signed in: keep its memory private.
	daemon.Init()
	ui.Run()
	return nil
}
