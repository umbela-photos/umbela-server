package core

import (
	"context"
	"crypto/ed25519"
	"fmt"
	"path/filepath"
	"strings"
	"uuid"

	"umbela-server/internal/config"
	"umbela-server/internal/crypto"
	"umbela-server/internal/daemon"
	"umbela-server/internal/tor"
	"umbela-server/internal/vault"
)

// CreateProfile makes a new vault for the KEK.
func CreateProfile(KEK []byte) error {
	// Check if there is already a user with that username and password combination
	_, err := vault.FindUser(KEK)
	if err == nil {
		return vault.ErrUserAlreadyExists
	}

	baseDir, err := config.UmbelaDir()
	if err != nil {
		return err
	}

	userPath := filepath.Join(baseDir, uuid.NewV4().String())

	serverKeyCfg, err := config.DefaultServerKeyConfig(userPath)
	if err != nil {
		return err
	}

	serverCfg, err := config.DefaultServerConfig(userPath)
	if err != nil {
		return err
	}
	serverCfg.Path = serverKeyCfg.ServerPath
	serverCfg.LoginKey = crypto.LoginKey(KEK).Public().(ed25519.PublicKey)

	torController, err := tor.NewController(serverCfg)
	if err != nil {
		return err
	}
	_, err = torController.CreateOrRecoverKey()
	if err != nil {
		return err
	}

	// The database, empty until the first photo.
	userVault := vault.NewVault(serverCfg.DBPath, serverCfg.FilesDir)
	if err := userVault.SetUp(); err != nil {
		return err
	}
	if err := userVault.ShutDown(); err != nil {
		return err
	}

	err = serverKeyCfg.Save(KEK)
	if err != nil {
		return err
	}

	return serverCfg.Save(serverKeyCfg.SK)
}

// ParseRecoveryKey reads the KEK written down when the password was chosen.
func ParseRecoveryKey(text []byte) ([]byte, error) {
	KEK, err := crypto.DecodeBase58(strings.Join(strings.Fields(string(text)), ""))
	if err != nil || len(KEK) != 32 {
		return nil, fmt.Errorf("that is not a recovery key")
	}
	return KEK, nil
}

// NewKEK derives the KEK of new credentials, which no other user can have.
func NewKEK(username string, password, salt []byte) ([]byte, error) {
	KEK := crypto.DeriveKEK(username, password, salt)
	if _, err := vault.FindUser(KEK); err == nil {
		crypto.CleanBytes(KEK)
		return nil, vault.ErrUserAlreadyExists
	}
	return KEK, nil
}

// ChangeCredentials encrypts the vault with the KEK that choose returns, and
// gives it back. pending is the one chosen before when a change was cut short,
// and has to be returned to finish it.
func ChangeCredentials(ctx context.Context, vaultPath string, oldKEK []byte, choose func(pending []byte) ([]byte, error)) ([]byte, error) {
	// The lock of the server, so it cannot start in the middle.
	if err := daemon.Acquire(vaultPath); err != nil {
		return nil, err
	}
	defer daemon.Release(vaultPath)

	pending, err := vault.PendingKEK(vaultPath, oldKEK)
	if err != nil {
		return nil, err
	}
	newKEK, err := choose(pending)
	if err != nil {
		return nil, err
	}

	if err := vault.ChangeKEK(ctx, vaultPath, oldKEK, newKEK); err != nil {
		crypto.CleanBytes(newKEK)
		return nil, err
	}
	return newKEK, nil
}
