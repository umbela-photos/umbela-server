package cmd

import (
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"umbela-server/internal/core"
	"umbela-server/internal/crypto"

	"github.com/mdp/qrterminal/v3"
	"github.com/spf13/cobra"
	"golang.org/x/term"
)

const (
	altScreenOn  = "\033[?1049h"
	altScreenOff = "\033[?1049l"
	clearScreen  = "\033[2J\033[3J\033[H"
	keyCtrlC     = 0x03
	keyIgnore    = 0xFF // secuencia de escape (flechas, Esc, F1...) o varias teclas a la vez
)

var pairCmd = &cobra.Command{
	Use:   "pair",
	Short: "Generate a QR code to pair your mobile app",
	Args:  cobra.ExactArgs(0),
	RunE:  RequireAuth(Pair),
}

func Pair(cmd *cobra.Command, args []string) error {
	ctx := cmd.Context()
	userSecrets, err := GetContextSecrets(ctx)
	if err != nil {
		return err
	}
	defer func() {
		crypto.CleanBytes(userSecrets.KEK)
	}()

	pairing, err := core.NewPairing(userSecrets.VaultPath, userSecrets.KEK, userSecrets.Salt)
	if err != nil {
		return err
	}
	defer pairing.Close()

	if !term.IsTerminal(int(os.Stdin.Fd())) {
		return errors.New("pair needs an interactive terminal")
	}

	// Pantalla alterna: el QR (con la clave privada) nunca entra al scrollback.
	fmt.Print(altScreenOn)

	save := false
	for {
		fmt.Print(clearScreen)
		fmt.Println("Scan this code in your Umbela App:")
		fmt.Println("--------------------------------------------------")
		qrterminal.Generate(pairing.URI, qrterminal.L, os.Stdout)
		fmt.Println("--------------------------------------------------")
		fmt.Printf("URI raw: %s\n\n", pairing.URI)
		fmt.Println("Press ENTER once the app has scanned it to authorize this device.")
		fmt.Println("Press q or Ctrl+C to cancel; nothing will be saved.")

		k, err := waitKey()
		if err != nil || k == keyCtrlC || k == 'q' || k == 'Q' {
			break // cancelado: no se guarda
		}
		if k != '\r' && k != '\n' {
			continue // solo Enter guarda
		}
		save = true
		break
	}

	// Borrar QR y URI de la pantalla y del scrollback.
	fmt.Print(clearScreen, altScreenOff)

	if !save {
		fmt.Println("Pairing cancelled. The device was NOT authorized.")
		return nil
	}

	name, err := readLine("Name for this phone (Enter for a random one): ")
	if err != nil {
		fmt.Println("\nPairing cancelled. The device was NOT authorized.")
		return nil
	}
	name, err = pairing.Authorize(strings.TrimSpace(name))
	if err != nil {
		return err
	}
	fmt.Printf("%s authorized. Restart the server for the change to take effect.\n", name)
	return nil
}

// readLine reads a line from the terminal. Ctrl+C returns io.EOF.
func readLine(prompt string) (string, error) {
	fd := int(os.Stdin.Fd())
	old, err := term.MakeRaw(fd)
	if err != nil {
		return "", err
	}
	defer term.Restore(fd, old)

	rw := struct {
		io.Reader
		io.Writer
	}{os.Stdin, os.Stdout}
	return term.NewTerminal(rw, prompt).ReadLine()
}

func waitKey() (byte, error) {
	fd := int(os.Stdin.Fd())
	old, err := term.MakeRaw(fd)
	if err != nil {
		return 0, err
	}
	defer term.Restore(fd, old)

	buf := make([]byte, 32)
	n, err := os.Stdin.Read(buf)
	if err != nil {
		return 0, err
	}
	if buf[0] == 0x1b || n > 1 {
		return keyIgnore, nil
	}
	return buf[0], nil
}

func init() {
	rootCmd.AddCommand(pairCmd)
}