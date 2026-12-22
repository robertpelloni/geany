package editor

import "testing"

func bookmarkedManager(lines ...int) *BookmarkManager {
	m := NewBookmarkManager()
	for _, line := range lines {
		m.ToggleBookmark(line)
	}
	return m
}

func equalLines(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func TestCopyBookmarkedLinesRoundtrip(t *testing.T) {
	lines := []string{"a", "b", "c", "d"}
	got := CopyBookmarkedLines(lines, bookmarkedManager(2, 4))
	if !equalLines(got, []string{"b", "d"}) {
		t.Fatalf("expected [b d], got %v", got)
	}
	if len(CopyBookmarkedLines(lines, nil)) != 0 {
		t.Fatalf("nil manager must copy nothing")
	}
}

func TestRemoveBookmarkedLinesClearsStaleBookmarks(t *testing.T) {
	lines := []string{"a", "b", "c", "d"}
	m := bookmarkedManager(2, 4)
	remaining := RemoveBookmarkedLines(lines, m)
	if !equalLines(remaining, []string{"a", "c"}) {
		t.Fatalf("expected [a c], got %v", remaining)
	}
	if len(m.BookmarkedLines()) != 0 {
		t.Fatalf("bookmarks must clear after line numbers shift")
	}
}

func TestCutBookmarkedLinesRoundtrip(t *testing.T) {
	lines := []string{"a", "b", "c"}
	m := bookmarkedManager(1, 3)
	remaining, cut := CutBookmarkedLines(lines, m)
	if !equalLines(cut, []string{"a", "c"}) || !equalLines(remaining, []string{"b"}) {
		t.Fatalf("expected cut [a c] remaining [b], got %v %v", cut, remaining)
	}
	if len(m.BookmarkedLines()) != 0 {
		t.Fatalf("bookmarks must clear after cut")
	}
}

func TestPasteLinesAtRebasesBookmarks(t *testing.T) {
	lines := []string{"a", "b", "c"}
	m := bookmarkedManager(2, 3)
	got := PasteLinesAt(lines, 2, []string{"x", "y"}, m)
	if !equalLines(got, []string{"a", "x", "y", "b", "c"}) {
		t.Fatalf("unexpected paste result %v", got)
	}
	marked := m.BookmarkedLines()
	if len(marked) != 2 || marked[0] != 4 || marked[1] != 5 {
		t.Fatalf("expected bookmarks rebased to [4 5], got %v", marked)
	}
	prepended := PasteLinesAt(lines, 0, []string{"z"}, nil)
	if !equalLines(prepended, []string{"z", "a", "b", "c"}) {
		t.Fatalf("insertAt <= 1 must prepend, got %v", prepended)
	}
	appended := PasteLinesAt(lines, 99, []string{"z"}, nil)
	if !equalLines(appended, []string{"a", "b", "c", "z"}) {
		t.Fatalf("oversized insertAt must append, got %v", appended)
	}
}
