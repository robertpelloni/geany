package bobgui

import (
	"testing"

	"github.com/geany/geany-go/editor"
)

func TestCompareActiveDocumentWithNext(t *testing.T) {
	// Nil and empty windows miss.
	var nilWindow *Window
	if rows, ok := nilWindow.CompareActiveDocumentWithNext(); ok || rows != nil {
		t.Fatalf("nil window must miss: %v, %v", rows, ok)
	}
	if rows, ok := NewWindow().CompareActiveDocumentWithNext(); ok || rows != nil {
		t.Fatalf("empty window must miss: %v, %v", rows, ok)
	}
	// A single document has no pair.
	single := NewWindow()
	single.AddDocument(editor.NewDocument(1, "a.txt", &textBackend{text: "a"}))
	if rows, ok := single.CompareActiveDocumentWithNext(); ok || rows != nil {
		t.Fatalf("single doc must miss: %v, %v", rows, ok)
	}
	// A backend-less peer fails closed.
	half := NewWindow()
	half.AddDocument(editor.NewDocument(1, "a.txt", &textBackend{text: "a"}))
	half.AddDocument(editor.NewDocument(2, "b.txt", nil))
	if rows, ok := half.CompareActiveDocumentWithNext(); ok || rows != nil {
		t.Fatalf("backend-less pair must miss: %v, %v", rows, ok)
	}
	// Identical buffers report all-Same equality, not a miss.
	same := NewWindow()
	same.AddDocument(editor.NewDocument(1, "a.txt", &textBackend{text: "a\nb"}))
	same.AddDocument(editor.NewDocument(2, "b.txt", &textBackend{text: "a\nb"}))
	rows, ok := same.CompareActiveDocumentWithNext()
	if !ok || !editor.DiffClean(rows) || len(rows) != 2 {
		t.Fatalf("identical pair must report 2 same rows: %v, %v", rows, ok)
	}
	// Differing buffers report the del/add pair around the survivor.
	diff := NewWindow()
	diff.AddDocument(editor.NewDocument(1, "a.txt", &textBackend{text: "a\nb\nc"}))
	diff.AddDocument(editor.NewDocument(2, "b.txt", &textBackend{text: "a\nx\nc"}))
	rows, ok = diff.CompareActiveDocumentWithNext()
	if !ok {
		t.Fatal("differing pair must compare")
	}
	changed := editor.DiffChanged(rows)
	if len(changed) != 2 || changed[0].Op != editor.DiffDel || changed[0].Text != "b" || changed[1].Op != editor.DiffAdd || changed[1].Text != "x" {
		t.Fatalf("changed rows wrong: %+v", changed)
	}
	if diffText := diff.GetActiveDocument().Backend.GetText(); diffText != "a\nb\nc" {
		t.Fatalf("compare must leave text untouched: %q", diffText)
	}
	// The pair follows the active tab with wraparound.
	wrap := NewWindow()
	wrap.AddDocument(editor.NewDocument(1, "a.txt", &textBackend{text: "a"}))
	wrap.AddDocument(editor.NewDocument(2, "b.txt", &textBackend{text: "b"}))
	wrap.AddDocument(editor.NewDocument(3, "c.txt", &textBackend{text: "c"}))
	if !wrap.SetActiveDocument(2) {
		t.Fatal("SetActiveDocument(2) must run")
	}
	rows, ok = wrap.CompareActiveDocumentWithNext()
	if !ok || len(rows) != 2 || rows[0].Text != "c" || rows[1].Text != "a" {
		t.Fatalf("wrapped pair must diff c vs a: %+v, %v", rows, ok)
	}
}
