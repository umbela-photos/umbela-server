package core

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"umbela-server/internal/api/server"
	"umbela-server/internal/autostart"
	"umbela-server/internal/config"
	"umbela-server/internal/crypto"
	"umbela-server/internal/daemon"
	"umbela-server/internal/tor"
	"umbela-server/internal/vault"
)

// readyMarker is the line server.Run prints once the onion service is up.
const readyMarker = "Tor service listening on:"

// BootTimeout is how long the startup program waits for the onion service.
const BootTimeout = 5 * time.Minute

// PrepareStart makes a new server key and packs what the background server
// needs. It wipes the KEK. rotateErr is only a warning.
func PrepareStart(vaultPath string, KEK []byte) (boot []byte, rotateErr, err error) {
	if pid, ok := daemon.Running(vaultPath); ok {
		return nil, nil, fmt.Errorf("server is already running (pid %d)", pid)
	}

	serverKeyCfg, err := config.LoadServerKeyConfig(vaultPath, KEK)
	if err != nil {
		return nil, nil, fmt.Errorf("reading server key configuration: %w", err)
	}
	// Not a plain defer: the rotation changes the keys.
	defer func() { crypto.CleanBytes(serverKeyCfg.SK, serverKeyCfg.PreSK) }()

	serverCfg, err := config.LoadServerConfig(serverKeyCfg.ServerPath, serverKeyCfg.SK, serverKeyCfg.PreSK)
	if err != nil {
		return nil, nil, fmt.Errorf("reading server configuration: %w", err)
	}
	rotateErr = serverCfg.RotateSK(KEK, serverKeyCfg)
	crypto.CleanBytes(KEK)

	return encodeBoot(serverKeyCfg.SK, serverKeyCfg.PreSK, serverCfg.Path), rotateErr, nil
}

// Launch starts the background server with what PrepareStart packed and waits
// until the onion service is running. Cancelling ctx stops it.
func Launch(ctx context.Context, vaultPath string, boot []byte) error {
	child, err := daemon.Spawn(boot, "start", "--daemon")
	if err != nil {
		return err
	}

	var output []string
	for {
		select {
		case <-ctx.Done():
			child.Stop(vaultPath)
			if errors.Is(ctx.Err(), context.DeadlineExceeded) {
				return fmt.Errorf("server did not start in %s:\n%s", BootTimeout, strings.Join(output, "\n"))
			}
			return ctx.Err()
		case line, open := <-child.Lines:
			if !open { // the child died before the onion service was up
				return fmt.Errorf("server stopped while starting:\n%s", strings.Join(output, "\n"))
			}
			output = append(output, line)
			if strings.Contains(line, readyMarker) {
				return nil
			}
		}
	}
}

// BootServer is the startup program: it reads the key from the keyring and
// launches the background server. started is false if it was already running.
func BootServer(ctx context.Context, vaultPath string) (started bool, err error) {
	if _, ok := daemon.Running(vaultPath); ok {
		return false, nil
	}

	boot, err := autostart.Secret(vaultPath)
	if err != nil {
		return false, fmt.Errorf("reading startup key (run umbela-cli startup again): %w", err)
	}
	defer crypto.CleanBytes(boot)

	ctx, cancel := context.WithTimeout(ctx, BootTimeout)
	defer cancel()
	if err := Launch(ctx, vaultPath, boot); err != nil {
		return false, err
	}
	return true, nil
}

// Terminate stops the background server and waits until it is gone.
func Terminate(vaultPath string, pid int) error {
	if err := daemon.Terminate(vaultPath, pid); err != nil {
		return fmt.Errorf("stopping server: %w", err)
	}

	// The server closes the database and Tor before it exits, so give it time.
	if !daemon.WaitStopped(vaultPath, 20*time.Second) {
		return fmt.Errorf("server did not stop after 20 seconds (pid %d)", pid)
	}
	return nil
}

// encodeBoot packs what the background server needs: len(SK) SK len(PreSK) PreSK and
// the path of server.bin.
func encodeBoot(sk, preSK []byte, serverPath string) []byte {
	boot := []byte{byte(len(sk))}
	boot = append(boot, sk...)
	boot = append(boot, byte(len(preSK)))
	boot = append(boot, preSK...)
	return append(boot, serverPath...)
}

// decodeBoot is the inverse of encodeBoot. It copies the keys, so boot can be wiped afterwards.
func decodeBoot(boot []byte) (sk, preSK []byte, serverPath string, err error) {
	take := func() ([]byte, bool) {
		if len(boot) == 0 || len(boot) < 1+int(boot[0]) {
			return nil, false
		}
		n := int(boot[0])
		part := append([]byte(nil), boot[1:1+n]...)
		boot = boot[1+n:]
		return part, true
	}
	var ok1, ok2 bool
	sk, ok1 = take()
	preSK, ok2 = take()
	if !ok1 || !ok2 || len(boot) == 0 {
		crypto.CleanBytes(sk, preSK)
		return nil, nil, "", fmt.Errorf("malformed data from parent")
	}
	return sk, preSK, string(boot), nil
}

// RunDaemon is the background process: it reads the server key from stdin and runs the server until it is stopped.
func RunDaemon(ctx context.Context) error {
	daemon.Init()

	boot, err := io.ReadAll(os.Stdin)
	if err != nil || len(boot) == 0 {
		return fmt.Errorf("reading key from parent: %v", err)
	}
	sk, preSK, serverPath, err := decodeBoot(boot)
	crypto.CleanBytes(boot)
	if err != nil {
		return err
	}
	defer crypto.CleanBytes(sk, preSK)

	serverCfg, err := config.LoadServerConfig(serverPath, sk, preSK)
	if err != nil {
		return fmt.Errorf("reading config file: %w", err)
	}
	vaultPath := serverCfg.DataDir

	if err := daemon.Acquire(vaultPath); err != nil {
		return err
	}
	defer daemon.Release(vaultPath)
	if vault.Rekeying(vaultPath) {
		return ErrChangePending
	}

	ctx, cancel := signal.NotifyContext(ctx, os.Interrupt, syscall.SIGTERM)
	defer cancel()
	go daemon.WatchStop(vaultPath, ctx.Done(), cancel)

	// A rotation left half done keeps the old key: the panic button looks for this one.
	if err := serverCfg.Save(sk); err != nil {
		return fmt.Errorf("saving config file: %w", err)
	}

	torController, err := tor.NewController(serverCfg)
	if err != nil {
		return fmt.Errorf("creating new tor controller: %w", err)
	}

	return server.Run(ctx, serverCfg, sk, torController)
}
