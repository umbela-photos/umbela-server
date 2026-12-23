package cmd

import (
	"fmt"
	"os"
	"umbela-server/internal/core"
	"umbela-server/internal/crypto"

	"github.com/spf13/cobra"
)

var freshStartCmd = &cobra.Command{
	Use:   "fresh-start",
	Short: "To rotate and create new TOR credentials",
	Args:  cobra.ExactArgs(0),
	RunE:  RequireAuth(FreshCredentials),
}

func FreshCredentials(cmd *cobra.Command, args []string) error {
	userSecrets, err := GetContextSecrets(cmd.Context())
	if err != nil {
		return err
	}
	defer crypto.CleanBytes(userSecrets.KEK)

	startupErr, err := core.FreshStart(userSecrets.VaultPath, userSecrets.KEK)
	if startupErr != nil {
		fmt.Fprintf(os.Stderr, "warning: could not remove startup: %v\n", startupErr)
	}
	if err != nil {
		return err
	}

	fmt.Println("New server credentials created. Pair your devices again.")
	return nil
}

func init() {
	rootCmd.AddCommand(freshStartCmd)
}
