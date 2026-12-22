package bobgui

import (
	"testing"

	"github.com/geany/geany-go/editor"
	"github.com/geany/geany-go/search"
)

func TestGotoActiveLine(t *testing.T) {
	// No window, no document: nothing to move.
	var nilWindow *Window
	if nilWindow.GotoActiveLine(2, 3) {
		t.Fatal("nil window must report no move")
	}
	w := NewWindow()
	if w.GotoActiveLine(2, 3) {
		t.Fatal("empty window must report no move")
	}
	// Backend-less documents cannot move either.
	w.AddDocument(editor.NewDocument(1, "bare.txt", nil))
	if w.GotoActiveLine(2, 3) {
		t.Fatal("backend-less doc must report no move")
	}
	if got := w.statusBar.SummaryText(); got != "Words 0, Chars 0" {
		t.Fatalf("failed moves must not touch the bar: %q", got)
	}
}

func TestGotoActiveLineRoundTrip(t *testing.T) {
	w := NewWindow()
	backend := &textBackend{text: "ab\ncde"}
	w.AddDocument(editor.NewDocument(1, "t.txt", backend))
	if !w.GotoActiveLine(2, 3) {
		t.Fatal("live doc must report the move")
	}
	if backend.cursor != 5 {
		t.Fatalf("cursor wrong: %d", backend.cursor)
	}
	// Clamped targets still move and still report.
	if !w.GotoActiveLine(9, 99) {
		t.Fatal("clamped move must report")
	}
	if backend.cursor != len(backend.text) {
		t.Fatalf("clamped cursor must reach end of buffer: %d", backend.cursor)
	}
}

func TestSelectAllActiveDocument(t *testing.T) {
	// No window, no document: nothing to select.
	var nilWindow *Window
	if nilWindow.SelectAllActiveDocument() {
		t.Fatal("nil window must select nothing")
	}
	w := NewWindow()
	if w.SelectAllActiveDocument() {
		t.Fatal("empty window must select nothing")
	}
	// Backend-less documents select nothing either.
	w.AddDocument(editor.NewDocument(1, "bare.txt", nil))
	if w.SelectAllActiveDocument() {
		t.Fatal("backend-less doc must select nothing")
	}
	// Live buffer selects the whole text in byte offsets.
	v := NewWindow()
	backend := &textBackend{text: "ab\ncde"}
	v.AddDocument(editor.NewDocument(2, "t.txt", backend))
	if !v.SelectAllActiveDocument() {
		t.Fatal("live doc must report the selection")
	}
	if start, end := backend.GetSelection(); start != 0 || end != 6 {
		t.Fatalf("selection must span the buffer: (%d, %d)", start, end)
	}
}

func TestDeleteSelectionActiveDocument(t *testing.T) {
	// No window, no document: nothing to delete.
	var nilWindow *Window
	if nilWindow.DeleteSelectionActiveDocument() {
		t.Fatal("nil window must delete nothing")
	}
	w := NewWindow()
	if w.DeleteSelectionActiveDocument() {
		t.Fatal("empty window must delete nothing")
	}
	// Backend-less documents delete nothing either.
	w.AddDocument(editor.NewDocument(1, "bare.txt", nil))
	if w.DeleteSelectionActiveDocument() {
		t.Fatal("backend-less doc must delete nothing")
	}
	// Live buffer deletes the selected range and collapses the caret.
	v := NewWindow()
	backend := &textBackend{text: "abcdef"}
	v.AddDocument(editor.NewDocument(2, "t.txt", backend))
	backend.SetSelection(2, 4)
	if !v.DeleteSelectionActiveDocument() {
		t.Fatal("live doc must report the delete")
	}
	if backend.text != "abef" {
		t.Fatalf("selected range must delete: %q", backend.text)
	}
	if backend.cursor != 2 {
		t.Fatalf("caret must collapse to the range start: %d", backend.cursor)
	}
}

func TestDeleteForwardCharActiveDocument(t *testing.T) {
	// No window, no document, no backend: nothing to delete.
	var nilWindow *Window
	if nilWindow.DeleteForwardCharActiveDocument() {
		t.Fatal("nil window must delete nothing")
	}
	w := NewWindow()
	if w.DeleteForwardCharActiveDocument() {
		t.Fatal("empty window must delete nothing")
	}
	w.AddDocument(editor.NewDocument(1, "bare.txt", nil))
	if w.DeleteForwardCharActiveDocument() {
		t.Fatal("backend-less doc must delete nothing")
	}
	// A selection deletes like DeleteSelection with summary follow.
	v := NewWindow()
	backend := &textBackend{text: "ab cd"}
	v.AddDocument(editor.NewDocument(2, "t.txt", backend))
	backend.SetSelection(0, 2)
	if !v.DeleteForwardCharActiveDocument() {
		t.Fatal("live doc must report the delete")
	}
	if backend.text != " cd" {
		t.Fatalf("selected range must delete: %q", backend.text)
	}
	if backend.cursor != 0 {
		t.Fatalf("caret must collapse to the range start: %d", backend.cursor)
	}
	if text := v.statusBar.SummaryText(); text != "Words 1, Chars 3" {
		t.Fatalf("delete must follow with the new summary: %q", text)
	}
	// An empty selection deletes the char at the caret.
	backend.SetCursorPos(0)
	backend.SetSelection(0, 0)
	if !v.DeleteForwardCharActiveDocument() {
		t.Fatal("caret delete must report the delete")
	}
	if backend.text != "cd" {
		t.Fatalf("caret char must delete: %q", backend.text)
	}
	if text := v.statusBar.SummaryText(); text != "Words 1, Chars 2" {
		t.Fatalf("caret delete must follow with the new summary: %q", text)
	}
	// A \r\n pair at the caret deletes as one unit.
	backend.SetText("a\r\nb")
	backend.SetCursorPos(1)
	backend.SetSelection(1, 1)
	if !v.DeleteForwardCharActiveDocument() {
		t.Fatal("crlf delete must report the delete")
	}
	if backend.text != "ab" {
		t.Fatalf("crlf pair must delete together: %q", backend.text)
	}
	// End of buffer parks the caret and still reports.
	backend.SetCursorPos(len(backend.text))
	backend.SetSelection(2, 2)
	if !v.DeleteForwardCharActiveDocument() {
		t.Fatal("eof delete must still report")
	}
	if backend.text != "ab" {
		t.Fatalf("eof delete must change no text: %q", backend.text)
	}
	if backend.cursor != 2 {
		t.Fatalf("eof delete must park at the end: %d", backend.cursor)
	}
}

func TestBeginEndSelectActiveDocument(t *testing.T) {
	// No window, no document: nothing to arm or select.
	var nilWindow *Window
	if nilWindow.BeginSelectActiveDocument() {
		t.Fatal("nil window must arm nothing")
	}
	if nilWindow.EndSelectActiveDocument() {
		t.Fatal("nil window must select nothing")
	}
	w := NewWindow()
	if w.BeginSelectActiveDocument() {
		t.Fatal("empty window must arm nothing")
	}
	if w.EndSelectActiveDocument() {
		t.Fatal("empty window must select nothing")
	}
	// Backend-less documents arm/select nothing either.
	w.AddDocument(editor.NewDocument(1, "bare.txt", nil))
	if w.BeginSelectActiveDocument() {
		t.Fatal("backend-less doc must arm nothing")
	}
	if w.EndSelectActiveDocument() {
		t.Fatal("backend-less doc must select nothing")
	}
	// Ending with no anchor selects nothing.
	v := NewWindow()
	backend := &textBackend{text: "abcdef"}
	v.AddDocument(editor.NewDocument(2, "t.txt", backend))
	if v.EndSelectActiveDocument() {
		t.Fatal("unanchored end must select nothing")
	}
	// Begin arms the caret; End selects anchor to caret.
	if !v.BeginSelectActiveDocument() {
		t.Fatal("live doc must report the arming")
	}
	backend.SetCursorPos(4)
	if !v.EndSelectActiveDocument() {
		t.Fatal("live doc must report the selection")
	}
	if start, end := backend.GetSelection(); start != 0 || end != 4 {
		t.Fatalf("selection must span anchor to caret: (%d, %d)", start, end)
	}
	if backend.text != "abcdef" {
		t.Fatalf("begin/end must not alter text: %q", backend.text)
	}
	// Menu-driven ops arm and extend through the same ops.
	w2 := NewWindow()
	wb := &textBackend{text: "abcdef"}
	w2.AddDocument(editor.NewDocument(3, "w.txt", wb))
	menu := w2.AddEditMenu(&MenuBar{})
	if !menu.Invoke("Begin Select") {
		t.Fatal("menu Begin Select must run")
	}
	wb.SetCursorPos(2)
	if !menu.Invoke("End Select") {
		t.Fatal("menu End Select must run")
	}
	if start, end := wb.GetSelection(); start != 0 || end != 2 {
		t.Fatalf("menu selection must span anchor to caret: (%d, %d)", start, end)
	}
}

func TestGotoMatchingBraceActiveDocument(t *testing.T) {
	// No window, no document: nothing to jump to.
	var nilWindow *Window
	if nilWindow.GotoMatchingBraceActiveDocument() {
		t.Fatal("nil window must jump nothing")
	}
	w := NewWindow()
	if w.GotoMatchingBraceActiveDocument() {
		t.Fatal("empty window must jump nothing")
	}
	// Backend-less documents jump nothing either.
	w.AddDocument(editor.NewDocument(1, "bare.txt", nil))
	if w.GotoMatchingBraceActiveDocument() {
		t.Fatal("backend-less doc must jump nothing")
	}
	// Caret beside the opener lands on the closer.
	v := NewWindow()
	backend := &textBackend{text: "(a(b))"}
	v.AddDocument(editor.NewDocument(2, "t.txt", backend))
	if !v.GotoMatchingBraceActiveDocument() {
		t.Fatal("live doc must report the jump")
	}
	if got := backend.GetCursorPos(); got != 5 {
		t.Fatalf("jump must land on the outer closer: %d", got)
	}
	// Caret past the end falls back to the closer and jumps back.
	backend.SetCursorPos(len(backend.text))
	if !v.GotoMatchingBraceActiveDocument() {
		t.Fatal("live doc must report the return jump")
	}
	if got := backend.GetCursorPos(); got != 0 {
		t.Fatalf("return jump must land on the opener: %d", got)
	}
	// Caret beside no brace misses in place with text untouched.
	backend.SetCursorPos(1)
	if v.GotoMatchingBraceActiveDocument() {
		t.Fatal("non-brace caret must jump nothing")
	}
	if got := backend.GetCursorPos(); got != 1 {
		t.Fatalf("miss must leave the caret: %d", got)
	}
	if got := backend.GetText(); got != "(a(b))" {
		t.Fatalf("brace jumps must not alter text: %q", got)
	}
}

// plainFlags is the zero search flag set the selection-find tests run
// with: plain literal matching with the engine's zero-flag case fold.
func plainFlags() search.SearchFlags {
	return search.SearchFlags{}
}

func TestFindNextSelectedActiveDocument(t *testing.T) {
	// No window, no document, backend-less: nothing to find.
	var nilWindow *Window
	if nilWindow.FindNextSelectedActiveDocument(plainFlags()) {
		t.Fatal("nil window must find nothing")
	}
	w := NewWindow()
	if w.FindNextSelectedActiveDocument(plainFlags()) {
		t.Fatal("empty window must find nothing")
	}
	w.AddDocument(editor.NewDocument(1, "bare.txt", nil))
	if w.FindNextSelectedActiveDocument(plainFlags()) {
		t.Fatal("backend-less doc must find nothing")
	}
	// Empty and reversed selections: misses report, forward finds next.
	v := NewWindow()
	backend := &textBackend{text: "ab ab ab"}
	v.AddDocument(editor.NewDocument(2, "t.txt", backend))
	backend.SetSelection(4, 4)
	if v.FindNextSelectedActiveDocument(plainFlags()) {
		t.Fatal("empty selection must find nothing")
	}
	backend.SetSelection(0, 2)
	if !v.FindNextSelectedActiveDocument(plainFlags()) {
		t.Fatal("live doc must report the find")
	}
	if start, end := backend.GetSelection(); start != 3 || end != 5 {
		t.Fatalf("selection find must span (3,5): (%d, %d)", start, end)
	}
	if got := backend.GetCursorPos(); got != 5 {
		t.Fatalf("selection find must park at the match end: %d", got)
	}
	// Reversed selections normalize before finding.
	backend.SetSelection(5, 3)
	if !v.FindNextSelectedActiveDocument(plainFlags()) {
		t.Fatal("reversed selection must report the find")
	}
	if start, end := backend.GetSelection(); start != 6 || end != 8 {
		t.Fatalf("reversed find must span (6,8): (%d, %d)", start, end)
	}
	// Last occurrence finds nothing further.
	backend.SetSelection(6, 8)
	if v.FindNextSelectedActiveDocument(plainFlags()) {
		t.Fatal("exhausted selection find must miss")
	}
	if got := backend.GetText(); got != "ab ab ab" {
		t.Fatalf("selection finds must not alter text: %q", got)
	}
}

func TestFindPreviousSelectedActiveDocument(t *testing.T) {
	// No window, no document, backend-less: nothing to find.
	var nilWindow *Window
	if nilWindow.FindPreviousSelectedActiveDocument(plainFlags()) {
		t.Fatal("nil window must find nothing")
	}
	w := NewWindow()
	if w.FindPreviousSelectedActiveDocument(plainFlags()) {
		t.Fatal("empty window must find nothing")
	}
	w.AddDocument(editor.NewDocument(1, "bare.txt", nil))
	if w.FindPreviousSelectedActiveDocument(plainFlags()) {
		t.Fatal("backend-less doc must find nothing")
	}
	// First occurrence has nothing before it; empty finds nothing.
	v := NewWindow()
	backend := &textBackend{text: "ab ab ab"}
	v.AddDocument(editor.NewDocument(2, "t.txt", backend))
	backend.SetSelection(0, 2)
	if v.FindPreviousSelectedActiveDocument(plainFlags()) {
		t.Fatal("first-occurrence selection must miss")
	}
	backend.SetSelection(4, 4)
	if v.FindPreviousSelectedActiveDocument(plainFlags()) {
		t.Fatal("empty selection must find nothing")
	}
	// Middle selection steps back with match-start parking.
	backend.SetSelection(3, 5)
	if !v.FindPreviousSelectedActiveDocument(plainFlags()) {
		t.Fatal("live doc must report the find")
	}
	if start, end := backend.GetSelection(); start != 0 || end != 2 {
		t.Fatalf("selection find must span (0,2): (%d, %d)", start, end)
	}
	if got := backend.GetCursorPos(); got != 0 {
		t.Fatalf("selection find must park at the match start: %d", got)
	}
	// Reversed selections normalize before finding.
	backend.SetSelection(8, 6)
	if !v.FindPreviousSelectedActiveDocument(plainFlags()) {
		t.Fatal("reversed selection must report the find")
	}
	if start, end := backend.GetSelection(); start != 3 || end != 5 {
		t.Fatalf("reversed find must span (3,5): (%d, %d)", start, end)
	}
	if got := backend.GetText(); got != "ab ab ab" {
		t.Fatalf("selection finds must not alter text: %q", got)
	}
}

func TestFindNextActiveDocument(t *testing.T) {
	plain := search.SearchFlags{}
	// Nil window, empty window, backend-less doc, and empty pattern miss.
	var nilWindow *Window
	if nilWindow.FindNextActiveDocument("ab", plain) {
		t.Fatal("nil window must miss")
	}
	w := NewWindow()
	if w.FindNextActiveDocument("ab", plain) {
		t.Fatal("empty window must miss")
	}
	w.AddDocument(editor.NewDocument(1, "bare.txt", nil))
	if w.FindNextActiveDocument("ab", plain) {
		t.Fatal("backend-less doc must miss")
	}
	if w.FindNextActiveDocument("", plain) {
		t.Fatal("empty pattern must miss")
	}
	// Stepping through two hits selects each and parks the caret after it.
	v := NewWindow()
	backend := &textBackend{text: "ab ab"}
	v.AddDocument(editor.NewDocument(2, "t.txt", backend))
	if !v.FindNextActiveDocument("ab", plain) {
		t.Fatal("first hit must report")
	}
	if start, end := backend.GetSelection(); start != 0 || end != 2 {
		t.Fatalf("first hit must span (0,2): (%d, %d)", start, end)
	}
	if backend.cursor != 2 {
		t.Fatalf("caret must park after the hit: %d", backend.cursor)
	}
	if !v.FindNextActiveDocument("ab", plain) {
		t.Fatal("second hit must report")
	}
	if start, end := backend.GetSelection(); start != 3 || end != 5 {
		t.Fatalf("second hit must span (3,5): (%d, %d)", start, end)
	}
	// Past the last hit, and bad regexes, miss without moving anything.
	if v.FindNextActiveDocument("ab", plain) {
		t.Fatal("exhausted buffer must miss")
	}
	if start, end := backend.GetSelection(); start != 3 || end != 5 {
		t.Fatalf("miss must preserve the selection: (%d, %d)", start, end)
	}
	if v.FindNextActiveDocument("([", search.SearchFlags{Regex: true}) {
		t.Fatal("bad regex must miss")
	}
	if backend.cursor != 5 {
		t.Fatalf("miss must preserve the caret: %d", backend.cursor)
	}
	// Case-insensitive matching follows the flags.
	backend.SetCursorPos(0)
	if !v.FindNextActiveDocument("AB", search.SearchFlags{}) {
		t.Fatal("case-insensitive hit must report")
	}
	if start, end := backend.GetSelection(); start != 0 || end != 2 {
		t.Fatalf("case-insensitive hit must span (0,2): (%d, %d)", start, end)
	}
}

func TestFindPreviousActiveDocument(t *testing.T) {
	plain := search.SearchFlags{}
	// Nil window, empty window, backend-less doc, and empty pattern miss.
	var nilWindow *Window
	if nilWindow.FindPreviousActiveDocument("ab", plain) {
		t.Fatal("nil window must miss")
	}
	w := NewWindow()
	if w.FindPreviousActiveDocument("ab", plain) {
		t.Fatal("empty window must miss")
	}
	w.AddDocument(editor.NewDocument(1, "bare.txt", nil))
	if w.FindPreviousActiveDocument("ab", plain) {
		t.Fatal("backend-less doc must miss")
	}
	if w.FindPreviousActiveDocument("", plain) {
		t.Fatal("empty pattern must miss")
	}
	if w.FindPreviousActiveDocument("([", search.SearchFlags{Regex: true}) {
		t.Fatal("bad regex must miss")
	}
	// Stepping back from the end selects (6,8), then (3,5), with the
	// caret parked at each match start.
	v := NewWindow()
	backend := &textBackend{text: "ab ab ab"}
	v.AddDocument(editor.NewDocument(2, "t.txt", backend))
	backend.SetCursorPos(len(backend.text))
	if !v.FindPreviousActiveDocument("ab", plain) {
		t.Fatal("first step back must report")
	}
	if start, end := backend.GetSelection(); start != 6 || end != 8 {
		t.Fatalf("first step must span (6,8): (%d, %d)", start, end)
	}
	if backend.cursor != 6 {
		t.Fatalf("caret must park at the match start: %d", backend.cursor)
	}
	if !v.FindPreviousActiveDocument("ab", plain) {
		t.Fatal("second step back must report")
	}
	if start, end := backend.GetSelection(); start != 3 || end != 5 {
		t.Fatalf("second step must span (3,5): (%d, %d)", start, end)
	}
	// A bad regex on a live backend errors without moving anything.
	if v.FindPreviousActiveDocument("([", search.SearchFlags{Regex: true}) {
		t.Fatal("bad regex must miss")
	}
	if start, end := backend.GetSelection(); start != 3 || end != 5 {
		t.Fatalf("bad regex must preserve the selection: (%d, %d)", start, end)
	}
	if backend.cursor != 3 {
		t.Fatalf("bad regex must preserve the caret: %d", backend.cursor)
	}
	// A caret inside a hit skips it: from 4 the previous hit is (0,2).
	backend.SetCursorPos(4)
	if !v.FindPreviousActiveDocument("ab", plain) {
		t.Fatal("inside-hit step must report")
	}
	if start, end := backend.GetSelection(); start != 0 || end != 2 {
		t.Fatalf("inside-hit step must span (0,2): (%d, %d)", start, end)
	}
	// At the origin there is nothing earlier; the miss moves nothing.
	if v.FindPreviousActiveDocument("ab", plain) {
		t.Fatal("origin step must miss")
	}
	if start, end := backend.GetSelection(); start != 0 || end != 2 {
		t.Fatalf("miss must preserve the selection: (%d, %d)", start, end)
	}
	if backend.cursor != 0 {
		t.Fatalf("miss must preserve the caret: %d", backend.cursor)
	}
}

func TestSelectionSummaryActiveDocument(t *testing.T) {
	// Nil window, empty window, and backend-less doc report zeros.
	var nilWindow *Window
	if got := nilWindow.SelectionSummaryActiveDocument(); got != (editor.Summary{}) {
		t.Fatalf("nil window must report zeros: %+v", got)
	}
	w := NewWindow()
	if got := w.SelectionSummaryActiveDocument(); got != (editor.Summary{}) {
		t.Fatalf("empty window must report zeros: %+v", got)
	}
	w.AddDocument(editor.NewDocument(1, "bare.txt", nil))
	if got := w.SelectionSummaryActiveDocument(); got != (editor.Summary{}) {
		t.Fatalf("backend-less doc must report zeros: %+v", got)
	}
	// Live buffer tallies the selected span, reversed included.
	v := NewWindow()
	backend := &textBackend{text: "ab cd"}
	v.AddDocument(editor.NewDocument(2, "t.txt", backend))
	want := editor.Summary{Bytes: 2, Chars: 2, Words: 1, Lines: 1}
	backend.SetSelection(0, 2)
	if got := v.SelectionSummaryActiveDocument(); got != want {
		t.Fatalf("selection summary wrong: %+v, want %+v", got, want)
	}
	backend.SetSelection(2, 0)
	if got := v.SelectionSummaryActiveDocument(); got != want {
		t.Fatalf("reversed summary must match: %+v, want %+v", got, want)
	}
	// Empty selections report zeros.
	backend.SetSelection(1, 1)
	if got := v.SelectionSummaryActiveDocument(); got != (editor.Summary{}) {
		t.Fatalf("empty selection must report zeros: %+v", got)
	}
}

func TestReplaceAllActiveDocument(t *testing.T) {
	plain := search.SearchFlags{}
	// Nil window, empty window, and backend-less doc replace nothing.
	var nilWindow *Window
	if n, err := nilWindow.ReplaceAllActiveDocument("ab", "AB", plain); n != 0 || err != nil {
		t.Fatalf("nil window must replace nothing: %d, %v", n, err)
	}
	w := NewWindow()
	if n, err := w.ReplaceAllActiveDocument("ab", "AB", plain); n != 0 || err != nil {
		t.Fatalf("empty window must replace nothing: %d, %v", n, err)
	}
	w.AddDocument(editor.NewDocument(1, "bare.txt", nil))
	if n, err := w.ReplaceAllActiveDocument("ab", "AB", plain); n != 0 || err != nil {
		t.Fatalf("backend-less doc must replace nothing: %d, %v", n, err)
	}
	// Live buffer: two hits replaced, count reported, summary refreshed.
	v := NewWindow()
	backend := &textBackend{text: "ab ab"}
	v.AddDocument(editor.NewDocument(2, "t.txt", backend))
	n, err := v.ReplaceAllActiveDocument("ab", "AB", plain)
	if err != nil || n != 2 {
		t.Fatalf("replace-all must report 2: %d, %v", n, err)
	}
	if backend.text != "AB AB" {
		t.Fatalf("text wrong: %q", backend.text)
	}
	if got := v.statusBar.SummaryText(); got != "Words 2, Chars 5" {
		t.Fatalf("summary must refresh: %q", got)
	}
	// Empty pattern replaces nothing without error; a bad regex errors
	// with the text untouched.
	if n, err := v.ReplaceAllActiveDocument("", "X", plain); n != 0 || err != nil {
		t.Fatalf("empty pattern must replace nothing: %d, %v", n, err)
	}
	if _, err := v.ReplaceAllActiveDocument("([", "X", search.SearchFlags{Regex: true}); err == nil {
		t.Fatal("bad regex must error")
	}
	if backend.text != "AB AB" {
		t.Fatalf("failed replace must preserve text: %q", backend.text)
	}
}

func TestMarkAllActiveDocument(t *testing.T) {
	plain := search.SearchFlags{}
	// Nil window, empty window, backend-less doc, and empty pattern mark
	// nothing.
	var nilWindow *Window
	if marked, err := nilWindow.MarkAllActiveDocument("foo", plain); marked != nil || err != nil {
		t.Fatalf("nil window must mark nothing: %v, %v", marked, err)
	}
	w := NewWindow()
	if marked, err := w.MarkAllActiveDocument("foo", plain); marked != nil || err != nil {
		t.Fatalf("empty window must mark nothing: %v, %v", marked, err)
	}
	w.AddDocument(editor.NewDocument(1, "bare.txt", nil))
	if marked, err := w.MarkAllActiveDocument("foo", plain); marked != nil || err != nil {
		t.Fatalf("backend-less doc must mark nothing: %v, %v", marked, err)
	}
	if marked, err := w.MarkAllActiveDocument("", plain); marked != nil || err != nil {
		t.Fatalf("empty pattern must mark nothing: %v, %v", marked, err)
	}
	// Marks land on lines 1-2 and flip back off on the second call.
	v := NewWindow()
	backend := &textBackend{text: "foo\nbar foo\nbaz"}
	v.AddDocument(editor.NewDocument(2, "t.txt", backend))
	doc := v.GetActiveDocument()
	marked, err := v.MarkAllActiveDocument("foo", plain)
	if err != nil || len(marked) != 2 || marked[0] != 1 || marked[1] != 2 {
		t.Fatalf("mark-all must report lines 1-2: %v, %v", marked, err)
	}
	if !doc.HasBookmark(1) || !doc.HasBookmark(2) || doc.HasBookmark(3) {
		t.Fatal("matched lines must carry bookmarks, others must not")
	}
	if _, err := v.MarkAllActiveDocument("foo", plain); err != nil {
		t.Fatal(err)
	}
	if doc.HasBookmark(1) || doc.HasBookmark(2) {
		t.Fatal("second mark-all must unmark (toggle semantics)")
	}
	// A bad regex errors before any bookmark flips.
	fresh := NewWindow()
	fresh.AddDocument(editor.NewDocument(3, "u.txt", &textBackend{text: "foo"}))
	if marked, err := fresh.MarkAllActiveDocument("([", search.SearchFlags{Regex: true}); marked != nil || err == nil {
		t.Fatalf("bad regex must error with nothing marked: %v, %v", marked, err)
	}
	if fresh.GetActiveDocument().HasBookmark(1) {
		t.Fatal("failed mark must flip no bookmarks")
	}
}

func TestCaretOpsRefreshSelection(t *testing.T) {
	// Every caret/selection mutation pushes the live span into the bar.
	v := NewWindow()
	backend := &textBackend{text: "ab cd"}
	v.AddDocument(editor.NewDocument(1, "t.txt", backend))
	if !v.SelectAllActiveDocument() {
		t.Fatal("select-all must report a selection")
	}
	if got := v.statusBar.SelectionText(); got != "Sel 2 words, 5 chars" {
		t.Fatalf("select-all must refresh the bar: %q", got)
	}
	// Find Next parks on "cd".
	backend.SetSelection(0, 0)
	if !v.FindNextActiveDocument("cd", search.SearchFlags{}) {
		t.Fatal("find-next must hit")
	}
	if got := v.statusBar.SelectionText(); got != "Sel 1 words, 2 chars" {
		t.Fatalf("find-next must refresh the bar: %q", got)
	}
	// Find Previous steps back to "ab" from mid-buffer.
	backend.SetCursorPos(3)
	if !v.FindPreviousActiveDocument("ab", search.SearchFlags{}) {
		t.Fatal("find-previous must hit")
	}
	if got := v.statusBar.SelectionText(); got != "Sel 1 words, 2 chars" {
		t.Fatalf("find-previous must refresh the bar: %q", got)
	}
	// A collapsed selection deletes nothing and reads zeros.
	backend.SetSelection(2, 2)
	if !v.DeleteSelectionActiveDocument() {
		t.Fatal("delete must report a run")
	}
	if got := v.statusBar.SelectionText(); got != "Sel 0 words, 0 chars" {
		t.Fatalf("delete must zero the bar: %q", got)
	}
	// A caret move keeps the bar truthful, and closing empties it.
	if !v.GotoActiveLine(1, 1) {
		t.Fatal("goto must report a move")
	}
	if got := v.statusBar.SelectionText(); got != "Sel 0 words, 0 chars" {
		t.Fatalf("goto must keep zeros: %q", got)
	}
	if !v.SelectAllActiveDocument() {
		t.Fatal("select-all must report a selection")
	}
	if !v.CloseActiveDocument() {
		t.Fatal("close must report a close")
	}
	if got := v.statusBar.SelectionText(); got != "Sel 0 words, 0 chars" {
		t.Fatalf("close must zero the bar: %q", got)
	}
}

func TestBookmarkNavigation(t *testing.T) {
	// Nil window, empty window, and backend-less doc jump nowhere.
	var nilWindow *Window
	if line, marked := nilWindow.ToggleBookmarkActiveLine(); line != 0 || marked {
		t.Fatalf("nil window must toggle nothing: (%d, %v)", line, marked)
	}
	if nilWindow.GotoNextBookmarkActiveDocument() {
		t.Fatal("nil window must jump nowhere")
	}
	if nilWindow.GotoPreviousBookmarkActiveDocument() {
		t.Fatal("nil window must jump nowhere")
	}
	w := NewWindow()
	if _, marked := w.ToggleBookmarkActiveLine(); marked {
		t.Fatal("empty window must toggle nothing")
	}
	if w.GotoNextBookmarkActiveDocument() || w.GotoPreviousBookmarkActiveDocument() {
		t.Fatal("empty window must jump nowhere")
	}
	w.AddDocument(editor.NewDocument(1, "bare.txt", nil))
	if _, marked := w.ToggleBookmarkActiveLine(); marked {
		t.Fatal("backend-less doc must toggle nothing")
	}
	if w.GotoNextBookmarkActiveDocument() || w.GotoPreviousBookmarkActiveDocument() {
		t.Fatal("backend-less doc must jump nowhere")
	}
	// Toggle marks the caret line; jumps land on line starts.
	v := NewWindow()
	backend := &textBackend{text: "a\nb\nc"}
	v.AddDocument(editor.NewDocument(2, "t.txt", backend))
	if !v.GotoActiveLine(3, 1) {
		t.Fatal("setup goto must move")
	}
	if line, marked := v.ToggleBookmarkActiveLine(); line != 3 || !marked {
		t.Fatalf("toggle must mark line 3: (%d, %v)", line, marked)
	}
	if !v.GotoActiveLine(1, 1) {
		t.Fatal("setup goto must move")
	}
	if line, marked := v.ToggleBookmarkActiveLine(); line != 1 || !marked {
		t.Fatalf("toggle must mark line 1: (%d, %v)", line, marked)
	}
	if !v.GotoNextBookmarkActiveDocument() {
		t.Fatal("next must jump to line 3")
	}
	if got := backend.GetCursorPos(); got != 4 {
		t.Fatalf("next must park at line start: %d", got)
	}
	if v.GotoNextBookmarkActiveDocument() {
		t.Fatal("no later bookmark must report no jump")
	}
	if got := backend.GetCursorPos(); got != 4 {
		t.Fatalf("miss must preserve the caret: %d", got)
	}
	if !v.GotoPreviousBookmarkActiveDocument() {
		t.Fatal("previous must jump to line 1")
	}
	if got := backend.GetCursorPos(); got != 0 {
		t.Fatalf("previous must park at line start: %d", got)
	}
	if v.GotoPreviousBookmarkActiveDocument() {
		t.Fatal("no earlier bookmark must report no jump")
	}
	if line, marked := v.ToggleBookmarkActiveLine(); line != 1 || marked {
		t.Fatalf("second toggle must unmark line 1: (%d, %v)", line, marked)
	}
}

func TestClearAllBookmarksActiveDocument(t *testing.T) {
	// Nil window and empty window clear nothing.
	var nilWindow *Window
	if nilWindow.ClearAllBookmarksActiveDocument() {
		t.Fatal("nil window must clear nothing")
	}
	w := NewWindow()
	if w.ClearAllBookmarksActiveDocument() {
		t.Fatal("empty window must clear nothing")
	}
	// Backend-less buffers still clear through the document manager.
	w.AddDocument(editor.NewDocument(1, "bare.txt", nil))
	doc := w.GetActiveDocument()
	doc.ToggleBookmark(2)
	doc.ToggleBookmark(5)
	if !w.ClearAllBookmarksActiveDocument() {
		t.Fatal("clear must report a clear")
	}
	if len(doc.BookmarkedLines()) != 0 {
		t.Fatalf("clear must empty the marks: %v", doc.BookmarkedLines())
	}
	// Clearing an unmarked buffer still reports a clear.
	if !w.ClearAllBookmarksActiveDocument() {
		t.Fatal("clear of empty marks must still report a clear")
	}
}

func TestInverseBookmarksActiveDocument(t *testing.T) {
	// Nil window, empty window, and backend-less doc flip nothing:
	// the line count comes from backend text, so unlike clearing
	// inversion needs one.
	var nilWindow *Window
	if nilWindow.InverseBookmarksActiveDocument() {
		t.Fatal("nil window must flip nothing")
	}
	w := NewWindow()
	if w.InverseBookmarksActiveDocument() {
		t.Fatal("empty window must flip nothing")
	}
	w.AddDocument(editor.NewDocument(1, "bare.txt", nil))
	if w.InverseBookmarksActiveDocument() {
		t.Fatal("backend-less doc must flip nothing")
	}
	// Three-line buffer with line 2 marked flips to lines 1 and 3,
	// and a second flip restores line 2 alone.
	v := NewWindow()
	backend := &textBackend{text: "a\nb\nc"}
	v.AddDocument(editor.NewDocument(2, "t.txt", backend))
	doc := v.GetActiveDocument()
	doc.ToggleBookmark(2)
	if !v.InverseBookmarksActiveDocument() {
		t.Fatal("inverse must report a flip")
	}
	if got := doc.BookmarkedLines(); len(got) != 2 || got[0] != 1 || got[1] != 3 {
		t.Fatalf("inverse must leave lines 1 and 3: %v", got)
	}
	if got := backend.GetText(); got != "a\nb\nc" {
		t.Fatalf("inverse must keep the text: %q", got)
	}
	if !v.InverseBookmarksActiveDocument() {
		t.Fatal("second inverse must report a flip")
	}
	if got := doc.BookmarkedLines(); len(got) != 1 || got[0] != 2 {
		t.Fatalf("second inverse must restore line 2: %v", got)
	}
}

func TestRemoveBookmarkedLinesActiveDocument(t *testing.T) {
	// Nil window, empty window, and backend-less doc remove nothing:
	// removal rewrites backend text, so unlike clearing it needs one.
	var nilWindow *Window
	if nilWindow.RemoveBookmarkedLinesActiveDocument() {
		t.Fatal("nil window must remove nothing")
	}
	w := NewWindow()
	if w.RemoveBookmarkedLinesActiveDocument() {
		t.Fatal("empty window must remove nothing")
	}
	w.AddDocument(editor.NewDocument(1, "bare.txt", nil))
	if w.RemoveBookmarkedLinesActiveDocument() {
		t.Fatal("backend-less doc must remove nothing")
	}
	// An unmarked buffer removes nothing and keeps its text.
	v := NewWindow()
	backend := &textBackend{text: "a\nb"}
	v.AddDocument(editor.NewDocument(2, "r.txt", backend))
	if v.RemoveBookmarkedLinesActiveDocument() {
		t.Fatal("unmarked buffer must remove nothing")
	}
	if got := backend.GetText(); got != "a\nb" {
		t.Fatalf("unmarked buffer must keep its text: %q", got)
	}
	// Bookmarked lines delete with a refreshed summary, and the marks
	// clear since line numbers shift.
	doc := v.GetActiveDocument()
	doc.ToggleBookmark(2)
	if !v.RemoveBookmarkedLinesActiveDocument() {
		t.Fatal("removal must report a removal")
	}
	if got := backend.GetText(); got != "a" {
		t.Fatalf("removed text wrong: %q", got)
	}
	if len(doc.BookmarkedLines()) != 0 {
		t.Fatalf("removal must clear the marks: %v", doc.BookmarkedLines())
	}
	if got := v.statusBar.SummaryText(); got != "Words 1, Chars 1" {
		t.Fatalf("summary must follow the removal: %q", got)
	}
	// Menu-driven removal rewrites through the same op.
	w2 := NewWindow()
	wb := &textBackend{text: "a\nb\nc"}
	w2.AddDocument(editor.NewDocument(3, "w.txt", wb))
	w2.GetActiveDocument().ToggleBookmark(1)
	w2.GetActiveDocument().ToggleBookmark(3)
	menu := w2.AddSearchMenu(&MenuBar{})
	if !menu.Invoke("Remove Bookmarked Lines") {
		t.Fatal("menu removal must run")
	}
	if got := wb.GetText(); got != "b" {
		t.Fatalf("menu removed text wrong: %q", got)
	}
}

func TestCopyCutPasteBookmarkedLinesActiveDocument(t *testing.T) {
	// Nil window, empty window, and backend-less doc miss on all three ops.
	var nilWindow *Window
	if nilWindow.CopyBookmarkedLinesActiveDocument() {
		t.Fatal("nil window must copy nothing")
	}
	if nilWindow.CutBookmarkedLinesActiveDocument() {
		t.Fatal("nil window must cut nothing")
	}
	if nilWindow.PasteBookmarkedLinesActiveDocument() {
		t.Fatal("nil window must paste nothing")
	}
	w := NewWindow()
	if w.CopyBookmarkedLinesActiveDocument() || w.CutBookmarkedLinesActiveDocument() || w.PasteBookmarkedLinesActiveDocument() {
		t.Fatal("empty window must miss all three ops")
	}
	w.AddDocument(editor.NewDocument(1, "bare.txt", nil))
	if w.CopyBookmarkedLinesActiveDocument() || w.CutBookmarkedLinesActiveDocument() || w.PasteBookmarkedLinesActiveDocument() {
		t.Fatal("backend-less doc must miss all three ops")
	}
	// Unmarked buffer: copy and cut miss, empty clipboard pastes nothing.
	v := NewWindow()
	backend := &textBackend{text: "a\nb\nc"}
	v.AddDocument(editor.NewDocument(2, "r.txt", backend))
	if v.CopyBookmarkedLinesActiveDocument() {
		t.Fatal("unmarked buffer must copy nothing")
	}
	if v.CutBookmarkedLinesActiveDocument() {
		t.Fatal("unmarked buffer must cut nothing")
	}
	if v.PasteBookmarkedLinesActiveDocument() {
		t.Fatal("empty clipboard must paste nothing")
	}
	if got := backend.GetText(); got != "a\nb\nc" {
		t.Fatalf("misses must keep text: %q", got)
	}
	// Copy keeps text and marks; paste inserts the snapshot before the caret line.
	doc := v.GetActiveDocument()
	doc.ToggleBookmark(1)
	doc.ToggleBookmark(3)
	if !v.CopyBookmarkedLinesActiveDocument() {
		t.Fatal("copy must report a copy")
	}
	if got := backend.GetText(); got != "a\nb\nc" {
		t.Fatalf("copy must not rewrite text: %q", got)
	}
	if marked := doc.BookmarkedLines(); len(marked) != 2 || marked[0] != 1 || marked[1] != 3 {
		t.Fatalf("copy must keep the marks: %v", marked)
	}
	backend.SetCursorPos(2)
	if !v.PasteBookmarkedLinesActiveDocument() {
		t.Fatal("paste must report a paste")
	}
	if got := backend.GetText(); got != "a\na\nc\nb\nc" {
		t.Fatalf("pasted text wrong: %q", got)
	}
	if marked := doc.BookmarkedLines(); len(marked) != 2 || marked[0] != 1 || marked[1] != 5 {
		t.Fatalf("paste must rebase later marks to [1 5]: %v", marked)
	}
	// Cut removes the lines, clears the marks, and refreshes the summary.
	c := NewWindow()
	cb := &textBackend{text: "a\nb\nc"}
	c.AddDocument(editor.NewDocument(4, "c.txt", cb))
	c.GetActiveDocument().ToggleBookmark(2)
	if !c.CutBookmarkedLinesActiveDocument() {
		t.Fatal("cut must report a cut")
	}
	if got := cb.GetText(); got != "a\nc" {
		t.Fatalf("cut text wrong: %q", got)
	}
	if len(c.GetActiveDocument().BookmarkedLines()) != 0 {
		t.Fatal("cut must clear the marks")
	}
	if got := c.statusBar.SummaryText(); got != "Words 2, Chars 3" {
		t.Fatalf("summary must follow the cut: %q", got)
	}
	if !c.PasteBookmarkedLinesActiveDocument() {
		t.Fatal("paste of the cut must report a paste")
	}
	if got := cb.GetText(); got != "b\na\nc" {
		t.Fatalf("paste-after-cut text wrong: %q", got)
	}
	// Menu-driven copy/cut/paste chain.
	mw := NewWindow()
	mb := &textBackend{text: "a\nb\nc"}
	mw.AddDocument(editor.NewDocument(5, "m.txt", mb))
	mw.GetActiveDocument().ToggleBookmark(2)
	mmenu := mw.AddSearchMenu(&MenuBar{})
	if !mmenu.Invoke("Copy Bookmarked Lines") {
		t.Fatal("menu copy must run")
	}
	if got := mb.GetText(); got != "a\nb\nc" {
		t.Fatalf("menu copy must keep text: %q", got)
	}
	if !mmenu.Invoke("Cut Bookmarked Lines") {
		t.Fatal("menu cut must run")
	}
	if got := mb.GetText(); got != "a\nc" {
		t.Fatalf("menu cut text wrong: %q", got)
	}
	if !mmenu.Invoke("Paste Bookmarked Lines") {
		t.Fatal("menu paste must run")
	}
	if got := mb.GetText(); got != "b\na\nc" {
		t.Fatalf("menu paste text wrong: %q", got)
	}
}
