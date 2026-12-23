package ui

import (
	"bytes"
	"context"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
	"rsc.io/qr"

	"umbela-server/internal/core"
	"umbela-server/internal/crypto"
	"umbela-server/internal/daemon"
)

func (u *ui) phonesSection() []fyne.CanvasObject {
	pair := primaryButton("Pair a phone", u.pair)
	pair.Icon = theme.ContentAddIcon()
	objects := []fyne.CanvasObject{
		action("Pair a phone", "Show a QR code and scan it with the Umbela app. Only paired phones can reach your server.", pair),
	}

	phones, err := core.LoadPhones(u.vault, u.key())
	if err != nil {
		return append(objects, wrapped(describe(err).Error()))
	}
	defer phones.Close()
	names := phones.Names()
	if len(names) == 0 {
		return append(objects, card(20, wrapped("You have no paired phones.")))
	}
	var rows []fyne.CanvasObject
	for i, name := range names {
		remove := widget.NewButton("Remove", func() { u.removePhone(i, name) })
		remove.Importance = widget.LowImportance
		rows = append(rows, container.NewBorder(nil, nil, widget.NewIcon(theme.ComputerIcon()), remove, widget.NewLabel(name)))
	}
	return append(objects, card(20, rows...))
}

func (u *ui) pair() {
	if u.server.state == serverStarting || u.server.state == serverStopping {
		dialog.ShowInformation("Please wait", "Wait until the server finishes starting or stopping.", u.win)
		return
	}
	pairing, err := core.NewPairing(u.vault, u.kek, u.salt)
	if err != nil {
		u.showError(err)
		return
	}
	code, err := qr.Encode(pairing.URI, qr.L)
	if err != nil {
		pairing.Close()
		u.showError(err)
		return
	}
	image := canvas.NewImageFromReader(bytes.NewReader(code.PNG()), "pair.png")
	image.FillMode = canvas.ImageFillContain
	image.ScaleMode = canvas.ImageScalePixels
	image.SetMinSize(fyne.NewSize(300, 300))

	name := entry("Name for this phone (empty for a random one)")
	// The link has the private key of the phone: only copied if asked.
	copyLink := widget.NewButtonWithIcon("Copy link", theme.ContentCopyIcon(), func() {
		u.app.Clipboard().SetContent(pairing.URI)
	})

	content := container.NewVBox(
		widget.NewLabel("Scan this code in your Umbela app."),
		image,
		container.NewCenter(copyLink),
		name,
	)
	d := dialog.NewCustomConfirm("Pair a phone", "The app scanned it", "Cancel", content, func(scanned bool) {
		defer pairing.Close()
		if !scanned {
			return
		}
		if _, err := pairing.Authorize(strings.TrimSpace(name.Text)); err != nil {
			u.showError(err)
			return
		}
		u.refreshSection()
		if _, running := daemon.Running(u.vault); !running {
			dialog.ShowInformation("Phone paired", "Press Start server so your phone can connect.", u.win)
			return
		}
		dialog.ShowConfirm("Phone paired", "The server has to restart to accept it. Restart now?", func(yes bool) {
			if yes {
				u.restartServer()
			}
		}, u.win)
	}, u.win)
	d.Show()
}

// restartServer restarts it with the same key, so Start at login keeps working.
func (u *ui) restartServer() {
	folder, KEK := u.vault, u.key()
	u.launching(func(ctx context.Context) error {
		defer crypto.CleanBytes(KEK)
		if pid, ok := daemon.Running(folder); ok {
			if err := core.Terminate(folder, pid); err != nil {
				return err
			}
		}
		phones, err := core.LoadPhones(folder, KEK)
		if err != nil {
			return err
		}
		defer phones.Close()
		return relaunch(ctx, folder, phones.Boot())
	})
}

func relaunch(ctx context.Context, folder string, boot []byte) error {
	if boot == nil {
		return nil
	}
	defer crypto.CleanBytes(boot)
	ctx, cancel := context.WithTimeout(ctx, core.BootTimeout)
	defer cancel()
	return core.Launch(ctx, folder, boot)
}

func (u *ui) removePhone(i int, name string) {
	if u.server.state == serverStarting || u.server.state == serverStopping {
		dialog.ShowInformation("Please wait", "Wait until the server finishes starting or stopping.", u.win)
		return
	}
	dialog.ShowConfirm("Remove "+name+"?", "It will not be able to reach your server anymore.", func(yes bool) {
		if !yes {
			return
		}
		phones, err := core.LoadPhones(u.vault, u.key())
		if err != nil {
			u.showError(err)
			return
		}
		// Changed outside this window while asking.
		if names := phones.Names(); i >= len(names) || names[i] != name {
			phones.Close()
			u.refreshSection()
			return
		}
		if err := phones.Remove(i); err != nil {
			phones.Close()
			u.showError(err)
			return
		}
		u.refreshSection()

		// Tor reads the phones when the server starts.
		folder := u.vault
		pid, running := daemon.Running(folder)
		if !running {
			phones.Close()
			return
		}
		if len(phones.Names()) == 0 {
			dialog.ShowInformation("Last phone removed", "The server stops now. Pair another one and press Start server.", u.win)
		}
		u.launching(func(ctx context.Context) error {
			defer phones.Close()
			if err := phones.StopServer(pid); err != nil {
				return err
			}
			return relaunch(ctx, folder, phones.Boot())
		})
	}, u.win)
}
