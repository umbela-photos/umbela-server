package ui

import (
	"errors"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/dialog"

	"github.com/ncruces/zenity"
)

// pickFolder opens the file explorer of the system, or the one of Fyne where
// there is none (Linux without zenity).
func (u *ui) pickFolder(title string, picked func(path string)) {
	u.pick(picked, func() {
		dialog.ShowFolderOpen(func(folder fyne.ListableURI, err error) {
			if err == nil && folder != nil {
				picked(folder.Path())
			}
		}, u.win)
	}, zenity.Directory(), zenity.Title(title))
}

func (u *ui) pickModel(picked func(path string)) {
	u.pick(picked, func() {
		dialog.ShowFileOpen(func(file fyne.URIReadCloser, err error) {
			if err == nil && file != nil {
				file.Close()
				picked(file.URI().Path())
			}
		}, u.win)
	}, zenity.Title("Choose a model"), zenity.FileFilters{{Name: "ONNX models", Patterns: []string{"*.onnx"}, CaseFold: true}})
}

func (u *ui) pick(picked func(string), fallback func(), options ...zenity.Option) {
	session := u.session
	go func() {
		path, err := zenity.SelectFile(options...)
		fyne.Do(func() {
			// Signed out while choosing.
			if session != u.session {
				return
			}
			switch {
			case errors.Is(err, zenity.ErrCanceled):
			case err != nil:
				fallback()
			default:
				picked(path)
			}
		})
	}()
}
