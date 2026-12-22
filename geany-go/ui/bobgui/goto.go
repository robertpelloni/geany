package bobgui

import (
	"strings"

	"github.com/geany/geany-go/editor"
	"github.com/geany/geany-go/search"
)

// GotoActiveLine moves the active document's caret to the 1-based line
// and column, backing the Edit > Go to Line dialog and the Ctrl+G
// shortcut once the native input dialog supplies its numbers. It
// reports whether the caret moved: with no window, no document, or no
// backend text it reports false and changes nothing. A successful move
// refreshes the selection readout. No menu item is recorded here because
// a menu entry cannot supply a line without the native input dialog;
// adding one would be a dead button.
func (w *Window) GotoActiveLine(line, col int) bool {
	if w == nil {
		return false
	}
	doc := w.GetActiveDocument()
	if doc == nil {
		return false
	}
	if !doc.GotoLine(line, col) {
		return false
	}
	w.RefreshSelection()
	w.RefreshPosition()
	return true
}

// SelectAllActiveDocument selects the whole active buffer (Edit >
// Select All) through the document's SelectAll. It reports whether a
// selection was made: with no window or no document it reports false
// and changes nothing. A successful select refreshes the selection
// readout. The unified Edit menu records this action.
func (w *Window) SelectAllActiveDocument() bool {
	if w == nil {
		return false
	}
	doc := w.GetActiveDocument()
	if doc == nil {
		return false
	}
	if !doc.SelectAll() {
		return false
	}
	w.RefreshSelection()
	w.RefreshPosition()
	return true
}

// DeleteSelectionActiveDocument deletes the active buffer's selected
// range through the document's DeleteSelection. It reports whether a
// delete ran: with no window or no document it reports false and
// changes nothing, refreshing the selection readout when it runs. The
// unified Edit menu records this action.
func (w *Window) DeleteSelectionActiveDocument() bool {
	if w == nil {
		return false
	}
	doc := w.GetActiveDocument()
	if doc == nil {
		return false
	}
	if !doc.DeleteSelection() {
		return false
	}
	w.RefreshSelection()
	w.RefreshPosition()
	return true
}

// FindNextActiveDocument finds the next occurrence of pattern in the
// active buffer at or after the caret (Search > Find Next, F3),
// selecting the match and moving the caret to the match end. Flags
// carry MatchCase/WholeWord/Regex exactly as the search engine
// defines them. It reports whether a match was found: a nil window,
// no document, no backend, an empty pattern, a miss, and a bad regex
// all report false and change nothing (an out-of-range caret simply
// misses). There is no wrap-around: callers restart from the origin
// when the dialog layer asks to wrap. A hit refreshes the selection
// readout.
func (w *Window) FindNextActiveDocument(pattern string, flags search.SearchFlags) bool {
	if w == nil || pattern == "" {
		return false
	}
	doc := w.GetActiveDocument()
	if doc == nil || doc.Backend == nil {
		return false
	}
	res, err := search.NewEngine().FindNext(doc.Backend.GetText(), pattern, doc.Backend.GetCursorPos(), flags)
	if err != nil || res == nil {
		return false
	}
	doc.Backend.SetSelection(res.Start, res.End)
	doc.Backend.SetCursorPos(res.End)
	w.RefreshSelection()
	w.RefreshPosition()
	return true
}

// FindPreviousActiveDocument finds the last occurrence of pattern ending
// at or before the caret (Search > Find Previous, Shift+F3), selecting
// the match and parking the caret at the match start so repeated presses
// step backwards without re-hitting the same match. It reports whether
// a match was found: a nil window, no document, no backend, an empty
// pattern, no earlier hit, and a bad regex all report false and change
// nothing. Like Find Next there is no wrap-around. A hit refreshes the
// selection readout.
func (w *Window) FindPreviousActiveDocument(pattern string, flags search.SearchFlags) bool {
	if w == nil || pattern == "" {
		return false
	}
	doc := w.GetActiveDocument()
	if doc == nil || doc.Backend == nil {
		return false
	}
	hits, err := search.NewEngine().FindAll(doc.Backend.GetText(), pattern, flags)
	if err != nil {
		return false
	}
	cursor := doc.Backend.GetCursorPos()
	found := false
	start, end := 0, 0
	for _, h := range hits {
		if h.End <= cursor {
			start, end, found = h.Start, h.End, true
		} else {
			break
		}
	}
	if !found {
		return false
	}
	doc.Backend.SetSelection(start, end)
	doc.Backend.SetCursorPos(start)
	w.RefreshSelection()
	w.RefreshPosition()
	return true
}

// SelectionSummaryActiveDocument tallies the active buffer's selected
// range for the status-bar selection readout, normalizing reversed
// selections. A nil window, no document, or no backend reports the zero
// Summary (the document method already guards the backend). No menu
// item is recorded: this feeds a readout, not a command.
func (w *Window) SelectionSummaryActiveDocument() editor.Summary {
	if w == nil {
		return editor.Summary{}
	}
	doc := w.GetActiveDocument()
	if doc == nil {
		return editor.Summary{}
	}
	return doc.SelectionSummary()
}

// ToggleBookmarkActiveLine toggles the bookmark on the caret's line
// (Search > Toggle Bookmark, Ctrl+F2), reporting the toggled 1-based
// line and the marked-after state. A nil window, no document, or no
// backend reports (0, false) and changes nothing. The unified Search
// menu records this action with its live mapper label.
func (w *Window) ToggleBookmarkActiveLine() (int, bool) {
	if w == nil {
		return 0, false
	}
	doc := w.GetActiveDocument()
	if doc == nil {
		return 0, false
	}
	return doc.ToggleBookmarkAtCaret()
}

// GotoNextBookmarkActiveDocument moves the caret to the start of the
// next bookmarked line after the caret's line (Search > Next Bookmark,
// F2), refreshing the selection readout. It reports whether a jump
// ran: a nil window, no document, no backend, or no later bookmark
// reports false and moves nothing. The unified Search menu records this
// action with its live mapper label.
func (w *Window) GotoNextBookmarkActiveDocument() bool {
	if w == nil {
		return false
	}
	doc := w.GetActiveDocument()
	if doc == nil || doc.Backend == nil {
		return false
	}
	line := editor.OffsetLine(doc.Backend.GetText(), doc.Backend.GetCursorPos())
	next := doc.NextBookmark(line)
	if next == 0 {
		return false
	}
	doc.Backend.SetCursorPos(editor.LineColOffset(doc.Backend.GetText(), next, 1))
	w.RefreshSelection()
	w.RefreshPosition()
	return true
}

// GotoPreviousBookmarkActiveDocument moves the caret to the start of
// the previous bookmarked line before the caret's line (Search >
// Previous Bookmark, Shift+F2), refreshing the selection readout. It
// reports whether a jump ran: a nil window, no document, no backend,
// or no earlier bookmark reports false and moves nothing. The unified
// Search menu records this action with its live mapper label.
func (w *Window) GotoPreviousBookmarkActiveDocument() bool {
	if w == nil {
		return false
	}
	doc := w.GetActiveDocument()
	if doc == nil || doc.Backend == nil {
		return false
	}
	line := editor.OffsetLine(doc.Backend.GetText(), doc.Backend.GetCursorPos())
	prev := doc.PreviousBookmark(line)
	if prev == 0 {
		return false
	}
	doc.Backend.SetCursorPos(editor.LineColOffset(doc.Backend.GetText(), prev, 1))
	w.RefreshSelection()
	w.RefreshPosition()
	return true
}

// ClearAllBookmarksActiveDocument removes every bookmark from the
// active buffer (Search > Clear All Bookmarks), reporting whether a
// document was present to clear. Unlike the toggle it needs no caret,
// selection, or backend: the marks live on the document itself, so a
// backend-less buffer still clears. The unified Search menu records
// this action with its live mapper label.
func (w *Window) ClearAllBookmarksActiveDocument() bool {
	if w == nil {
		return false
	}
	doc := w.GetActiveDocument()
	if doc == nil {
		return false
	}
	doc.ClearBookmarks()
	return true
}

// RemoveBookmarkedLinesActiveDocument deletes every bookmarked line in
// the active buffer (Search > Remove Bookmarked Lines) through the
// document's RemoveBookmarkedLines, which also clears the marks since
// deleting lines shifts every later line number. It reports whether
// lines were removed: with no window, no document, or no backend, or
// when nothing is bookmarked, it reports false and changes nothing —
// unlike clearing, a text rewrite with no effect stays a miss. A
// successful removal refreshes all three readouts because text,
// selection anchors, and caret lines may shift. The unified Search menu
// records this action with its live mapper label.
func (w *Window) RemoveBookmarkedLinesActiveDocument() bool {
	if w == nil {
		return false
	}
	doc := w.GetActiveDocument()
	if doc == nil || doc.Backend == nil {
		return false
	}
	lines := strings.Split(doc.Backend.GetText(), "\n")
	remaining := doc.RemoveBookmarkedLines(lines)
	if len(remaining) == len(lines) {
		return false
	}
	doc.Backend.SetText(strings.Join(remaining, "\n"))
	w.RefreshSummary()
	w.RefreshSelection()
	w.RefreshPosition()
	return true
}

// ReplaceAllActiveDocument replaces every non-overlapping occurrence of
// pattern in the active buffer with the literal replacement (Search >
// Replace All in the current file), reporting how many substitutions
// ran. Flags carry MatchCase/WholeWord/Regex exactly as the search
// engine defines them. An empty pattern replaces nothing and reports
// zero with no error; an invalid regex reports zero with the compile
// error and leaves the backend text untouched. A nil window, no
// document, or no backend reports zero with no error. The summary
// readouts refresh when text changes; the caret and selection are
// left for the native layer to re-anchor.
func (w *Window) ReplaceAllActiveDocument(pattern, replacement string, flags search.SearchFlags) (int, error) {
	if w == nil {
		return 0, nil
	}
	doc := w.GetActiveDocument()
	if doc == nil || doc.Backend == nil {
		return 0, nil
	}
	out, n, err := search.NewEngine().ReplaceAll(doc.Backend.GetText(), pattern, replacement, flags)
	if err != nil {
		return 0, err
	}
	if n > 0 {
		doc.Backend.SetText(out)
		w.RefreshSummary()
		w.RefreshSelection()
		w.RefreshPosition()
	}
	return n, nil
}

// MarkAllActiveDocument marks every line of the active buffer matching
// pattern (Search > Mark All), flipping each matched line's bookmark
// through the document and returning the marked 1-based line numbers.
// Lines split on '\n' exactly as the engine's per-line matching expects;
// a second call with the same pattern unmarks (toggle semantics). A nil
// window, no document, no backend, or an empty pattern reports nil with
// no error; a bad regex reports nil with the compile error before any
// bookmark flips, so a failed mark never half-marks the document.
func (w *Window) MarkAllActiveDocument(pattern string, flags search.SearchFlags) ([]int, error) {
	if w == nil || pattern == "" {
		return nil, nil
	}
	doc := w.GetActiveDocument()
	if doc == nil || doc.Backend == nil {
		return nil, nil
	}
	return search.NewEngine().BookmarkMarkedLines(
		strings.Split(doc.Backend.GetText(), "\n"), pattern, flags, doc.ToggleBookmark)
}
