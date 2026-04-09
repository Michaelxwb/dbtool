package gui

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/theme"
)

type compactTheme struct {
	base  fyne.Theme
	scale float32
}

func newCompactTheme(base fyne.Theme, scale float32) fyne.Theme {
	if base == nil {
		base = theme.DefaultTheme()
	}
	if scale <= 0 || scale > 1 {
		scale = 0.92
	}
	return &compactTheme{base: base, scale: scale}
}

func (t *compactTheme) Color(name fyne.ThemeColorName, variant fyne.ThemeVariant) color.Color {
	return t.base.Color(name, variant)
}

func (t *compactTheme) Font(style fyne.TextStyle) fyne.Resource {
	return t.base.Font(style)
}

func (t *compactTheme) Icon(name fyne.ThemeIconName) fyne.Resource {
	return t.base.Icon(name)
}

func (t *compactTheme) Size(name fyne.ThemeSizeName) float32 {
	size := t.base.Size(name)
	switch name {
	case theme.SizeNameText,
		theme.SizeNameHeadingText,
		theme.SizeNameSubHeadingText,
		theme.SizeNameCaptionText,
		theme.SizeNameInnerPadding,
		theme.SizeNamePadding:
		return size * t.scale
	default:
		return size
	}
}
