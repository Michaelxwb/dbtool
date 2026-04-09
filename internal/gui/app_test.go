package gui

import (
	"testing"

	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"
)

func TestDesktopBuildUI(t *testing.T) {
	a := test.NewApp()
	defer a.Quit()

	w := a.NewWindow("test")
	d := newDesktop(a, w, "")
	d.buildUI()

	if d.tabs == nil {
		t.Fatal("tabs should not be nil")
	}
	if d.tree == nil {
		t.Fatal("tree should not be nil")
	}
	if d.resultTable == nil {
		t.Fatal("result table should not be nil")
	}
}

func TestBuildDesignerSQL(t *testing.T) {
	sqlText, err := buildDesignerSQL("create-table", "users", "id", "INTEGER", "", "", true, true, false)
	if err != nil {
		t.Fatalf("build sql: %v", err)
	}
	if sqlText == "" {
		t.Fatal("empty sql")
	}
}

func TestBuildConfigFromForm(t *testing.T) {
	cfg, saveAs, err := buildConfigFromForm("sqlite", "/tmp/app.db", "", "10s", "dev")
	if err != nil {
		t.Fatalf("build config: %v", err)
	}
	if !cfg.Plain {
		t.Fatal("sqlite should be plain")
	}
	if saveAs != "dev" {
		t.Fatalf("saveAs=%q", saveAs)
	}
}

func TestColumnWidthBounds(t *testing.T) {
	a := test.NewApp()
	defer a.Quit()
	w := a.NewWindow("test")
	d := newDesktop(a, w, "")
	d.resultHeaders = []string{"id", "name"}
	d.resultRows = [][]string{
		{"1", "alice"},
		{"2", "a very very very very very very very very very very very very long name"},
	}
	if got := d.columnWidth(0); got < 100 || got > 420 {
		t.Fatalf("col0 width out of range: %v", got)
	}
	if got := d.columnWidth(1); got < 100 || got > 420 {
		t.Fatalf("col1 width out of range: %v", got)
	}
	if d.columnWidth(1) <= d.columnWidth(0) {
		t.Fatalf("name column width should be larger")
	}
}

func TestCellValueAt(t *testing.T) {
	a := test.NewApp()
	defer a.Quit()

	d := newDesktop(a, a.NewWindow("test"), "")
	d.resultHeaders = []string{"id", "name"}
	d.resultRows = [][]string{{"1", "alice"}}
	v, ok := d.cellValueAt(widget.TableCellID{Row: 0, Col: 1})
	if !ok || v != "alice" {
		t.Fatalf("value=%q ok=%v", v, ok)
	}
	if _, ok := d.cellValueAt(widget.TableCellID{Row: 10, Col: 1}); ok {
		t.Fatal("out-of-range should return false")
	}
}

func TestCompactText(t *testing.T) {
	got := compactText("abcdefghijklmnopqrstuvwxyz", 10)
	if got != "abcdefg..." {
		t.Fatalf("got=%q", got)
	}
}
