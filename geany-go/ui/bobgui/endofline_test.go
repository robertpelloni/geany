package bobgui

import (
	"testing"

	"github.com/geany/geany-go/ui"
)

func TestEditorEndOfLineRoundTrip(t *testing.T) {
	var w ui.EditorWidget = NewEditorWidget()
	if w.IsEndOfLineVisible() {
		t.Fatal("end of line must default hidden")
	}
	w.ShowEndOfLine(true)
	if !w.IsEndOfLineVisible() {
		t.Fatal("end of line write must read back")
	}
	w.ShowEndOfLine(false)
	if w.IsEndOfLineVisible() {
		t.Fatal("end of line hide must read back")
	}
}
