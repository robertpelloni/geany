package bobgui

import (
	"testing"

	"github.com/geany/geany-go/ui"
)

func TestEditorWhitespaceRoundTrip(t *testing.T) {
	var w ui.EditorWidget = NewEditorWidget()
	if w.IsWhitespaceVisible() {
		t.Fatal("whitespace must default hidden")
	}
	w.ShowWhitespace(true)
	if !w.IsWhitespaceVisible() {
		t.Fatal("whitespace write must read back")
	}
	w.ShowWhitespace(false)
	if w.IsWhitespaceVisible() {
		t.Fatal("whitespace hide must read back")
	}
}
