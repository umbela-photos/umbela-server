// Package core has what umbela-cli and umbela-desktop share.
package core

import (
	"errors"
	"umbela-server/internal/config"
	"umbela-server/internal/crypto"
	"umbela-server/internal/vault"
)

// ErrChangePending is returned while a password change is not finished.
var ErrChangePending = errors.New("a password change was left halfway, run umbela-cli change-password to finish it")

// Login derives the KEK and looks for the user it opens.
func Login(username string, password []byte) (KEK []byte, userFolder string, salt []byte, err error) {
	salt, err = config.GetSalt()
	if err != nil {
		return nil, "", nil, err
	}

	KEK = crypto.DeriveKEK(username, password, salt)

	userFolder, err = vault.FindUser(KEK)
	if err != nil {
		crypto.CleanBytes(KEK)
		return nil, "", nil, err
	}
	return KEK, userFolder, salt, nil
}

// CheckPending returns ErrChangePending when a password change was cut short.
func CheckPending(userFolder string, KEK []byte) error {
	pending, err := vault.PendingKEK(userFolder, KEK)
	if err != nil {
		return err
	}
	if pending != nil {
		crypto.CleanBytes(pending)
		return ErrChangePending
	}
	return nil
}
