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
	startup.OnChanged = u.setStartup

	oneHop := widget.NewCheck("One hop: faster, but the IP of this computer is not hidden", nil)
	oneHop.Checked = settings.OneHopTor

	folder := settings.FilesDir
	folderLabel := wrapped(folder)
	change := widget.NewButton("Change folder", func() {
		u.pickFolder("Folder for new encrypted photos", func(path string) {
			folder = path
			folderLabel.SetText(path)
		})
	})
	old := ""
	if len(settings.OldFilesDirs) > 0 {
		old = "Older photos are also read from " + strings.Join(settings.OldFilesDirs, ", ")
	}

	port := widget.NewEntry()
	port.SetText(strconv.Itoa(settings.APIPort))

	wasOneHop, wasFolder, wasPort := oneHop.Checked, folder, port.Text
	save := primaryButton("Save", func() {
		var changes [][2]string
		if oneHop.Checked != wasOneHop {
			changes = append(changes, [2]string{"one-hop", strconv.FormatBool(oneHop.Checked)})
		}
		if folder != wasFolder {
			changes = append(changes, [2]string{"files-dir", folder})
		}
		if port.Text != wasPort {
			changes = append(changes, [2]string{"api-port", strings.TrimSpace(port.Text)})
		}
		if len(changes) == 0 {
			return
		}
		u.whenStopped(func() { u.saveSettings(changes) })
	})

	settingsCard := []fyne.CanvasObject{
		heading("Settings", 16),
		oneHop,
		widget.NewLabel("Folder for new photos. The ones you have stay where they are."),
		container.NewBorder(nil, nil, nil, change, folderLabel),
	}
	if old != "" {
		settingsCard = append(settingsCard, wrapped(old))
	}
	settingsCard = append(settingsCard,
		widget.NewLabel("Local port. If it is taken, the next free one is used."),
		port,
		buttons(save),
	)

	reset := widget.NewButton("Reset server identity", u.freshStart)
	reset.Importance = widget.DangerImportance
	return []fyne.CanvasObject{
		card(20, heading("Start at login", 16), startup),
		card(20, settingsCard...),
		action("Reset server identity",
			"New .onion address and server keys, and every paired phone is forgotten. Your photos are not touched.",
			reset),
	}
}

func (u *ui) saveSettings(changes [][2]string) {
	settings, err := core.LoadSettings(u.vault, u.kek)
	if err != nil {
		u.showError(err)
		return
	}
	defer settings.Close()
	for _, change := range changes {
		if err := settings.Set(change[0], change[1]); err != nil {
			u.showError(err)
			return
		}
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
