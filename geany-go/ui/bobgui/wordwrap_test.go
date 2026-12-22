package bobgui

import (
	"testing"

	"github.com/geany/geany-go/ui"
)

func TestEditorWordWrapRoundTrip(t *testing.T) {
	var w ui.EditorWidget = NewEditorWidget()
	if w.IsWordWrapEnabled() {
		t.Fatal("word wrap must default off")
	}
	w.SetWordWrap(true)
	if !w.IsWordWrapEnabled() {
		t.Fatal("word wrap write must read back")
	}
	w.SetWordWrap(false)
	if w.IsWordWrapEnabled() {
		t.Fatal("word wrap disable must read back")
	}
}
