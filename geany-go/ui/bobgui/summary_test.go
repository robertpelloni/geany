package bobgui

import (
	"strings"
	"testing"

	"github.com/geany/geany-go/editor"
	"github.com/geany/geany-go/search"
)

func TestStatusBarSummaryRoundtrip(t *testing.T) {
	sb := NewStatusBar()
	if got := sb.SummaryText(); got != "Words 0, Chars 0" {
		t.Fatalf("fresh bar must summarize zeros: %q", got)
	}
	sb.SetSummary(editor.Summary{Words: 4, Chars: 24})
	if got := sb.SummaryText(); got != "Words 4, Chars 24" {
		t.Fatalf("stored summary wrong: %q", got)
	}
	// The position readout keeps its shape with summary state stored.
	if got := sb.GetText(); !strings.Contains(got, "Ln 1, Col 1") {
		t.Fatalf("GetText must keep its format: %q", got)
	}
	// Nil bar stays safe and reads zeros.
	var nilBar *StatusBar
	nilBar.SetSummary(editor.Summary{Words: 1, Chars: 1}) // must not panic
	if got := nilBar.SummaryText(); got != "Words 0, Chars 0" {
		t.Fatalf("nil bar must read zeros: %q", got)
	}
}

func TestWindowRefreshSummary(t *testing.T) {
	w := NewWindow()
	w.RefreshSummary() // no documents: zeros
	if got := w.statusBar.SummaryText(); got != "Words 0, Chars 0" {
		t.Fatalf("empty window must refresh zeros: %q", got)
	}
	// A document with no backend text summarizes to zeros through the
	// backend's nil guards, exercising the doc-to-bar path.
	w.AddDocument(editor.NewDocument(1, "notes.txt", nil))
	w.RefreshSummary()
	if got := w.statusBar.SummaryText(); got != "Words 0, Chars 0" {
		t.Fatalf("backend-less doc must refresh zeros: %q", got)
	}
	// Overwriting the bar directly still sticks until the next refresh.
	w.statusBar.SetSummary(editor.Summary{Words: 9, Chars: 99})
	if got := w.statusBar.SummaryText(); got != "Words 9, Chars 99" {
		t.Fatalf("direct SetSummary must stick: %q", got)
	}
	var nilWindow *Window
	nilWindow.RefreshSummary() // must not panic
}

func TestStatusBarSelectionRoundtrip(t *testing.T) {
	sb := NewStatusBar()
	if got := sb.SelectionText(); got != "Sel 0 words, 0 chars" {
		t.Fatalf("fresh bar must read empty selection: %q", got)
	}
	sb.SetSelection(editor.Summary{Words: 2, Chars: 7})
	if got := sb.SelectionText(); got != "Sel 2 words, 7 chars" {
		t.Fatalf("stored selection wrong: %q", got)
	}
	// Document counts stay independent of the selection readout.
	if got := sb.SummaryText(); got != "Words 0, Chars 0" {
		t.Fatalf("selection must not touch document counts: %q", got)
	}
	// Nil bar stays safe and reads zeros.
	var nilBar *StatusBar
	nilBar.SetSelection(editor.Summary{Words: 1, Chars: 1}) // must not panic
	if got := nilBar.SelectionText(); got != "Sel 0 words, 0 chars" {
		t.Fatalf("nil bar must read zeros: %q", got)
	}
}

func TestWindowRefreshSelection(t *testing.T) {
	w := NewWindow()
	w.RefreshSelection() // no documents: zeros
	if got := w.statusBar.SelectionText(); got != "Sel 0 words, 0 chars" {
		t.Fatalf("empty window must refresh zeros: %q", got)
	}
	// Live buffer pushes its selected span into the bar and clears it
	// again once the selection collapses.
	v := NewWindow()
	backend := &textBackend{text: "ab cd"}
	v.AddDocument(editor.NewDocument(2, "t.txt", backend))
	backend.SetSelection(0, 2)
	v.RefreshSelection()
	if got := v.statusBar.SelectionText(); got != "Sel 1 words, 2 chars" {
		t.Fatalf("selection refresh wrong: %q", got)
	}
	backend.SetSelection(1, 1)
	v.RefreshSelection()
	if got := v.statusBar.SelectionText(); got != "Sel 0 words, 0 chars" {
		t.Fatalf("collapsed selection must refresh zeros: %q", got)
	}
	var nilWindow *Window
	nilWindow.RefreshSelection() // must not panic
}

func TestCaretPositionRefresh(t *testing.T) {
	// A fresh bar sits at the origin.
	w := NewWindow()
	if got := w.statusBar.GetText(); !strings.Contains(got, "Ln 1, Col 1") {
		t.Fatalf("fresh bar must sit at the origin: %q", got)
	}
	var nilWindow *Window
	nilWindow.RefreshPosition() // must not panic
	// Goto parks the readout on the caret.
	v := NewWindow()
	backend := &textBackend{text: "ab\ncde"}
	v.AddDocument(editor.NewDocument(1, "t.txt", backend))
	if !v.GotoActiveLine(2, 3) {
		t.Fatal("goto must move")
	}
	if got := v.statusBar.GetText(); !strings.Contains(got, "Ln 2, Col 3") {
		t.Fatalf("goto must refresh the position: %q", got)
	}
	// Find Next parks the caret at the match end.
	backend.SetSelection(0, 0)
	backend.SetCursorPos(0)
	if !v.FindNextActiveDocument("cde", search.SearchFlags{}) {
		t.Fatal("find-next must hit")
	}
	if got := v.statusBar.GetText(); !strings.Contains(got, "Ln 2, Col 4") {
		t.Fatalf("find-next must refresh the position: %q", got)
	}
	// Closing the last doc resets the readout to the origin.
	if !v.CloseActiveDocument() {
		t.Fatal("close must report a close")
	}
	if got := v.statusBar.GetText(); !strings.Contains(got, "Ln 1, Col 1") {
		t.Fatalf("close must reset the position: %q", got)
	}
}
