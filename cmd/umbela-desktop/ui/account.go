package ui

import (
	"bytes"
	"context"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/widget"

	"umbela-server/internal/core"
	"umbela-server/internal/crypto"
)

func (u *ui) accountSection() []fyne.CanvasObject {
	user, pass, confirm := newCredentials()
	user.SetPlaceHolder("New username")
	pass.SetPlaceHolder("New password")

	var button *widget.Button
	var message *widget.Label
	button, message = form("Change", func() {
		if pass.Text != confirm.Text {
			show(message, errMismatch)
			return
		}
		message.Hide()
		username, secret := strings.TrimSpace(user.Text), []byte(pass.Text)
		u.whenStopped(func() { u.changePassword(username, secret) })
	}, user, pass, confirm)

	return []fyne.CanvasObject{
		card(20,
			heading("Change username and password", 16),
			wrapped("Your library is encrypted again, and you get a new recovery key. It can take a while. Your phones will ask for the new password."),
			user, pass, confirm, message, buttons(button),
		),
	}
}

func (u *ui) changePassword(username string, secret []byte) {
	folder, salt, KEK := u.vault, bytes.Clone(u.salt), u.key()
	var newKEK []byte
	u.job("Changing your password", false, func(ctx context.Context) (err error) {
		defer crypto.CleanBytes(KEK, secret)
		newKEK, err = core.ChangeCredentials(ctx, folder, KEK, chooseKEK(ctx, username, secret, salt))
		return err
	}, func(err error) {
		if err == nil {
			u.jobDialog.Hide()
			u.showRecoveryKey(newKEK, func() { u.signIn(newKEK, salt, folder) })
			return
		}
		// Cut short: signing in again offers to finish it.
		if pending := core.CheckPending(folder, u.kek); pending != nil {
			u.forget()
			u.showLogin()
			u.showError(err)
		}
	})
}
