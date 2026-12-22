package editor

import "testing"

func TestDocumentBookmarkLifecycle(t *testing.T) {
	doc := NewDocument(1, "/tmp/lifecycle.txt", nil)
	if doc.Bookmarks == nil || doc.Hidden == nil {
		t.Fatalf("NewDocument must initialize bookmark and hidden-line state")
	}
	if len(doc.BookmarkedLines()) != 0 || len(doc.HiddenLines()) != 0 {
		t.Fatalf("new document must start with empty bookmark and hidden state")
	}
	if !doc.ToggleBookmark(2) || !doc.HasBookmark(2) {
		t.Fatalf("document bookmark toggle must read back")
	}
	doc.HideLines([]int{3})
	if !doc.IsLineHidden(3) {
		t.Fatalf("document hidden line must read back")
	}

	lines := []string{"a", "b", "c", "d"}
	doc.ToggleBookmark(4)
	remaining, cut := doc.CutBookmarkedLines(lines)
	if len(cut) != 2 || cut[0] != "b" || cut[1] != "d" {
		t.Fatalf("expected cut [b d], got %v", cut)
	}
	if len(remaining) != 2 || remaining[0] != "a" || remaining[1] != "c" {
		t.Fatalf("expected remaining [a c], got %v", remaining)
	}
	if len(doc.BookmarkedLines()) != 0 {
		t.Fatalf("document bookmarks must clear after cut so adapters never read stale lines")
	}
}

func TestZeroValueDocumentBookmarkState(t *testing.T) {
	doc := &Document{}
	if !doc.ToggleBookmark(1) || !doc.HasBookmark(1) {
		t.Fatalf("zero-value document must lazily init bookmark state")
	}
	doc.HideLines([]int{1})
	if !doc.IsLineHidden(1) {
		t.Fatalf("zero-value document must lazily init hidden-line state")
	}
}
