package cmd

import (
	"bufio"
	"fmt"
	"os"
	"strings"
	"umbela-server/internal/config"
	"umbela-server/internal/core"
	"umbela-server/internal/crypto"

	"github.com/spf13/cobra"
)

var createCmd = &cobra.Command{
	Use:   "create",
	Short: "Create your own profile to start Umbela",
	Args:  cobra.ExactArgs(0),
	RunE:  CreateProfile,
}

func CreateProfile(cmd *cobra.Command, args []string) error {
	// Authentication
	reader := bufio.NewReader(os.Stdin)

	fmt.Print("Insert username: ")
	text, _ := reader.ReadString('\n')
	username := strings.TrimSpace(text)
	fmt.Print("\033[1A\033[2K\r")

	passwordBytes, err := ReadPasswordClean("Create a password:")
	if err != nil {
		return fmt.Errorf("Couldn't read password")
	}

	confirmPasswordBytes, err := ReadPasswordClean("Confirm password: ")
	if err != nil {
		return fmt.Errorf("Couldn't read the confirmation")
	}

	if string(passwordBytes) != string(confirmPasswordBytes) {
		return fmt.Errorf("Passwords didn't match")
	}

	salt, err := config.GetSalt()
	if err != nil {
		return err
	}

	KEK := crypto.DeriveKEK(username, passwordBytes, salt)
	defer crypto.CleanBytes(passwordBytes, confirmPasswordBytes, KEK, salt)

	if err := core.CreateProfile(KEK); err != nil {
		return err
	}

	if err := showRecoveryKey(KEK); err != nil {
		return err
	}

	fmt.Println("User saved correctly")
	return nil
}

func init() {
	rootCmd.AddCommand(createCmd)
}
