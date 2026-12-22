package bobgui

import (
	"testing"

	"github.com/geany/geany-go/editor"
)

func TestHideSelectedLinesActiveDocument(t *testing.T) {
	// Nil window, empty window, and backend-less doc hide nothing.
	var nilWindow *Window
	if nilWindow.HideSelectedLinesActiveDocument() {
		t.Fatal("nil window must hide nothing")
	}
	if nilWindow.ShowAllLinesActiveDocument() {
		t.Fatal("nil window must show nothing")
	}
	w := NewWindow()
	if w.HideSelectedLinesActiveDocument() {
		t.Fatal("empty window must hide nothing")
	}
	if w.ShowAllLinesActiveDocument() {
		t.Fatal("empty window must show nothing")
	}
	w.AddDocument(editor.NewDocument(1, "bare.txt", nil))
	if w.HideSelectedLinesActiveDocument() {
		t.Fatal("backend-less doc must hide nothing")
	}
	// A span across lines 1-2 hides both; line 3 stays visible.
	v := NewWindow()
	backend := &textBackend{text: "a\nb\nc"}
	v.AddDocument(editor.NewDocument(2, "t.txt", backend))
	backend.SetSelection(0, 3)
	if !v.HideSelectedLinesActiveDocument() {
		t.Fatal("hide must report a hide")
	}
	doc := v.GetActiveDocument()
	if !doc.IsLineHidden(1) || !doc.IsLineHidden(2) || doc.IsLineHidden(3) {
		t.Fatalf("lines 1-2 must hide, line 3 must not: %v", doc.HiddenLines())
	}
	// Reversed selections normalize to the same lines.
	fresh := NewWindow()
	fresh.AddDocument(editor.NewDocument(3, "u.txt", &textBackend{text: "a\nb\nc"}))
	fresh.GetActiveDocument().Backend.SetSelection(3, 0)
	if !fresh.HideSelectedLinesActiveDocument() {
		t.Fatal("reversed hide must report a hide")
	}
	fdoc := fresh.GetActiveDocument()
	if !fdoc.IsLineHidden(1) || !fdoc.IsLineHidden(2) || fdoc.IsLineHidden(3) {
		t.Fatalf("reversed hide must match: %v", fdoc.HiddenLines())
	}
	// An empty selection hides the caret's single line.
	empty := NewWindow()
	empty.AddDocument(editor.NewDocument(4, "e.txt", &textBackend{text: "a\nb\nc"}))
	empty.GetActiveDocument().Backend.SetSelection(0, 0)
	if !empty.HideSelectedLinesActiveDocument() {
		t.Fatal("collapsed hide must report a hide")
	}
	edoc := empty.GetActiveDocument()
	if !edoc.IsLineHidden(1) || edoc.IsLineHidden(2) {
		t.Fatalf("collapsed hide must pin line 1: %v", edoc.HiddenLines())
	}
	// Show-all reveals everything, backend or not.
	if !v.ShowAllLinesActiveDocument() {
		t.Fatal("show-all must report a show")
	}
	if len(doc.HiddenLines()) != 0 {
		t.Fatalf("show-all must reveal all: %v", doc.HiddenLines())
	}
	if !w.ShowAllLinesActiveDocument() {
		t.Fatal("backend-less show-all must still report a show")
	}
}

func TestViewMenuItems(t *testing.T) {
	// Nil window and nil bar yield no menu.
	var nilWindow *Window
	if nilWindow.AddViewMenu(&MenuBar{}) != nil {
		t.Fatal("nil window must yield no menu")
	}
	w := NewWindow()
	if w.AddViewMenu(nil) != nil {
		t.Fatal("nil bar must yield no menu")
	}
	// The menu holds Hide Selected Lines and Show All Lines in order;
	// both are unbound, so no labels show. On an empty window they run
	// and safely do nothing.
	menu := w.AddViewMenu(&MenuBar{})
	if menu == nil {
		t.Fatal("menu must be created")
	}
	items := menu.Items()
	if len(items) != 2 || items[0].Title != "Hide Selected Lines" || items[1].Title != "Show All Lines" {
		t.Fatalf("View menu must hold Hide Selected Lines, Show All Lines: %+v", items)
	}
	if items[0].Shortcut != "" || items[1].Shortcut != "" {
		t.Fatalf("unbound View items must show no labels: %+v", items)
	}
	for _, title := range []string{"Hide Selected Lines", "Show All Lines"} {
		if !menu.Invoke(title) {
			t.Fatalf("Invoke(%q) must run its action", title)
		}
	}
	// Menu-driven hide and show round-trip on a live buffer.
	backend := &textBackend{text: "a\nb\nc"}
	w.AddDocument(editor.NewDocument(1, "t.txt", backend))
	backend.SetSelection(0, 3)
	if !menu.Invoke("Hide Selected Lines") {
		t.Fatal("menu hide must run")
	}
	doc := w.GetActiveDocument()
	if !doc.IsLineHidden(1) || !doc.IsLineHidden(2) || doc.IsLineHidden(3) {
		t.Fatalf("menu hide must hide lines 1-2: %v", doc.HiddenLines())
	}
	if !menu.Invoke("Show All Lines") {
		t.Fatal("menu show-all must run")
	}
	if len(doc.HiddenLines()) != 0 {
		t.Fatalf("menu show-all must reveal all: %v", doc.HiddenLines())
	}
}
