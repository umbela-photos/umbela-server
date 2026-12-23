package ui

import (
	"image"
	"image/jpeg"
	"os"
	"path/filepath"
	"regexp"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"
)

// testUI is the window with an empty Umbela folder.
func testUI(t *testing.T) *ui {
	t.Setenv("UMBELA_HOME", t.TempDir())
	a := test.NewApp()
	t.Cleanup(a.Quit)
	return newUI(a)
}

// objects are all the ones on screen: the top dialog, or else the window.
func objects(u *ui) []fyne.CanvasObject {
	if top := u.win.Canvas().Overlays().Top(); top != nil {
		return test.LaidOutObjects(top)
	}
	return test.LaidOutObjects(u.win.Content())
}

func find[T fyne.CanvasObject](u *ui, match func(T) bool) (T, bool) {
	for _, o := range objects(u) {
		if found, ok := o.(T); ok && match(found) {
			return found, true
		}
	}
	var none T
	return none, false
}

// write types in the field with that placeholder.
func write(t *testing.T, u *ui, placeholder, value string) {
	t.Helper()
	e, ok := find(u, func(e *widget.Entry) bool { return e.PlaceHolder == placeholder })
	if !ok {
		t.Fatalf("no field %q", placeholder)
	}
	e.SetText(value)
}

func button(u *ui, label string) (*widget.Button, bool) {
	return find(u, func(b *widget.Button) bool { return b.Text == label && b.Visible() })
}

// tap waits until the button is there and enabled.
func tap(t *testing.T, u *ui, label string) {
	t.Helper()
	wait(t, label, func() bool {
		b, ok := button(u, label)
		return ok && !b.Disabled()
	})
	b, _ := button(u, label)
	test.Tap(b)
}

func wait(t *testing.T, what string, done func() bool) {
	t.Helper()
	for range 600 {
		if done() {
			return
		}
		time.Sleep(100 * time.Millisecond)
	}
	t.Fatalf("timed out waiting for %s", what)
}

func shown(u *ui, value string) bool {
	_, ok := find(u, func(l *widget.Label) bool { return l.Text == value && l.Visible() })
	return ok
}

// writeDownKey confirms the recovery key screen and returns the key.
func writeDownKey(t *testing.T, u *ui) string {
	t.Helper()
	isKey := regexp.MustCompile(`^[1-9A-HJ-NP-Za-km-z]{40,50}$`)
	var key *widget.Label
	wait(t, "the recovery key", func() bool {
		var ok bool
		key, ok = find(u, func(l *widget.Label) bool { return isKey.MatchString(l.Text) })
		return ok
	})
	value := key.Text
	written, _ := find(u, func(c *widget.Check) bool { return c.Text == "I wrote it down" })
	written.SetChecked(true)
	tap(t, u, "Continue")
	return value
}

func createAccount(t *testing.T, u *ui, username, secret string) string {
	t.Helper()
	tap(t, u, "Create account")
	write(t, u, "Username", username)
	write(t, u, "Password", secret)
	write(t, u, "Confirm password", secret)
	tap(t, u, "Create account")
	return writeDownKey(t, u)
}

func signIn(t *testing.T, u *ui, username, secret string) {
	t.Helper()
	write(t, u, "Username", username)
	write(t, u, "Password", secret)
	tap(t, u, "Sign in")
}

func TestSignInAndRecover(t *testing.T) {
	u := testUI(t)
	key := createAccount(t, u, "ana", "secret one")
	if u.kek == nil {
		t.Fatal("creating an account does not sign in")
	}

	u.signOut()
	if u.kek != nil {
		t.Fatal("the KEK is kept after signing out")
	}
	signIn(t, u, "ana", "nope")
	wait(t, "the wrong password message", func() bool { return shown(u, "Wrong username or password") })

	signIn(t, u, " ana ", "secret one") // trimmed, as the CLI does
	wait(t, "the home screen", func() bool { return u.kek != nil })

	u.signOut()
	u.showRecover()
	write(t, u, "Recovery key", key)
	write(t, u, "New username", "eva")
	write(t, u, "New password", "secret two")
	write(t, u, "Confirm password", "secret two")
	tap(t, u, "Set new password")
	if newKey := writeDownKey(t, u); newKey == key {
		t.Fatal("the recovery key did not change")
	}
	wait(t, "the home screen", func() bool { return u.kek != nil })

	u.signOut()
	signIn(t, u, "eva", "secret two")
	wait(t, "signing in with the new password", func() bool { return u.kek != nil })
}

// Adding twice in the same process: libvips cannot be started again.
func TestAddTwiceAndExport(t *testing.T) {
	u := testUI(t)
	createAccount(t, u, "ana", "secret one")

	photos := t.TempDir()
	add := func(name string, width int) {
		t.Helper()
		f, err := os.Create(filepath.Join(photos, name))
		if err != nil {
			t.Fatal(err)
		}
		defer f.Close()
		if err := jpeg.Encode(f, image.NewGray(image.Rect(0, 0, width, 100)), nil); err != nil {
			t.Fatal(err)
		}
		u.addPhotos(photos, false)
		wait(t, "adding "+name, func() bool { return !u.busy })
		u.win.Canvas().Overlays().Remove(u.win.Canvas().Overlays().Top())
	}
	add("first.jpg", 100)
	add("second.jpg", 200)

	out := t.TempDir()
	u.export(out)
	wait(t, "the export", func() bool { return !u.busy })
	for _, name := range []string{"first.jpg", "second.jpg"} {
		if _, err := os.Stat(filepath.Join(out, name)); err != nil {
			t.Error(err)
		}
	}
}

func TestChangePassword(t *testing.T) {
	u := testUI(t)
	createAccount(t, u, "ana", "secret one")
	u.goTo(3)
	write(t, u, "New username", "ana")
	write(t, u, "New password", "secret two")
	write(t, u, "Confirm password", "secret two")
	old := u.key()
	tap(t, u, "Change")
	writeDownKey(t, u)
	wait(t, "the home screen", func() bool { return u.content != nil && u.kek != nil })
	if string(u.kek) == string(old) {
		t.Fatal("the session keeps the old KEK")
	}
	// The new one opens the library.
	u.goTo(2)
	if _, ok := button(u, "Save"); !ok {
		t.Fatal("the settings cannot be read with the new KEK")
	}
}
