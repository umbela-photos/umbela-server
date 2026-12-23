package cmd

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"
	"umbela-server/internal/core"
	"umbela-server/internal/crypto"

	"github.com/briandowns/spinner"
	"github.com/spf13/cobra"
)

// daemonMode is only true when the program launches itself in the background.
var daemonMode bool

var startCmd = &cobra.Command{
	Use:   "start",
	Short: "Start your photos server in the background over Tor",
	Args:  cobra.ExactArgs(0),
	RunE: func(cmd *cobra.Command, args []string) error {
		if daemonMode {
			cmd.SilenceUsage = true // the parent prints our error, no usage text
			return core.RunDaemon(cmd.Context())
		}
		return RequireAuth(StartServer)(cmd, args)
	},
}

// StartServer launches the server in the background and waits until the onion service is running.
func StartServer(cmd *cobra.Command, args []string) error {
	secrets, err := GetContextSecrets(cmd.Context())
	if err != nil {
		return err
	}
	defer crypto.CleanBytes(secrets.KEK)

	boot, rotateErr, err := core.PrepareStart(secrets.VaultPath, secrets.KEK)
	if rotateErr != nil {
		fmt.Fprintf(os.Stderr, "warning: could not rotate server key: %v\n", rotateErr)
	}
	if err != nil {
		return err
	}
	defer crypto.CleanBytes(boot)

	ctx, stop := signal.NotifyContext(cmd.Context(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	s := spinner.New(spinner.CharSets[43], 100*time.Millisecond)
	s.Color("magenta")
	s.Suffix = " Connecting to the Tor Network..."
	s.Start()
	defer s.Stop()
	defer context.AfterFunc(ctx, func() { s.Suffix = " Cancelling..." })()

	if err := core.Launch(ctx, secrets.VaultPath, boot); err != nil {
		s.Stop()
		if errors.Is(err, context.Canceled) {
			return fmt.Errorf("start cancelled")
		}
		return err
	}
	s.Stop()
	fmt.Println("Onion service running in the background")
	return nil
}

func init() {
	startCmd.Flags().BoolVar(&daemonMode, "daemon", false, "internal: run as the background process")
	startCmd.Flags().MarkHidden("daemon")
	rootCmd.AddCommand(startCmd)
}
