package bobgui

import (
	"os"
	"path/filepath"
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

func TestRenderCompareRows(t *testing.T) {
	// Nil and closed views render nothing.
	var nilWindow *Window
	if nilWindow.RenderCompareRows() != nil {
		t.Fatal("nil window must render no rows")
	}
	empty := NewWindow()
	if empty.RenderCompareRows() != nil {
		t.Fatal("closed view must render no rows")
	}
	// Identical buffers render one unflagged same row.
	same := NewWindow()
	same.AddDocument(editor.NewDocument(1, "a.txt", &textBackend{text: "a"}))
	same.AddDocument(editor.NewDocument(2, "b.txt", &textBackend{text: "a"}))
	if _, ok := same.ShowCompareDocuments(); !ok {
		t.Fatal("identical Show must run")
	}
	if rows := same.RenderCompareRows(); len(rows) != 1 || rows[0] != (CompareRenderRow{Left: "a", Right: "a"}) {
		t.Fatalf("identical render must carry both cells unflagged: %+v", rows)
	}
	// Differing buffers project left/right cells with the cursor flagged.
	w := NewWindow()
	w.AddDocument(editor.NewDocument(1, "a.txt", &textBackend{text: "a\nb"}))
	w.AddDocument(editor.NewDocument(2, "b.txt", &textBackend{text: "a\nx"}))
	if _, ok := w.ShowCompareDocuments(); !ok {
		t.Fatal("differing Show must run")
	}
	rows := w.RenderCompareRows()
	if len(rows) != 3 {
		t.Fatalf("differing render must project 3 rows: %+v", rows)
	}
	if rows[0] != (CompareRenderRow{Left: "a", Right: "a"}) {
		t.Fatalf("same row must fill both cells: %+v", rows[0])
	}
	if rows[1] != (CompareRenderRow{Left: "b", Changed: true, Current: true}) {
		t.Fatalf("cursor row must flag changed + current: %+v", rows[1])
	}
	if rows[2] != (CompareRenderRow{Right: "x", Changed: true}) {
		t.Fatalf("add row must fill right only: %+v", rows[2])
	}
	// Cursor moves re-flag with no refresh call; output is isolated.
	if !w.NextCompareDifference() {
		t.Fatal("Next must step to the second change")
	}
	if rows := w.RenderCompareRows(); rows[1].Current || !rows[2].Current {
		t.Fatalf("cursor flag must follow the view: %+v", rows)
	}
	rows[2].Right = "mutated"
	if w.RenderCompareRows()[2].Right != "x" {
		t.Fatal("render must survive caller mutation")
	}
}

func TestCompareViewRefreshOnClose(t *testing.T) {
	// Closing with no open view changes nothing.
	q := NewWindow()
	q.AddDocument(editor.NewDocument(1, "a.txt", &textBackend{text: "a"}))
	q.AddDocument(editor.NewDocument(2, "b.txt", &textBackend{text: "a\nb"}))
	q.CloseActiveDocument()
	if q.IsCompareVisible() || q.RenderCompareRows() != nil {
		t.Fatal("close with no open view must stay closed")
	}
	// An open view re-diffs when the active doc closes.
	w := NewWindow()
	w.AddDocument(editor.NewDocument(1, "a.txt", &textBackend{text: "a"}))
	w.AddDocument(editor.NewDocument(2, "b.txt", &textBackend{text: "a\nb"}))
	w.AddDocument(editor.NewDocument(3, "c.txt", &textBackend{text: "a\nc"}))
	if _, ok := w.ShowCompareDocuments(); !ok {
		t.Fatal("Show must run on three docs")
	}
	w.CloseActiveDocument()
	if !w.IsCompareVisible() {
		t.Fatal("close must re-diff while two docs remain")
	}
	rows := w.RenderCompareRows()
	if len(rows) != 3 || rows[0] != (CompareRenderRow{Left: "a", Right: "a"}) ||
		rows[1] != (CompareRenderRow{Left: "b", Changed: true, Current: true}) ||
		rows[2] != (CompareRenderRow{Right: "c", Changed: true}) {
		t.Fatalf("re-diff must show B vs C parked on Del b: %+v", rows)
	}
	// A backend-less survivor hides the view instead of stale rows.
	h := NewWindow()
	h.AddDocument(editor.NewDocument(1, "a.txt", &textBackend{text: "a"}))
	h.AddDocument(editor.NewDocument(2, "b.txt", &textBackend{text: "a\nb"}))
	h.AddDocument(editor.NewDocument(3, "d.txt", nil))
	if _, ok := h.ShowCompareDocuments(); !ok {
		t.Fatal("Show must run against the backed pair")
	}
	h.CloseActiveDocument()
	if h.IsCompareVisible() || h.RenderCompareRows() != nil {
		t.Fatal("backend-less re-diff must hide the view")
	}
	// Closing to one document hides the view.
	w.CloseAllDocuments()
	if w.IsCompareVisible() || w.RenderCompareRows() != nil {
		t.Fatal("close-all must hide the view")
	}
	// Reload re-diffs the open view against fresh disk content.
	root := t.TempDir()
	f1 := filepath.Join(root, "r1.txt")
	f2 := filepath.Join(root, "r2.txt")
	os.WriteFile(f1, []byte("a"), 0o644)
	os.WriteFile(f2, []byte("a\nb"), 0o644)
	v := NewWindow()
	if _, err := v.OpenDecodedFile(1, f1, &textBackend{}); err != nil {
		t.Fatal(err)
	}
	if _, err := v.OpenDecodedFile(2, f2, &textBackend{}); err != nil {
		t.Fatal(err)
	}
	if _, ok := v.ShowCompareDocuments(); !ok {
		t.Fatal("Show must run on two files")
	}
	os.WriteFile(f1, []byte("a\nx"), 0o644)
	if !v.ReloadActiveDocument() {
		t.Fatal("Reload must run")
	}
	rows = v.RenderCompareRows()
	if len(rows) != 3 || rows[1] != (CompareRenderRow{Left: "x", Changed: true, Current: true}) ||
		rows[2] != (CompareRenderRow{Right: "b", Changed: true}) {
		t.Fatalf("reload must re-diff parked on Del x: %+v", rows)
	}
}
