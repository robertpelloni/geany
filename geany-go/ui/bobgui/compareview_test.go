package bobgui

import (
	"testing"

	"github.com/geany/geany-go/editor"
)

func TestCompareViewOps(t *testing.T) {
	// Nil and empty windows miss everything and stay closed.
	var nilWindow *Window
	if _, ok := nilWindow.ShowCompareDocuments(); ok {
		t.Fatal("nil window must miss Show")
	}
	if nilWindow.CompareRows() != nil || nilWindow.IsCompareVisible() {
		t.Fatal("nil window must report no rows and stay closed")
	}
	if nilWindow.HideCompareDocuments() {
		t.Fatal("nil window must miss Hide")
	}
	if nilWindow.NextCompareDifference() || nilWindow.PreviousCompareDifference() {
		t.Fatal("nil window must not navigate")
	}
	if _, ok := nilWindow.CurrentCompareDifference(); ok {
		t.Fatal("nil window must report no current row")
	}
	empty := NewWindow()
	if _, ok := empty.ShowCompareDocuments(); ok {
		t.Fatal("empty window must miss Show")
	}
	if empty.IsCompareVisible() || empty.CompareRows() != nil {
		t.Fatal("missed Show must leave the view closed and empty")
	}
	// A backend-less peer misses and leaves the view untouched.
	half := NewWindow()
	half.AddDocument(editor.NewDocument(1, "a.txt", &textBackend{text: "a\nb"}))
	half.AddDocument(editor.NewDocument(2, "b.txt", nil))
	if _, ok := half.ShowCompareDocuments(); ok {
		t.Fatal("backend-less pair must miss Show")
	}
	if half.IsCompareVisible() {
		t.Fatal("missed Show must leave the view closed")
	}
	// Identical buffers open a clean view with no cursor.
	same := NewWindow()
	same.AddDocument(editor.NewDocument(1, "a.txt", &textBackend{text: "a"}))
	same.AddDocument(editor.NewDocument(2, "b.txt", &textBackend{text: "a"}))
	rows, ok := same.ShowCompareDocuments()
	if !ok || len(rows) != 1 {
		t.Fatalf("identical Show must report 1 same row: %v, %v", rows, ok)
	}
	if !same.IsCompareVisible() {
		t.Fatal("identical Show must still open the view")
	}
	if _, ok := same.CurrentCompareDifference(); ok {
		t.Fatal("identical view must hold no current row")
	}
	if same.NextCompareDifference() || same.PreviousCompareDifference() {
		t.Fatal("identical view must not navigate")
	}
	if !same.HideCompareDocuments() || same.IsCompareVisible() || same.CompareRows() != nil {
		t.Fatal("Hide must close and drop the script")
	}
	// Differing buffers open the view parked on the first change.
	w := NewWindow()
	w.AddDocument(editor.NewDocument(1, "a.txt", &textBackend{text: "a\nb"}))
	w.AddDocument(editor.NewDocument(2, "b.txt", &textBackend{text: "a\nx"}))
	rows, ok = w.ShowCompareDocuments()
	if !ok || len(rows) != 3 || !w.IsCompareVisible() {
		t.Fatalf("differing Show must open 3 rows: %v, %v", rows, ok)
	}
	if stored := w.CompareRows(); len(stored) != 3 {
		t.Fatalf("CompareRows must snapshot the script: %v", stored)
	} else {
		stored[1].Text = "mutated"
		if w.CompareRows()[1].Text != "b" {
			t.Fatal("CompareRows must survive caller mutation")
		}
	}
	cur, ok := w.CurrentCompareDifference()
	if !ok || cur.Op != editor.DiffDel || cur.Text != "b" {
		t.Fatalf("cursor must park on Del b: %+v, %v", cur, ok)
	}
	if !w.NextCompareDifference() {
		t.Fatal("Next must step to the second change")
	}
	if cur, _ := w.CurrentCompareDifference(); cur.Op != editor.DiffAdd || cur.Text != "x" {
		t.Fatalf("cursor must land on Add x: %+v", cur)
	}
	if w.NextCompareDifference() {
		t.Fatal("Next at the last change must miss parked")
	}
	if !w.PreviousCompareDifference() {
		t.Fatal("Previous must step back to the first change")
	}
	if cur, _ := w.CurrentCompareDifference(); cur.Text != "b" {
		t.Fatalf("cursor must return to Del b: %+v", cur)
	}
	if w.PreviousCompareDifference() {
		t.Fatal("Previous at the first change must miss parked")
	}
	if !w.HideCompareDocuments() || w.IsCompareVisible() || w.CompareRows() != nil {
		t.Fatal("Hide must close and drop the script")
	}
	if _, ok := w.CurrentCompareDifference(); ok {
		t.Fatal("hidden view must hold no cursor")
	}
}
