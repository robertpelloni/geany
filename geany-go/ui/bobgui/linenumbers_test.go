package bobgui

import (
	"testing"

	"github.com/geany/geany-go/ui"
)

func TestEditorLineNumbersRoundTrip(t *testing.T) {
	var w ui.EditorWidget = NewEditorWidget()
	if w.IsLineNumbersVisible() {
		t.Fatal("line numbers must default hidden")
	}
	w.ShowLineNumbers(true)
	if !w.IsLineNumbersVisible() {
		t.Fatal("line numbers write must read back")
	}
	w.ShowLineNumbers(false)
	if w.IsLineNumbersVisible() {
		t.Fatal("line numbers hide must read back")
	}
}
