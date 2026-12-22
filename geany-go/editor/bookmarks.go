package editor

import (
	"sort"
	"strings"
	"sync"
)

// BookmarkManager tracks Notepad++ style line bookmarks for one document.
// Lines are 1-based. Line numbers <= 0 are ignored because editors have no
// line zero; silently dropping them keeps toggle call sites simple.
type BookmarkManager struct {
	mu    sync.RWMutex
	lines map[int]struct{}
}

func NewBookmarkManager() *BookmarkManager {
	return &BookmarkManager{lines: make(map[int]struct{})}
}

// ToggleBookmark adds the line when absent and removes it when present.
// It reports whether the line is bookmarked after the call.
func (m *BookmarkManager) ToggleBookmark(line int) bool {
	if line <= 0 {
		return false
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.lines[line]; ok {
		delete(m.lines, line)
		return false
	}
	m.lines[line] = struct{}{}
	return true
}

func (m *BookmarkManager) HasBookmark(line int) bool {
	if line <= 0 {
		return false
	}
	m.mu.RLock()
	defer m.mu.RUnlock()
	_, ok := m.lines[line]
	return ok
}

func (m *BookmarkManager) ClearBookmarks() {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.lines = make(map[int]struct{})
}

// BookmarkedLines returns bookmarked lines in ascending order for stable UI rendering.
func (m *BookmarkManager) BookmarkedLines() []int {
	m.mu.RLock()
	defer m.mu.RUnlock()
	out := make([]int, 0, len(m.lines))
	for line := range m.lines {
		out = append(out, line)
	}
	sort.Ints(out)
	return out
}

// HiddenLineManager tracks explicitly hidden lines (Notepad++ View > Hide Lines).
// This is distinct from code folding: folding collapses a structural range owned
// by the lexer, while hiding pins arbitrary individual lines hidden until
// explicitly unhidden, independent of fold state.
type HiddenLineManager struct {
	mu    sync.RWMutex
	lines map[int]struct{}
}

func NewHiddenLineManager() *HiddenLineManager {
	return &HiddenLineManager{lines: make(map[int]struct{})}
}

func (m *HiddenLineManager) HideLines(lines []int) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, line := range lines {
		if line > 0 {
			m.lines[line] = struct{}{}
		}
	}
}

func (m *HiddenLineManager) UnhideLines(lines []int) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, line := range lines {
		delete(m.lines, line)
	}
}

func (m *HiddenLineManager) UnhideAll() {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.lines = make(map[int]struct{})
}

func (m *HiddenLineManager) IsLineHidden(line int) bool {
	if line <= 0 {
		return false
	}
	m.mu.RLock()
	defer m.mu.RUnlock()
	_, ok := m.lines[line]
	return ok
}

// HiddenLines returns hidden lines in ascending order for stable UI rendering.
func (m *HiddenLineManager) HiddenLines() []int {
	m.mu.RLock()
	defer m.mu.RUnlock()
	out := make([]int, 0, len(m.lines))
	for line := range m.lines {
		out = append(out, line)
	}
	sort.Ints(out)
	return out
}

// Document lifecycle wiring: bookmarks and hidden lines live and die with the
// Document so every UI adapter (bobgui, bobui, btk) reads the same state via
// the *Document handle it already holds. Lazy init keeps zero-value Documents
// usable in tests and older call sites.

func (d *Document) ensureBookmarkState() {
	if d.Bookmarks == nil {
		d.Bookmarks = NewBookmarkManager()
	}
	if d.Hidden == nil {
		d.Hidden = NewHiddenLineManager()
	}
}

func (d *Document) ToggleBookmark(line int) bool {
	d.ensureBookmarkState()
	return d.Bookmarks.ToggleBookmark(line)
}

// NextBookmark reports the smallest bookmarked line strictly after
// line, or 0 when no later bookmark exists. It backs Search > Next
// Bookmark (F2); 0 doubles as "no line", which callers treat as a miss.
func (m *BookmarkManager) NextBookmark(line int) int {
	m.mu.RLock()
	defer m.mu.RUnlock()
	best := 0
	for l := range m.lines {
		if l > line && (best == 0 || l < best) {
			best = l
		}
	}
	return best
}

// PreviousBookmark reports the largest bookmarked line strictly before
// line, or 0 when no earlier bookmark exists. It backs Search >
// Previous Bookmark (Shift+F2).
func (m *BookmarkManager) PreviousBookmark(line int) int {
	m.mu.RLock()
	defer m.mu.RUnlock()
	best := 0
	for l := range m.lines {
		if l < line && l > best {
			best = l
		}
	}
	return best
}

func (d *Document) NextBookmark(line int) int {
	d.ensureBookmarkState()
	return d.Bookmarks.NextBookmark(line)
}

func (d *Document) PreviousBookmark(line int) int {
	d.ensureBookmarkState()
	return d.Bookmarks.PreviousBookmark(line)
}

// ToggleBookmarkAtCaret toggles the bookmark on the caret's line
// (Search > Toggle Bookmark, Ctrl+F2), reporting the toggled 1-based
// line and the marked-after state. A nil document or a nil backend
// reports (0, false) and changes nothing.
func (d *Document) ToggleBookmarkAtCaret() (int, bool) {
	if d == nil || d.Backend == nil {
		return 0, false
	}
	line := OffsetLine(d.Backend.GetText(), d.Backend.GetCursorPos())
	return line, d.ToggleBookmark(line)
}

func (d *Document) HasBookmark(line int) bool {
	d.ensureBookmarkState()
	return d.Bookmarks.HasBookmark(line)
}

func (d *Document) BookmarkedLines() []int {
	d.ensureBookmarkState()
	return d.Bookmarks.BookmarkedLines()
}

func (d *Document) ClearBookmarks() {
	d.ensureBookmarkState()
	d.Bookmarks.ClearBookmarks()
}

// InverseBookmarks flips every bookmark in lines 1..lineCount
// (Search > Bookmark > Inverse Bookmark): marked lines unmark,
// unmarked lines mark. Marks above lineCount are stale references
// to lines the buffer no longer has, so they drop — mirroring how
// RemoveBookmarkedLines clears marks its mutation invalidates. A
// non-positive lineCount changes nothing.
func (m *BookmarkManager) InverseBookmarks(lineCount int) {
	if lineCount <= 0 {
		return
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	next := make(map[int]struct{}, lineCount)
	for line := 1; line <= lineCount; line++ {
		if _, ok := m.lines[line]; !ok {
			next[line] = struct{}{}
		}
	}
	m.lines = next
}

// InverseBookmarks flips every bookmark on the active buffer's lines
// (Search > Inverse Bookmark), reporting whether it ran. The line
// count derives from the backend text — one plus the newline count,
// so an empty buffer still counts its single empty line — because the
// test doubles implement GetText but not GetLineCount. A nil document
// or a nil backend reports false and changes nothing.
func (d *Document) InverseBookmarks() bool {
	if d == nil || d.Backend == nil {
		return false
	}
	d.ensureBookmarkState()
	d.Bookmarks.InverseBookmarks(strings.Count(d.Backend.GetText(), "\n") + 1)
	return true
}

func (d *Document) CopyBookmarkedLines(lines []string) []string {
	d.ensureBookmarkState()
	return CopyBookmarkedLines(lines, d.Bookmarks)
}

func (d *Document) RemoveBookmarkedLines(lines []string) []string {
	d.ensureBookmarkState()
	return RemoveBookmarkedLines(lines, d.Bookmarks)
}

func (d *Document) CutBookmarkedLines(lines []string) (remaining []string, cut []string) {
	d.ensureBookmarkState()
	return CutBookmarkedLines(lines, d.Bookmarks)
}

func (d *Document) HideLines(lines []int) {
	d.ensureBookmarkState()
	d.Hidden.HideLines(lines)
}

func (d *Document) UnhideLines(lines []int) {
	d.ensureBookmarkState()
	d.Hidden.UnhideLines(lines)
}

func (d *Document) UnhideAllLines() {
	d.ensureBookmarkState()
	d.Hidden.UnhideAll()
}

func (d *Document) IsLineHidden(line int) bool {
	d.ensureBookmarkState()
	return d.Hidden.IsLineHidden(line)
}

func (d *Document) HiddenLines() []int {
	d.ensureBookmarkState()
	return d.Hidden.HiddenLines()
}

func (d *Document) PasteLinesAt(lines []string, insertAt int, pasted []string) []string {
	d.ensureBookmarkState()
	return PasteLinesAt(lines, insertAt, pasted, d.Bookmarks)
}
