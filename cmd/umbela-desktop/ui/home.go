package ui

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

type section struct {
	name  string
	icon  fyne.Resource
	build func() []fyne.CanvasObject
}

const sectionPhones = 1

func (u *ui) sections() []section {
	return []section{
		{"Library", theme.StorageIcon(), u.librarySection},
		{"Phones", theme.ComputerIcon(), u.phonesSection},
		{"Server", theme.SettingsIcon(), u.serverSection},
		{"Account", theme.AccountIcon(), u.accountSection},
	}
}

func (u *ui) showHome() {
	u.server = newServerButton(u.toggleServer)
	u.refreshServer()

	signOut := widget.NewButton("Sign out", u.signOut)
	signOut.Importance = widget.LowImportance
	brand := container.NewHBox(logoCircle(38, 1, false), container.NewCenter(text("Umbela Server", 20, colorDeep, true)))
	top := white(container.NewBorder(nil, nil, brand, container.NewHBox(u.server, container.NewCenter(signOut))))

	sections := u.sections()
	items := make([]*navItem, len(sections))
	nav := container.NewVBox()
	for i, s := range sections {
		items[i] = newNavItem(s.name, s.icon, func() {
			u.section = i
			for j, item := range items {
				item.selected = j == i
				item.Refresh()
			}
			u.refreshSection()
		})
		items[i].selected = i == u.section
		nav.Add(items[i])
	}
	side := white(container.NewStack(container.NewGridWrap(fyne.NewSize(170, 1)), nav))

	u.content = container.NewStack()
	u.win.SetContent(container.NewStack(
		canvas.NewRectangle(colorBackground),
		container.NewBorder(top, nil, side, nil, u.content),
	))
	u.refreshSection()
}

func white(content fyne.CanvasObject) fyne.CanvasObject {
	return container.NewStack(canvas.NewRectangle(colorWhite),
		container.New(layout.NewCustomPaddedLayout(10, 10, 14, 14), content))
}

// refreshSection builds the section again, with what there is now.
func (u *ui) refreshSection() {
	if u.content == nil || u.kek == nil {
		return
	}
	current := u.sections()[u.section]
	body := container.NewVBox(heading(current.name, 24))
	for _, object := range current.build() {
		body.Add(object)
	}
	u.content.Objects = []fyne.CanvasObject{container.NewVScroll(
		container.New(layout.NewCustomPaddedLayout(18, 24, 24, 24), body),
	)}
	u.content.Refresh()
}

// action is a card that explains a function and has the button that runs it.
func action(title, description string, controls ...fyne.CanvasObject) fyne.CanvasObject {
	return setting(title, description, buttons(controls...))
}

// setting is a card with a title, what it is for and its content.
func setting(title, description string, content ...fyne.CanvasObject) fyne.CanvasObject {
	return card(20, append([]fyne.CanvasObject{heading(title, 16), wrapped(description)}, content...)...)
}
