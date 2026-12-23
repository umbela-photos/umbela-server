package cmd

import (
	"fmt"
	"path/filepath"
	"umbela-server/internal/core"
	"umbela-server/internal/crypto"

	"github.com/spf13/cobra"
)

var takeoutCmd = &cobra.Command{
	Use:   "takeout <folder>",
	Short: "Export your original photos, decrypted, with their metadata",
	Args:  cobra.ExactArgs(1),
	RunE:  RequireAuth(Takeout),
}

func Takeout(cmd *cobra.Command, args []string) error {
	ctx := cmd.Context()
	userSecrets, err := GetContextSecrets(ctx)
	if err != nil {
		return err
	}
	defer crypto.CleanBytes(userSecrets.KEK)

	outDir, err := filepath.Abs(args[0])
	if err != nil {
		return fmt.Errorf("converting to absolute path: %w", err)
	}

	return core.Takeout(ctx, userSecrets.VaultPath, userSecrets.KEK, outDir)
}

func init() {
	rootCmd.AddCommand(takeoutCmd)
}
