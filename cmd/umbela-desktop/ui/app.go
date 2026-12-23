// Package ui is the window of umbela-desktop.
package ui

import (
	"bytes"
	"context"
	"errors"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/widget"

	"umbela-server/internal/core/progress"
	"umbela-server/internal/crypto"
	"umbela-server/internal/vault"
)

type ui struct {
	app fyne.App
	win fyne.Window

	// Who is signed in, only in memory. session changes on every sign in and out.
	kek, salt []byte
	vault     string
	session   int

	busy      bool               // a job is running
	jobDialog dialog.Dialog      // of the last job
	cancelJob context.CancelFunc // nil when it cannot be cancelled

	section     int
	content     *fyne.Container
	server      *serverButton
	cancelStart context.CancelFunc
}

// Run shows the window until it is closed.
func Run() {
	a := app.NewWithID("app.umbela.server")
	u := newUI(a)
	go u.watchServer()
	u.win.ShowAndRun()
	u.forget()
}

func newUI(a fyne.App) *ui {
	a.Settings().SetTheme(umbelaTheme{})
	a.SetIcon(logo)
	u := &ui{app: a, win: a.NewWindow("Umbela Server")}
	u.win.SetPadded(false)
	u.win.Resize(fyne.NewSize(1040, 700))
	u.win.SetCloseIntercept(u.close)
	u.showLogin()
	return u
}

func (u *ui) close() {
	if !u.busy {
		u.win.Close()
		return
	}
	if u.cancelJob == nil {
		dialog.ShowInformation("Please wait", "Umbela is still working. Close it when it finishes.", u.win)
		return
	}
	dialog.ShowConfirm("Stop and quit?", "Umbela is still working. Cancel it now? Close the window again once it stops.", func(yes bool) {
		if yes && u.cancelJob != nil {
			u.cancelJob()
		}
	}, u.win)
}

// key is a copy of the KEK: core wipes the one it gets in some functions.
func (u *ui) key() []byte { return bytes.Clone(u.kek) }

func (u *ui) signIn(KEK, salt []byte, vaultPath string) {
	u.forget()
	u.kek, u.salt, u.vault = KEK, salt, vaultPath
	u.section = 0
	u.showHome()
}

func (u *ui) forget() {
	crypto.CleanBytes(u.kek)
	u.kek, u.salt, u.vault = nil, nil, ""
	u.session++
}

func (u *ui) signOut() {
	if u.busy || u.server.state == serverStarting || u.server.state == serverStopping {
		dialog.ShowInformation("Please wait", "Sign out when Umbela finishes what it is doing.", u.win)
		return
	}
	u.forget()
	u.showLogin()
}

// describe words the errors of core for someone who is not in a terminal.
func describe(err error) error {
	switch {
	case errors.Is(err, vault.ErrUserNotFound):
		return errors.New("Wrong username or password")
	case errors.Is(err, vault.ErrUserAlreadyExists):
		return errors.New("There is already a user with that username and password")
	}
	message := err.Error()
	if message != "" {
		message = strings.ToUpper(message[:1]) + message[1:]
	}
	return errors.New(message)
}

func (u *ui) showError(err error) { dialog.ShowError(describe(err), u.win) }

// job runs a long operation behind a dialog with its progress. done is called
// when it ends, also when it fails.
func (u *ui) job(title string, cancellable bool, work func(ctx context.Context) error, done func(err error)) {
	if u.busy {
		return
	}
	u.busy = true
	ctx, cancel := context.WithCancel(context.Background())
	if cancellable {
		u.cancelJob = cancel
	}

	status := widget.NewLabel("Working…")
	bar := widget.NewProgressBar()
	bar.Hide()
	waiting := widget.NewProgressBarInfinite()
	lines := wrapped("")
	log := container.NewVScroll(lines)
	log.SetMinSize(fyne.NewSize(440, 130))

	d := dialog.NewCustomWithoutButtons(title, container.NewVBox(status, waiting, bar, log), u.win)
	stop := widget.NewButton("Cancel", func() {
		cancel()
		status.SetText("Cancelling…")
	})
	if cancellable {
		d.SetButtons([]fyne.CanvasObject{stop})
	}
	u.jobDialog = d
	d.Show()

	var messages []string
	ctx = progress.With(ctx, progress.Reporter{
		Step: func(label string, finished, total int) {
			fyne.Do(func() {
				waiting.Stop()
				waiting.Hide()
				bar.Show()
				bar.Max = float64(total)
				bar.SetValue(float64(finished))
				if ctx.Err() == nil {
					status.SetText(label)
				}
			})
		},
		Log: func(message string) {
			fyne.Do(func() {
				// Enough to read what went wrong without freezing the window.
				if len(messages) < 200 {
					messages = append(messages, message)
					lines.SetText(strings.Join(messages, "\n"))
				}
			})
		},
	})

	go func() {
		err := work(ctx)
		fyne.Do(func() {
			cancelled := ctx.Err() != nil
			cancel()
			u.busy, u.cancelJob = false, nil
			waiting.Stop()
			waiting.Hide()
			switch {
			case cancelled:
				status.SetText("Cancelled")
				bar.Hide()
			case err != nil:
				status.SetText(describe(err).Error())
				status.Wrapping = fyne.TextWrapWord
				status.Refresh()
				bar.Hide()
			default:
				status.SetText("Done")
				bar.SetValue(bar.Max)
			}
			d.SetButtons([]fyne.CanvasObject{primaryButton("Close", d.Hide)})
			if done != nil {
				done(err)
			}
		})
	}()
}

// background runs a short operation that would freeze the window.
func (u *ui) background(work func() error, done func(err error)) {
	if u.busy {
		return
	}
	u.busy = true
	go func() {
		err := work()
		fyne.Do(func() {
			u.busy = false
			done(err)
		})
	}()
}
