package bobgui

import (
	"testing"

	"github.com/geany/geany-go/editor"
)

func TestNextPreviousTab(t *testing.T) {
	// Nil, empty, and single-doc windows move nowhere.
	var nilWindow *Window
	if nilWindow.NextTab() || nilWindow.PreviousTab() {
		t.Fatal("nil window must move nowhere")
	}
	w := NewWindow()
	if w.NextTab() || w.PreviousTab() {
		t.Fatal("empty window must move nowhere")
	}
	w.AddDocument(editor.NewDocument(1, "a.txt", &textBackend{text: "AAA"}))
	if w.NextTab() || w.PreviousTab() {
		t.Fatal("single-doc window must move nowhere")
	}
	// Three docs cycle forward with wraparound and summary follow.
	w.AddDocument(editor.NewDocument(2, "b.txt", &textBackend{text: "b b"}))
	w.AddDocument(editor.NewDocument(3, "c.txt", &textBackend{text: "C"}))
	if !w.NextTab() || w.ActiveDocumentIndex() != 1 {
		t.Fatal("next must report a move to 1")
	}
	if got := w.GetActiveDocument(); got == nil || got.FileName != "b.txt" {
		t.Fatalf("next must activate b: %+v", got)
	}
	if text := w.statusBar.SummaryText(); text != "Words 2, Chars 3" {
		t.Fatalf("next must follow with the new summary: %q", text)
	}
	if !w.NextTab() || w.ActiveDocumentIndex() != 2 {
		t.Fatal("next must report a move to 2")
	}
	if !w.NextTab() || w.ActiveDocumentIndex() != 0 {
		t.Fatal("next must wrap to 0")
	}
	if got := w.GetActiveDocument(); got == nil || got.FileName != "a.txt" {
		t.Fatalf("wrap must activate a: %+v", got)
	}
	// Backward from the first tab wraps to the last.
	if !w.PreviousTab() || w.ActiveDocumentIndex() != 2 {
		t.Fatal("previous must wrap to 2")
	}
	if !w.PreviousTab() || w.ActiveDocumentIndex() != 1 {
		t.Fatal("previous must report a move to 1")
	}
	// Menu-driven moves run through the same ops.
	menu := w.AddViewMenu(&MenuBar{})
	if !menu.Invoke("Next Tab") || w.ActiveDocumentIndex() != 2 {
		t.Fatal("menu next must run and move to 2")
	}
	if !menu.Invoke("Previous Tab") || w.ActiveDocumentIndex() != 1 {
		t.Fatal("menu previous must run and move to 1")
	}
}
