package ui

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/theme"
)

// The colors of the app (app_colors.dart).
var (
	colorBulb        = color.NRGBA{0x5A, 0x24, 0x82, 0xFF}
	colorDeep        = color.NRGBA{0x48, 0x18, 0x6E, 0xFF}
	colorFloral      = color.NRGBA{0xC5, 0xA3, 0xDE, 0xFF}
	colorLavender    = color.NRGBA{0xD4, 0xBB, 0xE8, 0xFF}
	colorInputBg     = color.NRGBA{0xEB, 0xF3, 0xF9, 0xFF}
	colorBackground  = color.NRGBA{0xF0, 0xF5, 0xFA, 0xFF}
	colorStem        = color.NRGBA{0x7E, 0x41, 0xB2, 0xFF}
	colorInk         = color.NRGBA{0x22, 0x0B, 0x35, 0xFF}
	colorCardBorder  = color.NRGBA{0xEE, 0xE1, 0xF7, 0xFF}
	colorLoginTop    = color.NRGBA{0x6B, 0x2D, 0x97, 0xFF}
	colorLoginBottom = color.NRGBA{0x37, 0x10, 0x5A, 0xFF}
	colorOnline      = color.NRGBA{0x3F, 0xBF, 0x7F, 0xFF}
	colorDestructive = color.NRGBA{0xC2, 0x41, 0x5D, 0xFF}
	colorShadow      = color.NRGBA{0x5A, 0x24, 0x82, 0x1A}
	colorWhite       = color.NRGBA{0xFF, 0xFF, 0xFF, 0xFF}
)

// umbelaTheme is purple and white, also when the system is dark.
type umbelaTheme struct{}

func (umbelaTheme) Color(name fyne.ThemeColorName, _ fyne.ThemeVariant) color.Color {
	switch name {
	case theme.ColorNameBackground:
		return colorBackground
	case theme.ColorNameOverlayBackground, theme.ColorNameMenuBackground:
		return colorWhite
	case theme.ColorNameForeground:
		return colorInk
	case theme.ColorNamePrimary:
		return colorDeep
	case theme.ColorNameForegroundOnPrimary:
		return colorWhite
	case theme.ColorNameHyperlink:
		return colorBulb
	case theme.ColorNameButton:
		return color.NRGBA{0xEE, 0xE3, 0xF8, 0xFF}
	case theme.ColorNameInputBackground:
		return colorInputBg
	case theme.ColorNameInputBorder:
		return colorLavender
	case theme.ColorNameDisabledButton:
		return color.NRGBA{0xE4, 0xD6, 0xF0, 0xFF}
	case theme.ColorNameDisabled:
		return color.NRGBA{0x8F, 0x74, 0xAC, 0xFF}
	case theme.ColorNamePlaceHolder:
		return colorStem
	case theme.ColorNameFocus, theme.ColorNameSelection:
		return color.NRGBA{0xC5, 0xA3, 0xDE, 0x66}
	case theme.ColorNameError:
		return colorDestructive
	case theme.ColorNameSuccess:
		return colorOnline
	case theme.ColorNameShadow:
		return color.NRGBA{0x22, 0x0B, 0x35, 0x30}
	}
	return theme.DefaultTheme().Color(name, theme.VariantLight)
}

func (umbelaTheme) Size(name fyne.ThemeSizeName) float32 {
	switch name {
	case theme.SizeNameButtonRadius:
		return 18
	case theme.SizeNameInputRadius:
		return 14
	case theme.SizeNameDialogRadius, theme.SizeNameCardRadius:
		return 24
	case theme.SizeNameInnerPadding:
		return 10
	}
	return theme.DefaultTheme().Size(name)
}

func (umbelaTheme) Font(style fyne.TextStyle) fyne.Resource {
	return theme.DefaultTheme().Font(style)
}

func (umbelaTheme) Icon(name fyne.ThemeIconName) fyne.Resource {
	return theme.DefaultTheme().Icon(name)
}
