package editor

import "testing"

func TestBookmarkToggleRoundtrip(t *testing.T) {
	m := NewBookmarkManager()
	if m.HasBookmark(3) {
		t.Fatalf("line 3 should start unbookmarked")
	}
	if !m.ToggleBookmark(3) {
		t.Fatalf("toggle should report bookmarked after adding line 3")
	}
	if !m.HasBookmark(3) {
		t.Fatalf("line 3 should read back as bookmarked")
	}
	if m.ToggleBookmark(3) {
		t.Fatalf("toggle should report unbookmarked after removing line 3")
	}
	if m.HasBookmark(3) {
		t.Fatalf("line 3 should read back as unbookmarked")
	}
	if m.ToggleBookmark(0) || m.HasBookmark(0) {
		t.Fatalf("line numbers <= 0 must be ignored")
	}
}

func TestBookmarkListAndClear(t *testing.T) {
	m := NewBookmarkManager()
	m.ToggleBookmark(9)
	m.ToggleBookmark(2)
	m.ToggleBookmark(5)
	got := m.BookmarkedLines()
	want := []int{2, 5, 9}
	if len(got) != len(want) {
		t.Fatalf("expected %v, got %v", want, got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("expected %v, got %v", want, got)
		}
	}
	m.ClearBookmarks()
	if len(m.BookmarkedLines()) != 0 {
		t.Fatalf("expected no bookmarks after clear")
	}
}

func TestBookmarkNextPrevious(t *testing.T) {
	m := NewBookmarkManager()
	if got := m.NextBookmark(1); got != 0 {
		t.Fatalf("empty manager must report no next: %d", got)
	}
	if got := m.PreviousBookmark(9); got != 0 {
		t.Fatalf("empty manager must report no previous: %d", got)
	}
	m.ToggleBookmark(2)
	m.ToggleBookmark(5)
	m.ToggleBookmark(9)
	if got := m.NextBookmark(1); got != 2 {
		t.Fatalf("next after 1 must be 2: %d", got)
	}
	if got := m.NextBookmark(2); got != 5 {
		t.Fatalf("next must skip the line itself: %d", got)
	}
	if got := m.NextBookmark(9); got != 0 {
		t.Fatalf("no next past the last: %d", got)
	}
	if got := m.PreviousBookmark(10); got != 9 {
		t.Fatalf("previous before 10 must be 9: %d", got)
	}
	if got := m.PreviousBookmark(9); got != 5 {
		t.Fatalf("previous must skip the line itself: %d", got)
	}
	if got := m.PreviousBookmark(2); got != 0 {
		t.Fatalf("no previous before the first: %d", got)
	}
}

func TestDocumentBookmarkCaretRoundtrip(t *testing.T) {
	// Nil document and nil backend report (0, false).
	var nilDoc *Document
	if line, marked := nilDoc.ToggleBookmarkAtCaret(); line != 0 || marked {
		t.Fatalf("nil document must report (0, false): (%d, %v)", line, marked)
	}
	if line, marked := (&Document{}).ToggleBookmarkAtCaret(); line != 0 || marked {
		t.Fatalf("nil backend must report (0, false): (%d, %v)", line, marked)
	}
	backend := &stubBackend{text: "a\nb\nc"}
	doc := NewDocument(1, "t.txt", backend)
	if !doc.GotoLine(3, 1) {
		t.Fatal("setup goto must move")
	}
	line, marked := doc.ToggleBookmarkAtCaret()
	if line != 3 || !marked {
		t.Fatalf("toggle must mark line 3: (%d, %v)", line, marked)
	}
	if !doc.HasBookmark(3) {
		t.Fatal("line 3 must read back as bookmarked")
	}
	if next := doc.NextBookmark(1); next != 3 {
		t.Fatalf("next after 1 must be 3: %d", next)
	}
	if prev := doc.PreviousBookmark(3); prev != 0 {
		t.Fatalf("no earlier bookmark expected: %d", prev)
	}
	if _, again := doc.ToggleBookmarkAtCaret(); again {
		t.Fatal("second toggle must unmark")
	}
}

func TestBookmarkManagerInverse(t *testing.T) {
	m := NewBookmarkManager()
	m.InverseBookmarks(0)
	m.InverseBookmarks(-3)
	if len(m.BookmarkedLines()) != 0 {
		t.Fatal("non-positive line counts must change nothing")
	}
	// Empty manager over three lines marks all three.
	m.InverseBookmarks(3)
	got := m.BookmarkedLines()
	if len(got) != 3 || got[0] != 1 || got[1] != 2 || got[2] != 3 {
		t.Fatalf("inverse of empty must mark 1..3: %v", got)
	}
	// Second inverse restores empty.
	m.InverseBookmarks(3)
	if len(m.BookmarkedLines()) != 0 {
		t.Fatalf("double inverse must restore empty: %v", m.BookmarkedLines())
	}
	// Partial marks flip; stale marks past the count drop.
	m.ToggleBookmark(2)
	m.ToggleBookmark(9)
	m.InverseBookmarks(3)
	got = m.BookmarkedLines()
	if len(got) != 2 || got[0] != 1 || got[1] != 3 {
		t.Fatalf("inverse must flip 1..3 and drop stale 9: %v", got)
	}
}

func TestDocumentInverseBookmarks(t *testing.T) {
	// Nil document and nil backend report false and change nothing.
	var nilDoc *Document
	if nilDoc.InverseBookmarks() {
		t.Fatal("nil document must report false")
	}
	if (&Document{}).InverseBookmarks() {
		t.Fatal("nil backend must report false")
	}
	// Three-line buffer with line 2 marked flips to lines 1 and 3.
	backend := &stubBackend{text: "a\nb\nc"}
	doc := NewDocument(1, "t.txt", backend)
	doc.ToggleBookmark(2)
	if !doc.InverseBookmarks() {
		t.Fatal("live inverse must report true")
	}
	if doc.HasBookmark(2) || !doc.HasBookmark(1) || !doc.HasBookmark(3) {
		t.Fatalf("inverse must leave only lines 1 and 3: %v", doc.BookmarkedLines())
	}
	// Empty buffer counts one line and marks it.
	empty := NewDocument(2, "e.txt", &stubBackend{})
	if !empty.InverseBookmarks() {
		t.Fatal("empty-buffer inverse must report true")
	}
	if got := empty.BookmarkedLines(); len(got) != 1 || got[0] != 1 {
		t.Fatalf("empty-buffer inverse must mark line 1: %v", got)
	}
}

func TestHiddenLinesRoundtrip(t *testing.T) {
	m := NewHiddenLineManager()
	m.HideLines([]int{4, 7, 0, -2})
	if !m.IsLineHidden(4) || !m.IsLineHidden(7) {
		t.Fatalf("hidden lines should read back as hidden")
	}
	if m.IsLineHidden(5) || m.IsLineHidden(0) {
		t.Fatalf("unhidden and invalid lines must read back as visible")
	}
	got := m.HiddenLines()
	if len(got) != 2 || got[0] != 4 || got[1] != 7 {
		t.Fatalf("expected [4 7], got %v", got)
	}
	m.UnhideLines([]int{4})
	if m.IsLineHidden(4) || !m.IsLineHidden(7) {
		t.Fatalf("unhide should only affect the listed lines")
	}
	m.UnhideAll()
	if len(m.HiddenLines()) != 0 {
		t.Fatalf("expected no hidden lines after UnhideAll")
	}
}
