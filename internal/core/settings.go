package core

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strconv"

	"umbela-server/internal/autostart"
	"umbela-server/internal/config"
	"umbela-server/internal/crypto"
	"umbela-server/internal/daemon"
	"umbela-server/internal/tor"
)

// Settings is the configuration of the server of a user.
type Settings struct {
	*config.ServerConfig
	serverKeyCfg *config.ServerKeyConfig
}

func LoadSettings(vaultPath string, KEK []byte) (*Settings, error) {
	serverKeyCfg, err := config.LoadServerKeyConfig(vaultPath, KEK)
	if err != nil {
		return nil, fmt.Errorf("reading server key configuration: %w", err)
	}

	serverCfg, err := config.LoadServerConfig(serverKeyCfg.ServerPath, serverKeyCfg.SK, serverKeyCfg.PreSK)
	if err != nil {
		crypto.CleanBytes(serverKeyCfg.SK, serverKeyCfg.PreSK)
		return nil, fmt.Errorf("reading server configuration: %w", err)
	}
	return &Settings{ServerConfig: serverCfg, serverKeyCfg: serverKeyCfg}, nil
}

// Set changes one of one-hop, files-dir or api-port and saves it. The server
// has to be stopped.
func (s *Settings) Set(key, value string) error {
	var err error
	switch key {
	case "one-hop":
		if s.OneHopTor, err = strconv.ParseBool(value); err != nil {
			return fmt.Errorf("one-hop has to be true or false")
		}
	case "api-port":
		if s.APIPort, err = strconv.Atoi(value); err != nil || s.APIPort < 1 || s.APIPort > 65535 {
			return fmt.Errorf("api-port has to be a number between 1 and 65535")
		}
	case "files-dir":
		if value == "" {
			return fmt.Errorf("files-dir cannot be empty")
		}
		dir, err := filepath.Abs(value)
		if err != nil {
			return fmt.Errorf("converting to absolute path: %w", err)
		}
		if err := os.MkdirAll(dir, 0700); err != nil {
			return fmt.Errorf("creating files dir: %w", err)
		}
		old := append(s.OldFilesDirs, s.FilesDir)
		s.OldFilesDirs = slices.DeleteFunc(old, func(d string) bool { return d == dir })
		s.FilesDir = dir
	default:
		return fmt.Errorf("unknown key %q: use one-hop, files-dir or api-port", key)
	}

	if err := s.Save(s.serverKeyCfg.SK); err != nil {
		return fmt.Errorf("saving server configuration: %w", err)
	}
	return nil
}

// Close wipes the server key.
func (s *Settings) Close() { crypto.CleanBytes(s.serverKeyCfg.SK, s.serverKeyCfg.PreSK) }

// FreshStart gives the server new credentials and forgets the phones.
// startupErr is only a warning.
func FreshStart(vaultPath string, KEK []byte) (startupErr, err error) {
	if pid, ok := daemon.Running(vaultPath); ok {
		return nil, fmt.Errorf("server is running (pid %d), stop it first", pid)
	}
	startupErr = autostart.Disable(vaultPath)

	serverKeyCfg, err := config.LoadServerKeyConfig(vaultPath, KEK)
	if err != nil {
		return startupErr, fmt.Errorf("reading server key configuration: %w", err)
	}
	defer func() { crypto.CleanBytes(serverKeyCfg.SK, serverKeyCfg.PreSK) }()

	newServerCfg, err := config.DefaultServerConfig(vaultPath)
	if err != nil {
		return startupErr, err
	}

	torController, err := tor.NewController(newServerCfg)
	if err != nil {
		return startupErr, err
	}
	defer torController.Stop()
	if _, err := torController.CreateOrRecoverKey(); err != nil {
		return startupErr, err
	}

	return startupErr, newServerCfg.RotateSK(KEK, serverKeyCfg)
}
