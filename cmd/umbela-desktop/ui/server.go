package ui

import (
	"context"
	"errors"
	"fmt"
	"os"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/dialog"

	"umbela-server/internal/autostart"
	"umbela-server/internal/core"
	"umbela-server/internal/crypto"
	"umbela-server/internal/daemon"
)

var errNoPhones = errors.New("pair a phone first: the server only answers paired phones")

// watchServer notices the server starting or stopping outside this window.
func (u *ui) watchServer() {
	for range time.Tick(2 * time.Second) {
		var folder string
		fyne.DoAndWait(func() {
			// Asking takes the lock for an instant: not while something uses it.
			if !u.busy && u.server != nil && (u.server.state == serverStopped || u.server.state == serverRunning) {
				folder = u.vault
			}
		})
		if folder == "" {
			continue
		}
		_, running := daemon.Running(folder)
		fyne.Do(func() {
			if folder == u.vault && !u.busy && (u.server.state == serverStopped || u.server.state == serverRunning) {
				u.showRunning(running)
			}
		})
	}
}

func (u *ui) showRunning(running bool) {
	state := serverStopped
	if running {
		state = serverRunning
	}
	if u.server.state != state {
		u.server.set(state)
	}
}

func (u *ui) refreshServer() {
	_, running := daemon.Running(u.vault)
	u.showRunning(running)
}

func (u *ui) toggleServer() {
	switch u.server.state {
	case serverStopped:
		u.startServer()
	case serverStarting:
		u.cancelStart()
	case serverRunning:
		message := "Your phones will not be able to reach your photos."
		if autostart.Enabled(u.vault) {
			message += " This also turns off Start at login."
		}
		dialog.ShowConfirm("Stop the server?", message, func(yes bool) {
			if yes {
				u.stopServer(nil)
			}
		}, u.win)
	}
}

// hasPhones tells the user to pair one when there is none.
func (u *ui) hasPhones() bool {
	phones, err := core.LoadPhones(u.vault, u.key())
	if err != nil {
		u.showError(err)
		return false
	}
	defer phones.Close()
	if len(phones.Names()) == 0 {
		dialog.ShowConfirm("No phones yet", describe(errNoPhones).Error()+". Go to Phones?", func(yes bool) {
			if yes {
				u.goTo(sectionPhones)
			}
		}, u.win)
		return false
	}
	return true
}

func (u *ui) goTo(section int) {
	u.section = section
	u.showHome()
}

// launching shows the button as starting while launch runs.
func (u *ui) launching(launch func(ctx context.Context) error) {
	ctx, cancel := context.WithCancel(context.Background())
	u.cancelStart = cancel
	u.server.set(serverStarting)
	session := u.session
	go func() {
		err := launch(ctx)
		fyne.Do(func() {
			cancel()
			if session != u.session {
				return
			}
			u.server.set(serverStopped)
			u.refreshServer()
			u.refreshSection()
			if err != nil && !errors.Is(err, context.Canceled) {
				u.showError(err)
			}
		})
	}()
}

func (u *ui) startServer() {
	if !u.hasPhones() {
		return
	}
	folder, KEK := u.vault, u.key()
	u.launching(func(ctx context.Context) error {
		defer crypto.CleanBytes(KEK)
		// A new server key would break Start at login: use the one it has.
		if autostart.Enabled(folder) {
			_, err := core.BootServer(ctx, folder)
			if err != nil && !errors.Is(err, context.Canceled) {
				return fmt.Errorf("could not start with the key of Start at login, turn it off and on again in Server.\n\n%w", err)
			}
			return err
		}
		return start(ctx, folder, KEK, nil)
	})
}

// start is umbela-cli start. enable runs with the new key before the server.
func start(ctx context.Context, folder string, KEK []byte, enable func(boot []byte) error) error {
	boot, rotateErr, err := core.PrepareStart(folder, KEK)
	if rotateErr != nil {
		fmt.Fprintf(os.Stderr, "warning: could not rotate server key: %v\n", rotateErr)
	}
	if err != nil {
		return err
	}
	defer crypto.CleanBytes(boot)
	if enable != nil {
		if err := enable(boot); err != nil {
			return err
		}
		ctx2, cancel := context.WithTimeout(ctx, core.BootTimeout)
		defer cancel()
		ctx = ctx2
	}
	return core.Launch(ctx, folder, boot)
}

// stopServer is umbela-cli stop. then runs once the server is gone.
func (u *ui) stopServer(then func()) {
	folder, session := u.vault, u.session
	u.server.set(serverStopping)
	go func() {
		startupErr := autostart.Disable(folder)
		var err error
		if pid, ok := daemon.Running(folder); ok {
			err = core.Terminate(folder, pid)
		}
		fyne.Do(func() {
			if session != u.session {
				return
			}
			u.server.set(serverStopped)
			u.refreshServer()
			u.refreshSection()
			switch {
			case err != nil:
				u.showError(err)
			case startupErr != nil:
				u.showError(fmt.Errorf("could not remove startup: %w", startupErr))
			}
			if err == nil && then != nil {
				then()
			}
		})
	}()
}

// whenStopped runs then with the server stopped, stopping it first if the user
// agrees.
func (u *ui) whenStopped(then func()) {
	if u.server.state == serverStarting || u.server.state == serverStopping {
		dialog.ShowInformation("Please wait", "Wait until the server finishes starting or stopping.", u.win)
		return
	}
	u.refreshServer()
	if u.server.state == serverStopped {
		then()
		return
	}
	message := "The server has to be stopped for this. Stop it now?"
	if autostart.Enabled(u.vault) {
		message += " This also turns off Start at login."
	}
	dialog.ShowConfirm("Stop the server?", message, func(yes bool) {
		if yes {
			u.stopServer(then)
		}
	}, u.win)
}
