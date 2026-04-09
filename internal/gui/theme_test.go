package gui

import (
	"testing"

	"fyne.io/fyne/v2/theme"
)

func TestCompactThemeScalesText(t *testing.T) {
	base := theme.DefaultTheme()
	th := newCompactTheme(base, 0.90)
	got := th.Size(theme.SizeNameText)
	want := base.Size(theme.SizeNameText) * 0.90
	if got != want {
		t.Fatalf("text size=%v want=%v", got, want)
	}
	other := th.Size(theme.SizeNameScrollBar)
	if other != base.Size(theme.SizeNameScrollBar) {
		t.Fatalf("scrollbar size should not change, got=%v want=%v", other, base.Size(theme.SizeNameScrollBar))
	}
}
