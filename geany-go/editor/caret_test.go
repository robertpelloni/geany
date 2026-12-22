package editor

import "testing"

func TestLineColOffsetTable(t *testing.T) {
	for _, tc := range []struct {
		text string
		line int
		col  int
		want int
	}{
		{"ab\ncde", 2, 3, 5},
		{"ab\ncde", 1, 1, 0},
		{"ab\ncde", 9, 1, 6},
		{"ab\ncde", 2, 99, 6},
		{"ab\ncde", 0, 0, 0},
		{"", 1, 1, 0},
		{"", 5, 5, 0},
	} {
		if got := LineColOffset(tc.text, tc.line, tc.col); got != tc.want {
			t.Fatalf("LineColOffset(%q, %d, %d) = %d, want %d", tc.text, tc.line, tc.col, got, tc.want)
		}
	}
}

func TestOffsetLineTable(t *testing.T) {
	for _, tc := range []struct {
		text   string
		offset int
		want   int
	}{
		{"ab\ncde", 0, 1},
		{"ab\ncde", 2, 1},
		{"ab\ncde", 3, 2},
		{"ab\ncde", 6, 2},
		{"ab\ncde", 99, 2},
		{"ab\ncde", -1, 1},
		{"", 0, 1},
		{"", 7, 1},
	} {
		if got := OffsetLine(tc.text, tc.offset); got != tc.want {
			t.Fatalf("OffsetLine(%q, %d) = %d, want %d", tc.text, tc.offset, got, tc.want)
		}
	}
}

func TestDocumentGotoLine(t *testing.T) {
	backend := &stubBackend{text: "ab\ncde"}
	doc := NewDocument(1, "t.txt", backend)
	if !doc.GotoLine(2, 3) {
		t.Fatal("GotoLine must report the move")
	}
	if got := backend.GetCursorPos(); got != 5 {
		t.Fatalf("cursor wrong: %d", got)
	}
	// Clamped targets still move and still report.
	if !doc.GotoLine(9, 99) {
		t.Fatal("clamped GotoLine must report the move")
	}
	if got := backend.GetText(); got != "ab\ncde" {
		t.Fatalf("GotoLine must not alter text: %q", got)
	}
	// Nil document and nil backend report false and change nothing.
	var nilDoc *Document
	if nilDoc.GotoLine(1, 1) {
		t.Fatal("nil document must report no move")
	}
	if bare := (&Document{}); bare.GotoLine(2, 3) {
		t.Fatal("nil backend must report no move")
	}
}

func TestDocumentSelectAll(t *testing.T) {
	// Nil document and nil backend select nothing.
	var nilDoc *Document
	if nilDoc.SelectAll() {
		t.Fatal("nil document must select nothing")
	}
	if bare := (&Document{}); bare.SelectAll() {
		t.Fatal("nil backend must select nothing")
	}
	// Live buffer selects from origin to end in byte offsets.
	backend := &stubBackend{text: "ab\ncde"}
	doc := NewDocument(1, "t.txt", backend)
	if !doc.SelectAll() {
		t.Fatal("SelectAll must report the selection")
	}
	if start, end := backend.GetSelection(); start != 0 || end != 6 {
		t.Fatalf("selection must span the buffer: (%d, %d)", start, end)
	}
	if got := backend.GetText(); got != "ab\ncde" {
		t.Fatalf("SelectAll must not alter text: %q", got)
	}
	// Empty buffers still report a degenerate selection.
	empty := &stubBackend{}
	if !NewDocument(2, "e.txt", empty).SelectAll() {
		t.Fatal("empty SelectAll must report the selection")
	}
	if start, end := empty.GetSelection(); start != 0 || end != 0 {
		t.Fatalf("empty selection must be degenerate: (%d, %d)", start, end)
	}
}

func TestDocumentDeleteSelection(t *testing.T) {
	// Nil document and nil backend delete nothing.
	var nilDoc *Document
	if nilDoc.DeleteSelection() {
		t.Fatal("nil document must delete nothing")
	}
	if bare := (&Document{}); bare.DeleteSelection() {
		t.Fatal("nil backend must delete nothing")
	}
	// A forward selection deletes and collapses the caret.
	backend := &stubBackend{text: "abcdef"}
	doc := NewDocument(1, "t.txt", backend)
	backend.SetSelection(2, 4)
	if !doc.DeleteSelection() {
		t.Fatal("DeleteSelection must report the delete")
	}
	if got := backend.GetText(); got != "abef" {
		t.Fatalf("selected range must delete: %q", got)
	}
	if got := backend.GetCursorPos(); got != 2 {
		t.Fatalf("caret must collapse to the range start: %d", got)
	}
	// Reversed selections normalize to the same result.
	backend.SetText("abcdef")
	backend.SetSelection(4, 2)
	if !doc.DeleteSelection() {
		t.Fatal("reversed DeleteSelection must report the delete")
	}
	if got := backend.GetText(); got != "abef" {
		t.Fatalf("reversed selection must delete the same range: %q", got)
	}
	// Empty selections change no text but still collapse and report.
	backend.SetSelection(3, 3)
	if !doc.DeleteSelection() {
		t.Fatal("empty DeleteSelection must still report")
	}
	if got := backend.GetText(); got != "abef" {
		t.Fatalf("empty selection must change no text: %q", got)
	}
	if got := backend.GetCursorPos(); got != 3 {
		t.Fatalf("empty selection must collapse the caret: %d", got)
	}
}

func TestDocumentSelectionSummary(t *testing.T) {
	// Nil document and nil backend report zeros.
	var nilDoc *Document
	if got := nilDoc.SelectionSummary(); got != (Summary{}) {
		t.Fatalf("nil document must report zeros: %+v", got)
	}
	if got := (&Document{}).SelectionSummary(); got != (Summary{}) {
		t.Fatalf("nil backend must report zeros: %+v", got)
	}
	// Forward, reversed, and empty selections tally the same span.
	backend := &stubBackend{text: "abcdef"}
	doc := NewDocument(1, "t.txt", backend)
	backend.SetSelection(2, 4)
	if got, want := doc.SelectionSummary(), (Summary{Bytes: 2, Chars: 2, Words: 1, Lines: 1}); got != want {
		t.Fatalf("selection summary wrong: %+v, want %+v", got, want)
	}
	backend.SetSelection(4, 2)
	if got, want := doc.SelectionSummary(), (Summary{Bytes: 2, Chars: 2, Words: 1, Lines: 1}); got != want {
		t.Fatalf("reversed summary must match: %+v, want %+v", got, want)
	}
	backend.SetSelection(3, 3)
	if got := doc.SelectionSummary(); got != (Summary{}) {
		t.Fatalf("empty selection must report zeros: %+v", got)
	}
	if got := backend.GetText(); got != "abcdef" {
		t.Fatalf("summary must not alter text: %q", got)
	}
}
