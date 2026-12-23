package cmd

import (
	"umbela-server/internal/core"
	"umbela-server/internal/crypto"

	"github.com/spf13/cobra"
)

var applyAICmd = &cobra.Command{
	Use:   "apply-ai",
	Short: "Run the AI models over the photos that are missing them",
	Args:  cobra.NoArgs,
	RunE:  RequireAuth(ApplyAI),
}

func ApplyAI(cmd *cobra.Command, args []string) error {
	ctx := cmd.Context()
	userSecrets, err := GetContextSecrets(ctx)
	if err != nil {
		return err
	}
	defer crypto.CleanBytes(userSecrets.KEK)

	return core.ApplyAI(ctx, userSecrets.VaultPath, userSecrets.KEK)
}

func init() {
	rootCmd.AddCommand(applyAICmd)
}
