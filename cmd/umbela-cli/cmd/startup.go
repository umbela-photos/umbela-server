package cmd

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"umbela-server/internal/autostart"
	"umbela-server/internal/core"
	"umbela-server/internal/crypto"
	"umbela-server/internal/daemon"

	"github.com/spf13/cobra"
)

// bootFolder is only set when the operating system runs the startup program.
var bootFolder string

var startupCmd = &cobra.Command{
	Use:   "startup",
	Short: "Start your photos server every time you log in",
	Args:  cobra.ExactArgs(0),
	RunE: func(cmd *cobra.Command, args []string) error {
		if bootFolder != "" {
			cmd.SilenceUsage = true
			return bootServer(cmd.Context(), bootFolder)
		}
		return RequireAuth(EnableStartup)(cmd, args)
	},
}

// EnableStartup generates a new server key, saves it in the keyring, registers the
// startup program and runs it now. The server must not be running; stop removes the startup.
func EnableStartup(cmd *cobra.Command, args []string) error {
	secrets, err := GetContextSecrets(cmd.Context())
	if err != nil {
		return err
	}
	defer crypto.CleanBytes(secrets.KEK)

	if pid, ok := daemon.Running(secrets.VaultPath); ok {
		return fmt.Errorf("server is already running (pid %d), stop it first", pid)
	}

	boot, rotateErr, err := core.PrepareStart(secrets.VaultPath, secrets.KEK)
	if rotateErr != nil {
		fmt.Fprintf(os.Stderr, "warning: could not rotate server key: %v\n", rotateErr)
	}
	if err != nil {
		return err
	}
	defer crypto.CleanBytes(boot)

	if err := autostart.Enable(secrets.VaultPath, boot); err != nil {
		return err
	}
	fmt.Println("Startup enabled: the server will start every time you log in")

	return bootServer(cmd.Context(), secrets.VaultPath)
}

// bootServer is the startup program: it reads the key from the keyring and launches the
// background server, the same way start does.
func bootServer(ctx context.Context, vaultPath string) error {
	ctx, stop := signal.NotifyContext(ctx, os.Interrupt, syscall.SIGTERM)
	defer stop()

	started, err := core.BootServer(ctx, vaultPath)
	return reportLaunch(started, err)
}

// launchServer starts the background server with what core packed and waits
// until the onion service is running.
func launchServer(ctx context.Context, vaultPath string, boot []byte) error {
	ctx, stop := signal.NotifyContext(ctx, os.Interrupt, syscall.SIGTERM)
	defer stop()
	ctx, cancel := context.WithTimeout(ctx, core.BootTimeout)
	defer cancel()

	err := core.Launch(ctx, vaultPath, boot)
	return reportLaunch(err == nil, err)
}

func reportLaunch(started bool, err error) error {
	if errors.Is(err, context.Canceled) {
		return fmt.Errorf("startup cancelled")
	}
	if started {
		fmt.Println("Onion service running in the background")
	}
	return err
}

func init() {
	startupCmd.Flags().StringVar(&bootFolder, "boot", "", "internal: run the startup program of this user folder")
	startupCmd.Flags().MarkHidden("boot")
	rootCmd.AddCommand(startupCmd)
}
