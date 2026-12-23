package cmd

import (
	"fmt"
	"strconv"
	"strings"
	"umbela-server/internal/core"
	"umbela-server/internal/crypto"
	"umbela-server/internal/daemon"

	"github.com/spf13/cobra"
)

var removePhoneCmd = &cobra.Command{
	Use:   "remove-phone",
	Short: "Remove a paired phone, so it cannot reach your server anymore",
	Args:  cobra.ExactArgs(0),
	RunE:  RequireAuth(RemovePhone),
}

func RemovePhone(cmd *cobra.Command, args []string) error {
	secrets, err := GetContextSecrets(cmd.Context())
	if err != nil {
		return err
	}
	defer crypto.CleanBytes(secrets.KEK)

	paired, err := core.LoadPhones(secrets.VaultPath, secrets.KEK)
	if err != nil {
		return err
	}
	defer paired.Close()

	phones := paired.Names()
	if len(phones) == 0 {
		fmt.Println("You have no paired phones")
		return nil
	}
	for i, name := range phones {
		fmt.Printf("%d. %s\n", i+1, name)
	}

	text, err := readLine("\nWhich one do you want to remove? ")
	if err != nil {
		fmt.Println("\nCancelled. Nothing was removed.")
		return nil
	}
	n, err := strconv.Atoi(strings.TrimSpace(text))
	if err != nil || n < 1 || n > len(phones) {
		return fmt.Errorf("type a number between 1 and %d", len(phones))
	}
	name := phones[n-1]

	fmt.Printf("Remove %s? Press ENTER to confirm or Ctrl+C to cancel.\n", name)
	for {
		k, err := waitKey()
		if err != nil || k == keyCtrlC {
			fmt.Println("Cancelled. Nothing was removed.")
			return nil
		}
		if k == '\r' || k == '\n' {
			break
		}
	}

	if err := paired.Remove(n - 1); err != nil {
		return err
	}
	fmt.Printf("%s removed\n", name)

	// Tor reads the phones when the server starts.
	pid, ok := daemon.Running(secrets.VaultPath)
	if !ok {
		return nil
	}
	fmt.Println("Restarting your server...")
	if err := paired.StopServer(pid); err != nil {
		return err
	}

	// Not through start: it makes a new SK, and startup has this one in the keyring.
	boot := paired.Boot()
	if boot == nil {
		fmt.Println("That was your last phone, so the server is stopped. Pair another one and run umbela-cli start.")
		return nil
	}
	defer crypto.CleanBytes(boot)
	return launchServer(cmd.Context(), secrets.VaultPath, boot)
}

func init() {
	rootCmd.AddCommand(removePhoneCmd)
}
