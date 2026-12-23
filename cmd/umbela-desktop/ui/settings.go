package ui

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/widget"

	"umbela-server/internal/autostart"
	"umbela-server/internal/core"
	"umbela-server/internal/crypto"
)

func (u *ui) serverSection() []fyne.CanvasObject {
	settings, err := core.LoadSettings(u.vault, u.kek)
	if err != nil {
		return []fyne.CanvasObject{wrapped(describe(err).Error())}
	}
	defer settings.Close()

	startup := widget.NewCheck("Start the server every time I log in", nil)
	startup.Checked = autostart.Enabled(u.vault)
	wasStartup := startup.Checked
	saveStartup := primaryButton("Save", func() { u.setStartup(startup.Checked) })
	saveStartup.Disable()
	startup.OnChanged = func(on bool) {
		if on == wasStartup {
			saveStartup.Disable()
		} else {
			saveStartup.Enable()
		}
	}

	saveOneHop, oneHopChanged := u.saveButton("one-hop", strconv.FormatBool(settings.OneHopTor))
	oneHop := widget.NewCheck("Use one hop", nil)
	oneHop.Checked = settings.OneHopTor
	oneHop.OnChanged = func(on bool) { oneHopChanged(strconv.FormatBool(on)) }

	saveFolder, folderChanged := u.saveButton("files-dir", settings.FilesDir)
	folder := wrapped(settings.FilesDir)
	folder.TextStyle.Bold = true
	change := widget.NewButton("Change folder", func() {
		u.pickFolder("Folder for new encrypted photos", func(path string) {
			folder.SetText(path)
			folderChanged(path)
		})
	})
	folderCard := []fyne.CanvasObject{folder}
	if len(settings.OldFilesDirs) > 0 {
		folderCard = append(folderCard, wrapped("Older photos are also read from "+strings.Join(settings.OldFilesDirs, ", ")))
	}
	folderCard = append(folderCard, buttons(change, saveFolder))

	savePort, portChanged := u.saveButton("api-port", strconv.Itoa(settings.APIPort))
	port := widget.NewEntry()
	port.SetText(strconv.Itoa(settings.APIPort))
	port.OnChanged = func(value string) { portChanged(strings.TrimSpace(value)) }
	narrowPort := container.NewGridWrap(fyne.NewSize(140, port.MinSize().Height), port)

	reset := widget.NewButton("Reset server identity", u.freshStart)
	reset.Importance = widget.DangerImportance

	cards := container.New(layout.NewCustomPaddedVBoxLayout(20),
		action("Start at login",
			"The server starts by itself, without you opening this window.",
			startup, saveStartup),
		action("Connection",
			"With one hop your phone connects faster, but the IP address of this computer is not hidden.",
			oneHop, saveOneHop),
		setting("Photos folder",
			"Where new encrypted photos are stored. The ones you already have stay where they are.",
			folderCard...),
		action("Local port",
			"Used only inside this computer. If it is taken, the next free one is used.",
			narrowPort, savePort),
		action("Reset server identity",
			"New .onion address and server keys, and every paired phone is forgotten. Your photos are not touched.",
			reset),
	)
	return []fyne.CanvasObject{cards}
}

// saveButton saves one setting. It is off until changed gets another value.
func (u *ui) saveButton(name, saved string) (button *widget.Button, changed func(value string)) {
	value := saved
	button = primaryButton("Save", func() {
		u.whenStopped(func() { u.saveSetting(name, value) })
	})
	button.Disable()
	return button, func(v string) {
		value = v
		if value == saved {
			button.Disable()
		} else {
			button.Enable()
		}
	}
}

func (u *ui) saveSetting(name, value string) {
	settings, err := core.LoadSettings(u.vault, u.kek)
	if err != nil {
		u.showError(err)
		return
	}
	defer settings.Close()
	if err := settings.Set(name, value); err != nil {
		u.showError(err)
		return
	}
	u.refreshSection()
	dialog.ShowInformation("Saved", "Your settings were saved.", u.win)
}

func (u *ui) setStartup(on bool) {
	defer u.refreshSection() // the check shows what is really registered
	if !on {
		if err := autostart.Disable(u.vault); err != nil {
			u.showError(fmt.Errorf("could not remove startup: %w", err))
		}
		return
	}
	if !u.hasPhones() {
		return
	}
	u.whenStopped(func() {
		folder, KEK := u.vault, u.key()
		u.launching(func(ctx context.Context) error {
			defer crypto.CleanBytes(KEK)
			return start(ctx, folder, KEK, func(boot []byte) error {
				return autostart.Enable(folder, boot)
			})
		})
	})
}

func (u *ui) freshStart() {
	dialog.ShowConfirm("Reset server identity?",
		"Every phone will have to be paired again. This cannot be undone.",
		func(yes bool) {
			if !yes {
				return
			}
			u.whenStopped(func() {
				folder, KEK := u.vault, u.key()
				var startupErr error
				u.background(func() (err error) {
					defer crypto.CleanBytes(KEK)
					startupErr, err = core.FreshStart(folder, KEK)
					return err
				}, func(err error) {
					u.refreshSection()
					if err == nil && startupErr != nil {
						err = errors.Join(errors.New("could not remove startup"), startupErr)
					}
					if err != nil {
						u.showError(err)
						return
					}
					dialog.ShowInformation("Server identity reset", "Pair your phones again.", u.win)
				})
			})
		}, u.win)
}
