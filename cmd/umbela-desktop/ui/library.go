package ui

import (
	"context"
	"errors"
	"path/filepath"
	"strconv"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"umbela-server/internal/core"
	"umbela-server/internal/core/progress"
	"umbela-server/internal/crypto"
)

func (u *ui) librarySection() []fyne.CanvasObject {
	albums := widget.NewCheck("Create albums from folders", nil)
	albums.Checked = true
	add := primaryButton("Add photos", func() {
		u.pickFolder("Choose the folder with your photos", func(folder string) {
			u.addPhotos(folder, albums.Checked)
		})
	})
	add.Icon = theme.ContentAddIcon()

	return []fyne.CanvasObject{
		action("Add photos",
			"Choose a folder with photos. It can have Google Takeout ZIPs. They are encrypted on this computer.",
			add, albums),
		action("Analyze photos", "Look for faces and make your photos searchable, the ones that are missing it.",
			primaryButton("Analyze", u.analyze)),
		action("AI models", "Add your own detection or classification model (.onnx).",
			widget.NewButton("Add AI model", u.addModel)),
		action("Export my photos", "Save your original photos, decrypted and with their metadata, in an empty folder.",
			widget.NewButton("Export", func() {
				u.pickFolder("Choose an empty folder", u.export)
			})),
	}
}

func (u *ui) addPhotos(folder string, albums bool) {
	vaultPath, KEK := u.vault, u.key()
	u.job("Adding photos", true, func(ctx context.Context) error {
		defer crypto.CleanBytes(KEK)
		progress.Log(ctx, "Reading "+folder)
		return core.AddImages(ctx, vaultPath, KEK, folder, albums)
	}, nil)
}

func (u *ui) analyze() {
	vaultPath, KEK := u.vault, u.key()
	u.job("Analyzing photos", true, func(ctx context.Context) error {
		defer crypto.CleanBytes(KEK)
		return core.ApplyAI(ctx, vaultPath, KEK)
	}, nil)
}

func (u *ui) export(folder string) {
	vaultPath, KEK := u.vault, u.key()
	u.job("Exporting photos", true, func(ctx context.Context) error {
		defer crypto.CleanBytes(KEK)
		return core.Takeout(ctx, vaultPath, KEK, folder)
	}, nil)
}

func (u *ui) addModel() {
	var path string
	chosen := widget.NewLabel("No file chosen")
	chosen.Truncation = fyne.TextTruncateEllipsis
	name := entry("Name (default: the file name)")
	choose := widget.NewButton("Choose file", func() {
		u.pickModel(func(file string) {
			path = file
			chosen.SetText(filepath.Base(file))
		})
	})
	kind := widget.NewSelect([]string{"detection", "classification"}, nil)
	kind.SetSelected("detection")
	threshold := entry("Threshold between 0 and 1 (optional)")

	content := container.NewVBox(container.NewBorder(nil, nil, choose, nil, chosen), kind, name, threshold)
	d := dialog.NewCustomConfirm("Add AI model", "Add", "Cancel", content, func(ok bool) {
		if !ok {
			return
		}
		if path == "" {
			u.showError(errors.New("choose a model file first"))
			return
		}
		var value float64
		if t := strings.TrimSpace(threshold.Text); t != "" {
			var err error
			value, err = strconv.ParseFloat(t, 32)
			if err != nil || value <= 0 || value > 1 {
				u.showError(errors.New("the threshold must be greater than 0 and at most 1"))
				return
			}
		}
		vaultPath, KEK := u.vault, u.key()
		detection, modelName := kind.Selected == "detection", strings.TrimSpace(name.Text)
		u.job("Adding the model", false, func(ctx context.Context) error {
			defer crypto.CleanBytes(KEK)
			model, err := core.AddAIModel(ctx, vaultPath, KEK, path, modelName, detection, float32(value))
			if err != nil {
				return err
			}
			progress.Log(ctx, "Model "+model.Name+" added\nSHA-256: "+model.Sha256)
			return nil
		}, nil)
	}, u.win)
	d.Resize(fyne.NewSize(440, 0))
	d.Show()
}
