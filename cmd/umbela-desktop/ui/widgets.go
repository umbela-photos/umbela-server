package ui

import (
	_ "embed"
	"image/color"
	"math"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

//go:embed assets/logo.png
var logoPNG []byte

var logo = fyne.NewStaticResource("umbela.png", logoPNG)

// logoCircle is the onion in a circle with a white ring and, with glow, a halo.
func logoCircle(size, ring float32, glow bool) fyne.CanvasObject {
	back := canvas.NewCircle(colorWhite)
	if glow {
		back.Shadow = canvas.Shadow{Color: color.NRGBA{0xC5, 0xA3, 0xDE, 0xB0}, BlurRadius: 50, Spread: 6}
	}
	image := canvas.NewImageFromResource(logo)
	image.FillMode = canvas.ImageFillStretch
	image.CornerRadius = size/2 - ring
	inside := container.New(layout.NewCustomPaddedLayout(ring, ring, ring, ring), image)
	return container.NewGridWrap(fyne.NewSize(size, size), container.NewStack(back, inside))
}

func text(value string, size float32, col color.Color, bold bool) *canvas.Text {
	t := canvas.NewText(value, col)
	t.TextSize = size
	t.TextStyle.Bold = bold
	return t
}

// heading is a title lined up with the text of the labels under it.
func heading(value string, size float32) fyne.CanvasObject {
	pad := theme.InnerPadding()
	return container.New(layout.NewCustomPaddedLayout(0, 0, pad, pad), text(value, size, colorInk, true))
}

func wrapped(value string) *widget.Label {
	l := widget.NewLabel(value)
	l.Wrapping = fyne.TextWrapWord
	return l
}

// card is the white box of the app: lilac border and a soft purple shadow.
func card(radius float32, content ...fyne.CanvasObject) fyne.CanvasObject {
	back := canvas.NewRectangle(colorWhite)
	back.CornerRadius = radius
	back.StrokeColor, back.StrokeWidth = colorCardBorder, 1
	back.Shadow = canvas.Shadow{Color: colorShadow, BlurRadius: 16, Offset: fyne.NewPos(0, 4)}
	inside := container.New(layout.NewCustomPaddedLayout(16, 16, 18, 18), container.NewVBox(content...))
	return container.NewStack(back, inside)
}

func primaryButton(label string, tapped func()) *widget.Button {
	b := widget.NewButton(label, tapped)
	b.Importance = widget.HighImportance
	return b
}

// buttons puts them at their own width, not across the card.
func buttons(objects ...fyne.CanvasObject) fyne.CanvasObject {
	return container.NewHBox(objects...)
}

// loginBackground is the purple radial gradient of the login of the app.
func loginBackground() fyne.CanvasObject {
	mix := func(a, b color.NRGBA, t float64) color.NRGBA {
		lerp := func(x, y uint8) uint8 { return uint8(float64(x) + (float64(y)-float64(x))*t) }
		return color.NRGBA{lerp(a.R, b.R), lerp(a.G, b.G), lerp(a.B, b.B), 0xFF}
	}
	return canvas.NewRasterWithPixels(func(x, y, w, h int) color.Color {
		radius := 1.1 * float64(min(w, h))
		t := math.Hypot(float64(x)-float64(w)/2, float64(y)-float64(h)/4) / radius
		switch {
		case t < 0.55:
			return mix(colorLoginTop, colorDeep, t/0.55)
		case t < 1:
			return mix(colorDeep, colorLoginBottom, (t-0.55)/0.45)
		}
		return colorLoginBottom
	})
}

// navItem is an entry of the sidebar, a lilac pill when selected.
type navItem struct {
	widget.BaseWidget
	label             string
	icon              fyne.Resource
	selected, hovered bool
	tapped            func()
}

func newNavItem(label string, icon fyne.Resource, tapped func()) *navItem {
	n := &navItem{label: label, icon: icon, tapped: tapped}
	n.ExtendBaseWidget(n)
	return n
}

func (n *navItem) Tapped(*fyne.PointEvent)        { n.tapped() }
func (n *navItem) MouseIn(*desktop.MouseEvent)    { n.hovered = true; n.Refresh() }
func (n *navItem) MouseMoved(*desktop.MouseEvent) {}
func (n *navItem) MouseOut()                      { n.hovered = false; n.Refresh() }
func (n *navItem) Cursor() desktop.Cursor         { return desktop.PointerCursor }

func (n *navItem) CreateRenderer() fyne.WidgetRenderer {
	back := canvas.NewRectangle(color.Transparent)
	back.CornerRadius = 22
	label := text(n.label, 14, colorStem, false)
	icon := widget.NewIcon(n.icon)
	row := container.NewHBox(icon, container.NewCenter(label))
	content := container.NewStack(back, container.New(layout.NewCustomPaddedLayout(8, 8, 14, 14), row))
	r := &navRenderer{n: n, back: back, label: label, content: content}
	r.Refresh()
	return r
}

type navRenderer struct {
	n       *navItem
	back    *canvas.Rectangle
	label   *canvas.Text
	content *fyne.Container
}

func (r *navRenderer) Layout(size fyne.Size)        { r.content.Resize(size) }
func (r *navRenderer) MinSize() fyne.Size           { return r.content.MinSize() }
func (r *navRenderer) Objects() []fyne.CanvasObject { return []fyne.CanvasObject{r.content} }
func (r *navRenderer) Destroy()                     {}

func (r *navRenderer) Refresh() {
	r.back.FillColor = color.Transparent
	r.label.Color, r.label.TextStyle.Bold = colorStem, false
	if r.n.hovered {
		r.back.FillColor = color.NRGBA{0xC5, 0xA3, 0xDE, 0x22}
	}
	if r.n.selected {
		r.back.FillColor = color.NRGBA{0xC5, 0xA3, 0xDE, 0x47}
		r.label.Color, r.label.TextStyle.Bold = colorDeep, true
	}
	r.back.Refresh()
	r.label.Refresh()
}

type serverState int

const (
	serverStopped serverState = iota
	serverStarting
	serverRunning
	serverStopping
)

// serverButton shows the state of the server, and what a click does on hover.
type serverButton struct {
	widget.BaseWidget
	state   serverState
	hovered bool
	tapped  func()
}

func newServerButton(tapped func()) *serverButton {
	b := &serverButton{tapped: tapped}
	b.ExtendBaseWidget(b)
	return b
}

func (b *serverButton) Tapped(*fyne.PointEvent) {
	if b.state != serverStopping {
		b.tapped()
	}
}
func (b *serverButton) MouseIn(*desktop.MouseEvent)    { b.hovered = true; b.Refresh() }
func (b *serverButton) MouseMoved(*desktop.MouseEvent) {}
func (b *serverButton) MouseOut()                      { b.hovered = false; b.Refresh() }
func (b *serverButton) Cursor() desktop.Cursor         { return desktop.PointerCursor }

func (b *serverButton) set(state serverState) {
	b.state = state
	b.Refresh()
}

func (b *serverButton) look() (label string, fill, fg color.Color) {
	switch b.state {
	case serverStarting:
		if b.hovered {
			return "Cancel", colorDestructive, colorWhite
		}
		return "Starting…", colorFloral, colorDeep
	case serverRunning:
		if b.hovered {
			return "Stop server", colorDestructive, colorWhite
		}
		return "●  Server running", colorOnline, colorWhite
	case serverStopping:
		return "Stopping…", colorFloral, colorDeep
	}
	if b.hovered {
		return "Start server", colorBulb, colorWhite
	}
	return "Start server", colorDeep, colorWhite
}

func (b *serverButton) CreateRenderer() fyne.WidgetRenderer {
	label, fill, fg := b.look()
	r := &serverRenderer{b: b, back: canvas.NewRectangle(fill), label: text(label, theme.TextSize(), fg, true)}
	r.back.CornerRadius = 20
	r.label.Alignment = fyne.TextAlignCenter
	return r
}

type serverRenderer struct {
	b     *serverButton
	back  *canvas.Rectangle
	label *canvas.Text
}

func (r *serverRenderer) Layout(size fyne.Size) {
	r.back.Resize(size)
	height := r.label.MinSize().Height
	r.label.Resize(fyne.NewSize(size.Width, height))
	r.label.Move(fyne.NewPos(0, (size.Height-height)/2))
}

// MinSize is fixed, so the button does not move when its text changes.
func (r *serverRenderer) MinSize() fyne.Size { return fyne.NewSize(170, 40) }
func (r *serverRenderer) Objects() []fyne.CanvasObject {
	return []fyne.CanvasObject{r.back, r.label}
}
func (r *serverRenderer) Destroy() {}

func (r *serverRenderer) Refresh() {
	r.label.Text, r.back.FillColor, r.label.Color = r.b.look()
	r.back.Refresh()
	r.label.Refresh()
}
