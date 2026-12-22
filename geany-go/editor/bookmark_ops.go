package editor

// Bookmark line operations mirror Notepad++ Search > Bookmark Cut/Copy/Paste/Remove.
//
// Lines are 1-based against the supplied slice: slice index i holds line i+1.
// All operations return new slices and never mutate the input.
func CopyBookmarkedLines(lines []string, m *BookmarkManager) []string {
	if m == nil {
		return nil
	}
	marked := m.BookmarkedLines()
	out := make([]string, 0, len(marked))
	for _, line := range marked {
		if line >= 1 && line <= len(lines) {
			out = append(out, lines[line-1])
		}
	}
	return out
}

// RemoveBookmarkedLines drops every bookmarked line and clears all bookmarks.
// Clearing is deliberate: deleting lines shifts every later line number, so any
// surviving bookmark would point at the wrong line. Callers re-mark afterwards.
func RemoveBookmarkedLines(lines []string, m *BookmarkManager) []string {
	if m == nil {
		out := make([]string, len(lines))
		copy(out, lines)
		return out
	}
	remaining := make([]string, 0, len(lines))
	for i, text := range lines {
		if !m.HasBookmark(i + 1) {
			remaining = append(remaining, text)
		}
	}
	m.ClearBookmarks()
	return remaining
}

// CutBookmarkedLines copies the bookmarked lines, then removes them.
func CutBookmarkedLines(lines []string, m *BookmarkManager) (remaining []string, cut []string) {
	cut = CopyBookmarkedLines(lines, m)
	remaining = RemoveBookmarkedLines(lines, m)
	return remaining, cut
}

// PasteLinesAt inserts pasted lines before 1-based line insertAt and rebases
// bookmarks at or after insertAt downward. Inserted lines arrive unmarked.
// insertAt is clamped: <= 1 prepends, > len(lines)+1 appends. A nil manager
// inserts without rebasing.
func PasteLinesAt(lines []string, insertAt int, pasted []string, m *BookmarkManager) []string {
	if len(pasted) == 0 {
		out := make([]string, len(lines))
		copy(out, lines)
		return out
	}
	at := insertAt
	if at < 1 {
		at = 1
	}
	if at > len(lines)+1 {
		at = len(lines) + 1
	}
	out := make([]string, 0, len(lines)+len(pasted))
	out = append(out, lines[:at-1]...)
	out = append(out, pasted...)
	out = append(out, lines[at-1:]...)

	if m != nil {
		shifted := m.BookmarkedLines()
		m.ClearBookmarks()
		for _, line := range shifted {
			if line >= at {
				line += len(pasted)
			}
			m.ToggleBookmark(line)
		}
	}
	return out
}
