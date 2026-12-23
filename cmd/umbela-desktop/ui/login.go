package ui

import (
	"context"
	"errors"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/widget"

	"umbela-server/internal/config"
	"umbela-server/internal/core"
	"umbela-server/internal/core/progress"
	"umbela-server/internal/crypto"
	"umbela-server/internal/daemon"
	"umbela-server/internal/vault"
)

// purpleScreen is the frame of the app's login, with a card in the middle.
func (u *ui) purpleScreen(title string, content ...fyne.CanvasObject) {
	welcome := text("Welcome to Umbela", 26, colorWhite, true)
	subtitle := text("Your sovereign, private photo library", 13, colorLavender, false)

	body := append([]fyne.CanvasObject{heading(title, 20)}, content...)
	box := container.NewStack(
		container.NewGridWrap(fyne.NewSize(440, 1)),
		card(32, body...),
	)
	column := container.NewVBox(
		container.NewCenter(logoCircle(124, 4, true)),
		container.NewCenter(welcome),
		container.NewCenter(subtitle),
		container.New(layout.NewCustomPaddedLayout(14, 0, 0, 0), box),
	)
	u.win.SetContent(container.NewStack(loginBackground(), container.NewVScroll(
		container.NewCenter(container.New(layout.NewCustomPaddedLayout(24, 24, 24, 24), column)),
	)))
}

// form keeps the button off until every field is filled, and submits on Enter.
func form(label string, submit func(), fields ...*widget.Entry) (*widget.Button, *widget.Label) {
	message := wrapped("")
	message.Importance = widget.DangerImportance
	message.Hide()
	button := primaryButton(label, submit)
	check := func(string) {
		for _, f := range fields {
			if f.Text == "" {
				button.Disable()
				return
			}
		}
		button.Enable()
	}
	for _, f := range fields {
		f.OnChanged = check
		f.OnSubmitted = func(string) {
			if !button.Disabled() {
				submit()
			}
		}
	}
	check("")
	return button, message
}

func entry(placeholder string) *widget.Entry {
	e := widget.NewEntry()
	e.SetPlaceHolder(placeholder)
	return e
}

func password(placeholder string) *widget.Entry {
	e := widget.NewPasswordEntry()
	e.SetPlaceHolder(placeholder)
	return e
}

func show(message *widget.Label, err error) {
	message.SetText(describe(err).Error())
	message.Show()
}

func link(label string, tapped func()) fyne.CanvasObject {
	l := widget.NewHyperlink(label, nil)
	l.OnTapped = tapped
	return container.NewCenter(l)
}

var errMismatch = errors.New("Passwords didn't match")

func (u *ui) showLogin() {
	user, pass := entry("Username"), password("Password")
	var button *widget.Button
	var message *widget.Label
	button, message = form("Sign in", func() {
		// The CLI trims the username too: it is part of the key.
		username, secret := strings.TrimSpace(user.Text), []byte(pass.Text)
		button.Disable()
		message.Hide()

		var KEK, salt []byte
		var folder string
		u.background(func() (err error) {
			defer crypto.CleanBytes(secret)
			KEK, folder, salt, err = core.Login(username, secret)
			if err != nil {
				return err
			}
			return core.CheckPending(folder, KEK)
		}, func(err error) {
			button.Enable()
			switch {
			case errors.Is(err, core.ErrChangePending):
				u.finishChange(KEK, salt, folder)
			case err != nil:
				crypto.CleanBytes(KEK)
				show(message, err)
			default:
				u.signIn(KEK, salt, folder)
			}
		})
	}, user, pass)

	u.purpleScreen("Sign in", user, pass, message, button,
		link("Forgot your password?", u.showRecover),
		widget.NewButton("Create account", u.showCreate),
	)
	u.win.Canvas().Focus(user)
}

// finishChange ends a password change that was cut short.
func (u *ui) finishChange(KEK, salt []byte, folder string) {
	dialog.ShowConfirm("Password change not finished",
		"A password change was left halfway. Finish it now, with the new credentials you chose then?",
		func(yes bool) {
			if !yes {
				crypto.CleanBytes(KEK)
				return
			}
			var newKEK []byte
			u.job("Finishing the password change", false, func(ctx context.Context) (err error) {
				defer crypto.CleanBytes(KEK)
				newKEK, err = core.ChangeCredentials(ctx, folder, KEK, func(pending []byte) ([]byte, error) {
					if pending == nil {
						return nil, errors.New("there is no password change to finish")
					}
					return pending, nil
				})
				return err
			}, func(err error) {
				if err != nil {
					return
				}
				u.jobDialog.Hide()
				u.showRecoveryKey(newKEK, func() { u.signIn(newKEK, salt, folder) })
			})
		}, u.win)
}

// showRecoveryKey shows the KEK in base58 until the user wrote it down.
func (u *ui) showRecoveryKey(KEK []byte, then func()) {
	key := widget.NewLabelWithStyle(crypto.EncodeBase58(KEK), fyne.TextAlignCenter, fyne.TextStyle{Monospace: true, Bold: true})
	key.Wrapping = fyne.TextWrapBreak
	key.Selectable = true

	done := primaryButton("Continue", then)
	done.Disable()
	written := widget.NewCheck("I wrote it down", func(checked bool) {
		if checked {
			done.Enable()
		} else {
			done.Disable()
		}
	})
	u.purpleScreen("Your recovery key",
		widget.NewLabel("Write down this key to recover your photos if you forget\nyour password. It is shown only now."),
		key, written, done)
}

// newCredentials are the three fields to choose a username and password.
func newCredentials() (user, pass, confirm *widget.Entry) {
	return entry("Username"), password("Password"), password("Confirm password")
}

func (u *ui) showCreate() {
	user, pass, confirm := newCredentials()
	var button *widget.Button
	var message *widget.Label
	button, message = form("Create account", func() {
		if pass.Text != confirm.Text {
			show(message, errMismatch)
			return
		}
		username, secret := strings.TrimSpace(user.Text), []byte(pass.Text)
		button.Disable()
		message.Hide()

		var KEK, salt []byte
		var folder string
		u.background(func() (err error) {
			defer crypto.CleanBytes(secret)
			salt, err = config.GetSalt()
			if err != nil {
				return err
			}
			KEK = crypto.DeriveKEK(username, secret, salt)
			if err := core.CreateProfile(KEK); err != nil {
				return err
			}
			folder, err = vault.FindUser(KEK)
			return err
		}, func(err error) {
			button.Enable()
			if err != nil {
				crypto.CleanBytes(KEK)
				show(message, err)
				return
			}
			u.showRecoveryKey(KEK, func() { u.signIn(KEK, salt, folder) })
		})
	}, user, pass, confirm)

	u.purpleScreen("Create account", user, pass, confirm, message, button, link("Back to sign in", u.showLogin))
	u.win.Canvas().Focus(user)
}

func (u *ui) showRecover() {
	recovery := password("Recovery key")
	user, pass, confirm := newCredentials()
	user.SetPlaceHolder("New username")
	pass.SetPlaceHolder("New password")

	var button *widget.Button
	var message *widget.Label
	button, message = form("Set new password", func() {
		if pass.Text != confirm.Text {
			show(message, errMismatch)
			return
		}
		KEK, err := core.ParseRecoveryKey([]byte(recovery.Text))
		if err != nil {
			show(message, err)
			return
		}
		folder, err := vault.FindUser(KEK)
		if err != nil {
			crypto.CleanBytes(KEK)
			show(message, errors.New("No library opens with that recovery key"))
			return
		}
		salt, err := config.GetSalt()
		if err != nil {
			crypto.CleanBytes(KEK)
			show(message, err)
			return
		}
		username, secret := strings.TrimSpace(user.Text), []byte(pass.Text)
		button.Disable()
		message.Hide()

		var newKEK []byte
		u.job("Setting the new password", false, func(ctx context.Context) (err error) {
			defer crypto.CleanBytes(KEK, secret)
			// Stopping asks for the password, which is what was forgotten.
			if pid, ok := daemon.Running(folder); ok {
				if err := core.Terminate(folder, pid); err != nil {
					return err
				}
			}
			newKEK, err = core.ChangeCredentials(ctx, folder, KEK, chooseKEK(ctx, username, secret, salt))
			return err
		}, func(err error) {
			button.Enable()
			if err != nil {
				return
			}
			u.jobDialog.Hide()
			u.showRecoveryKey(newKEK, func() { u.signIn(newKEK, salt, folder) })
		})
	}, recovery, user, pass, confirm)

	u.purpleScreen("Recover your library",
		widget.NewLabel("Enter the recovery key you wrote down and choose new\ncredentials. Your server will be stopped."),
		recovery, user, pass, confirm, message, button, link("Back to sign in", u.showLogin))
	u.win.Canvas().Focus(recovery)
}

// chooseKEK is the KEK of the new credentials, unless a change cut short
// already chose one.
func chooseKEK(ctx context.Context, username string, secret, salt []byte) func([]byte) ([]byte, error) {
	return func(pending []byte) ([]byte, error) {
		if pending != nil {
			progress.Log(ctx, "Finishing the password change that was left halfway, with the new credentials you chose then")
			return pending, nil
		}
		return core.NewKEK(username, secret, salt)
	}
}
