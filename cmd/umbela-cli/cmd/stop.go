package cmd

import (
	"fmt"
	"os"
	"umbela-server/internal/autostart"
	"umbela-server/internal/core"
	"umbela-server/internal/crypto"
	"umbela-server/internal/daemon"

	"github.com/spf13/cobra"
)

var stopCmd = &cobra.Command{
	Use:   "stop",
	Short: "Stop your photos server running in the background",
	Args:  cobra.ExactArgs(0),
	RunE:  RequireAuth(StopServer),
}

// StopServer asks the background server of the user to shut down and waits until it is gone.
func StopServer(cmd *cobra.Command, args []string) error {
	secrets, err := GetContextSecrets(cmd.Context())
	if err != nil {
		return err
	}
	defer crypto.CleanBytes(secrets.KEK)

	if err := autostart.Disable(secrets.VaultPath); err != nil {
		fmt.Fprintf(os.Stderr, "warning: could not remove startup: %v\n", err)
	}

	pid, ok := daemon.Running(secrets.VaultPath)
	if !ok {
		return fmt.Errorf("server is not running")
	}

	if err := core.Terminate(secrets.VaultPath, pid); err != nil {
		return err
	}

	fmt.Println("Server stopped")
	return nil
}

func init() {
	rootCmd.AddCommand(stopCmd)
}
