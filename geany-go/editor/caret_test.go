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

func TestDocumentDeleteForwardChar(t *testing.T) {
	// Nil document and nil backend delete nothing.
	var nilDoc *Document
	if nilDoc.DeleteForwardChar() {
		t.Fatal("nil document must delete nothing")
	}
	if bare := (&Document{}); bare.DeleteForwardChar() {
		t.Fatal("nil backend must delete nothing")
	}
	// A forward selection deletes exactly like DeleteSelection.
	backend := &stubBackend{text: "abcdef"}
	doc := NewDocument(1, "t.txt", backend)
	backend.SetSelection(2, 4)
	if !doc.DeleteForwardChar() {
		t.Fatal("DeleteForwardChar must report the delete")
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
	if !doc.DeleteForwardChar() {
		t.Fatal("reversed DeleteForwardChar must report the delete")
	}
	if got := backend.GetText(); got != "abef" {
		t.Fatalf("reversed selection must delete the same range: %q", got)
	}
	// An empty selection deletes the single char at the caret.
	backend.SetText("abcdef")
	backend.SetSelection(1, 1)
	if !doc.DeleteForwardChar() {
		t.Fatal("empty DeleteForwardChar must report the delete")
	}
	if got := backend.GetText(); got != "acdef" {
		t.Fatalf("caret char must delete: %q", got)
	}
	if got := backend.GetCursorPos(); got != 1 {
		t.Fatalf("caret must stay at the deletion point: %d", got)
	}
	// A \r\n pair at the caret deletes as one unit.
	backend.SetText("a\r\nb")
	backend.SetSelection(1, 1)
	if !doc.DeleteForwardChar() {
		t.Fatal("crlf DeleteForwardChar must report the delete")
	}
	if got := backend.GetText(); got != "ab" {
		t.Fatalf("crlf pair must delete together: %q", got)
	}
	// A multibyte rune deletes whole, never a bare byte.
	backend.SetText("a\xc3\xa9x")
	backend.SetSelection(1, 1)
	if !doc.DeleteForwardChar() {
		t.Fatal("rune DeleteForwardChar must report the delete")
	}
	if got := backend.GetText(); got != "ax" {
		t.Fatalf("rune must delete whole: %q", got)
	}
	// An undecodable byte still deletes as one byte.
	backend.SetText("a\xffb")
	backend.SetSelection(1, 1)
	if !doc.DeleteForwardChar() {
		t.Fatal("invalid-byte DeleteForwardChar must report the delete")
	}
	if got := backend.GetText(); got != "ab" {
		t.Fatalf("invalid byte must delete as one byte: %q", got)
	}
	// End of buffer parks the caret and still reports.
	backend.SetText("ab")
	backend.SetSelection(9, 9)
	if !doc.DeleteForwardChar() {
		t.Fatal("eof DeleteForwardChar must still report")
	}
	if got := backend.GetText(); got != "ab" {
		t.Fatalf("eof delete must change no text: %q", got)
	}
	if got := backend.GetCursorPos(); got != 2 {
		t.Fatalf("eof delete must park at the end: %d", got)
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

func TestDocumentBeginEndSelect(t *testing.T) {
	// Nil document and nil backend arm/select nothing.
	var nilDoc *Document
	if nilDoc.BeginSelect() {
		t.Fatal("nil document must arm nothing")
	}
	if nilDoc.EndSelect() {
		t.Fatal("nil document must select nothing")
	}
	if bare := (&Document{}); bare.BeginSelect() {
		t.Fatal("nil backend must arm nothing")
	}
	if bare := (&Document{}); bare.EndSelect() {
		t.Fatal("nil backend must select nothing")
	}
	// Ending with no anchor selects nothing and changes nothing.
	backend := &stubBackend{text: "abcdef"}
	doc := NewDocument(1, "t.txt", backend)
	if doc.EndSelect() {
		t.Fatal("unanchored EndSelect must report no selection")
	}
	if start, end := backend.GetSelection(); start != 0 || end != 0 {
		t.Fatalf("unanchored end must change nothing: (%d, %d)", start, end)
	}
	// Begin arms the caret; End selects anchor to caret.
	backend.SetCursorPos(1)
	if !doc.BeginSelect() {
		t.Fatal("BeginSelect must report the arming")
	}
	backend.SetCursorPos(4)
	if !doc.EndSelect() {
		t.Fatal("EndSelect must report the selection")
	}
	if start, end := backend.GetSelection(); start != 1 || end != 4 {
		t.Fatalf("selection must span anchor to caret: (%d, %d)", start, end)
	}
	if got := backend.GetText(); got != "abcdef" {
		t.Fatalf("begin/end must not alter text: %q", got)
	}
	// Reversed ranges store anchor-first so direction stays visible.
	backend.SetCursorPos(6)
	if !doc.BeginSelect() {
		t.Fatal("re-arm must report the arming")
	}
	backend.SetCursorPos(2)
	if !doc.EndSelect() {
		t.Fatal("reversed EndSelect must report the selection")
	}
	if start, end := backend.GetSelection(); start != 6 || end != 2 {
		t.Fatalf("reversed selection must keep anchor first: (%d, %d)", start, end)
	}
	// The anchor stays armed: ending again re-extends from it.
	backend.SetCursorPos(5)
	if !doc.EndSelect() {
		t.Fatal("repeat EndSelect must report the selection")
	}
	if start, end := backend.GetSelection(); start != 6 || end != 5 {
		t.Fatalf("repeat end must re-extend from the anchor: (%d, %d)", start, end)
	}
}

func TestMatchBraceTable(t *testing.T) {
	for _, tc := range []struct {
		text   string
		offset int
		want   int
		ok     bool
	}{
		{"(ab)", 0, 3, true},
		{"(ab)", 4, 0, true},
		{"((a))", 0, 4, true},
		{"((a))", 1, 3, true},
		{"((a))", 5, 0, true},
		{"()", 0, 1, true},
		{"()", 2, 0, true},
		{"[x]", 0, 2, true},
		{"[x]", 3, 0, true},
		{"{x}", 0, 2, true},
		{"(ab)", 2, -1, false},
		{"(", 0, -1, false},
		{"(]", 0, -1, false},
		{"ab", 1, -1, false},
		{"", 0, -1, false},
		{"(ab)", 99, -1, false},
		{"(ab)", -1, -1, false},
	} {
		if got, ok := MatchBrace(tc.text, tc.offset); got != tc.want || ok != tc.ok {
			t.Fatalf("MatchBrace(%q, %d) = (%d, %v), want (%d, %v)", tc.text, tc.offset, got, ok, tc.want, tc.ok)
		}
	}
}

func TestDocumentGotoMatchingBrace(t *testing.T) {
	// Nil document and nil backend move nothing.
	var nilDoc *Document
	if nilDoc.GotoMatchingBrace() {
		t.Fatal("nil document must report no move")
	}
	if bare := (&Document{}); bare.GotoMatchingBrace() {
		t.Fatal("nil backend must report no move")
	}
	// Caret beside an opener jumps forward to the match.
	backend := &stubBackend{text: "(ab)"}
	doc := NewDocument(1, "t.txt", backend)
	if !doc.GotoMatchingBrace() {
		t.Fatal("opener must report the move")
	}
	if got := backend.GetCursorPos(); got != 3 {
		t.Fatalf("cursor must land on the match: %d", got)
	}
	// Caret past the end falls back to the closer and jumps back.
	backend.SetCursorPos(4)
	if !doc.GotoMatchingBrace() {
		t.Fatal("closer must report the move")
	}
	if got := backend.GetCursorPos(); got != 0 {
		t.Fatalf("cursor must land on the opener: %d", got)
	}
	// Caret beside no brace (or an unmatched one) misses in place.
	backend.SetCursorPos(2)
	if doc.GotoMatchingBrace() {
		t.Fatal("non-brace caret must report no move")
	}
	if got := backend.GetCursorPos(); got != 2 {
		t.Fatalf("miss must leave the caret: %d", got)
	}
	lonely := &stubBackend{text: "(ab", cursor: 0}
	ldoc := NewDocument(2, "u.txt", lonely)
	if ldoc.GotoMatchingBrace() {
		t.Fatal("unmatched brace must report no move")
	}
	if got := lonely.GetCursorPos(); got != 0 {
		t.Fatalf("unmatched miss must leave the caret: %d", got)
	}
	if got := backend.GetText(); got != "(ab)" {
		t.Fatalf("brace jumps must not alter text: %q", got)
	}
}
