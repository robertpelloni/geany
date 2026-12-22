package bobgui

import (
	"testing"

	"github.com/geany/geany-go/ui"
)

func TestEditorIndentGuidelineRoundTrip(t *testing.T) {
	var w ui.EditorWidget = NewEditorWidget()
	if w.IsIndentGuidelineVisible() {
		t.Fatal("indent guideline must default hidden")
	}
	w.ShowIndentGuideline(true)
	if !w.IsIndentGuidelineVisible() {
		t.Fatal("indent guideline write must read back")
	}
	w.ShowIndentGuideline(false)
	if w.IsIndentGuidelineVisible() {
		t.Fatal("indent guideline hide must read back")
	}
}
