package cmd

import (
	"fmt"
	"umbela-server/internal/core"
	"umbela-server/internal/crypto"
	"umbela-server/internal/daemon"

	"github.com/spf13/cobra"
)

var updateConfigCmd = &cobra.Command{
	Use:   "update-config [key value]",
	Short: "Show or change the settings of your server",
	Long: `Without arguments it shows the current values. The keys are:
  one-hop    true or false: faster connection, but the server's IP is not hidden
  files-dir  folder for new encrypted photos; the ones you have stay where they are
  api-port   local port of the server; if it is taken, the next free one is used`,
	Args: func(cmd *cobra.Command, args []string) error {
		if len(args) != 0 && len(args) != 2 {
			return fmt.Errorf("expected a key and a value, or nothing")
		}
		return nil
	},
	RunE: RequireAuth(UpdateConfig),
}

func UpdateConfig(cmd *cobra.Command, args []string) error {
	userSecrets, err := GetContextSecrets(cmd.Context())
	if err != nil {
		return err
	}
	defer crypto.CleanBytes(userSecrets.KEK)

	settings, err := core.LoadSettings(userSecrets.VaultPath, userSecrets.KEK)
	if err != nil {
		return err
	}
	defer settings.Close()

	if len(args) == 0 {
		fmt.Printf("one-hop    %t\nfiles-dir  %s\napi-port   %d\n", settings.OneHopTor, settings.FilesDir, settings.APIPort)
		for _, dir := range settings.OldFilesDirs {
			fmt.Printf("older photos are also read from %s\n", dir)
		}
		return nil
	}

	if pid, ok := daemon.Running(userSecrets.VaultPath); ok {
		return fmt.Errorf("server is running (pid %d), stop it first", pid)
	}

	if err := settings.Set(args[0], args[1]); err != nil {
		return err
	}
	fmt.Println("Saved")
	return nil
}

func init() {
	rootCmd.AddCommand(updateConfigCmd)
}
