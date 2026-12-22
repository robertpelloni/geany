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

// DeleteForwardCharActiveDocument deletes the selection or the
// character at the caret (the Del key) through the document's
// DeleteForwardChar. It reports whether a delete ran: with no window
// or no document it reports false and changes nothing. Text can
// change, so all three readouts refresh when it runs. There is no
// menu item and no keybinding: Del is a native key like macro
// capture, with no N++ menu or mapper entry.
func (w *Window) DeleteForwardCharActiveDocument() bool {
	if w == nil {
		return false
	}
	doc := w.GetActiveDocument()
	if doc == nil {
		return false
	}
	if !doc.DeleteForwardChar() {
		return false
	}
	w.RefreshSummary()
	w.RefreshSelection()
	w.RefreshPosition()
	return true
}

// BeginSelectActiveDocument arms the caret as the selection anchor
// (Edit > Begin Select) through the document's BeginSelect. It reports
// whether an anchor was armed: with no window or no document it
// reports false and changes nothing. The unified Edit menu records
// this action.
func (w *Window) BeginSelectActiveDocument() bool {
	if w == nil {
		return false
	}
	doc := w.GetActiveDocument()
	if doc == nil {
		return false
	}
	if !doc.BeginSelect() {
		return false
	}
	w.RefreshSelection()
	w.RefreshPosition()
	return true
}

// EndSelectActiveDocument selects from the armed anchor to the caret
// (Edit > End Select) through the document's EndSelect. It reports
// whether a selection was made: with no window, no document, or no
// armed anchor it reports false and changes nothing, refreshing the
// selection readout when it runs. The unified Edit menu records this
// action.
func (w *Window) EndSelectActiveDocument() bool {
	if w == nil {
		return false
	}
	doc := w.GetActiveDocument()
	if doc == nil {
		return false
	}
	if !doc.EndSelect() {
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
func (w *Window) GotoMatchingBraceActiveDocument() bool {
	if w == nil {
		return false
	}
	doc := w.GetActiveDocument()
	if doc == nil {
		return false
	}
	if !doc.GotoMatchingBrace() {
		return false
	}
	w.RefreshSelection()
	w.RefreshPosition()
	return true
}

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
func (w *Window) FindNextSelectedActiveDocument(flags search.SearchFlags) bool {
	if w == nil {
		return false
	}
	doc := w.GetActiveDocument()
	if doc == nil || doc.Backend == nil {
		return false
	}
	start, end := doc.Backend.GetSelection()
	if start > end {
		start, end = end, start
	}
	if start == end {
		return false
	}
	pattern := doc.Backend.GetTextRange(start, end)
	if pattern == "" {
		return false
	}
	res, err := search.NewEngine().FindNext(doc.Backend.GetText(), pattern, end, flags)
	if err != nil || res == nil {
		return false
	}
	doc.Backend.SetSelection(res.Start, res.End)
	doc.Backend.SetCursorPos(res.End)
	w.RefreshSelection()
	w.RefreshPosition()
	return true
}

func (w *Window) FindPreviousSelectedActiveDocument(flags search.SearchFlags) bool {
	if w == nil {
		return false
	}
	doc := w.GetActiveDocument()
	if doc == nil || doc.Backend == nil {
		return false
	}
	start, end := doc.Backend.GetSelection()
	if start > end {
		start, end = end, start
	}
	if start == end {
		return false
	}
	pattern := doc.Backend.GetTextRange(start, end)
	if pattern == "" {
		return false
	}
	hits, err := search.NewEngine().FindAll(doc.Backend.GetText(), pattern, flags)
	if err != nil {
		return false
	}
	found := false
	hitStart, hitEnd := 0, 0
	for _, h := range hits {
		if h.End <= start {
			hitStart, hitEnd, found = h.Start, h.End, true
		} else {
			break
		}
	}
	if !found {
		return false
	}
	doc.Backend.SetSelection(hitStart, hitEnd)
	doc.Backend.SetCursorPos(hitStart)
	w.RefreshSelection()
	w.RefreshPosition()
	return true
}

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

// InverseBookmarksActiveDocument flips every bookmark on the active
// buffer's lines (Search > Inverse Bookmark) through the document's
// InverseBookmarks, which counts lines from the backend text. It
// reports whether the flip ran: a nil window, no document, or no
// backend reports false and changes nothing. Flipping marks changes
// no text, caret, or selection, so no readouts refresh — mirroring
// the clear op. The unified Search menu records this action with its
// live mapper label.
func (w *Window) InverseBookmarksActiveDocument() bool {
	if w == nil {
		return false
	}
	doc := w.GetActiveDocument()
	if doc == nil {
		return false
	}
	return doc.InverseBookmarks()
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

// CopyBookmarkedLinesActiveDocument copies every bookmarked line in the
// active buffer into the window's in-memory bookmark clipboard (Search >
// Copy Bookmarked Lines). It reports whether lines were copied: with no
// window, no document, or no backend, or when nothing is bookmarked, it
// reports false and leaves the clipboard untouched so a prior copy
// survives a miss. A successful copy stores a copy-safe snapshot and
// changes no backend text, so no readouts refresh. The clipboard is
// per-window and in-memory; no system clipboard is claimed.
func (w *Window) CopyBookmarkedLinesActiveDocument() bool {
	if w == nil {
		return false
	}
	doc := w.GetActiveDocument()
	if doc == nil || doc.Backend == nil {
		return false
	}
	lines := strings.Split(doc.Backend.GetText(), "\n")
	copied := doc.CopyBookmarkedLines(lines)
	if len(copied) == 0 {
		return false
	}
	out := make([]string, len(copied))
	copy(out, copied)
	w.bookmarkClipboard = out
	return true
}

// CutBookmarkedLinesActiveDocument cuts every bookmarked line in the
// active buffer into the window's in-memory bookmark clipboard (Search >
// Cut Bookmarked Lines). It reports whether lines were cut: with no
// window, no document, or no backend, or when nothing is bookmarked, it
// reports false and leaves both the text and the clipboard untouched.
// A successful cut overwrites the clipboard with a copy-safe snapshot,
// rewrites the backend without the cut lines (marks clear since line
// numbers shift), and refreshes all three readouts.
func (w *Window) CutBookmarkedLinesActiveDocument() bool {
	if w == nil {
		return false
	}
	doc := w.GetActiveDocument()
	if doc == nil || doc.Backend == nil {
		return false
	}
	lines := strings.Split(doc.Backend.GetText(), "\n")
	remaining, cut := doc.CutBookmarkedLines(lines)
	if len(cut) == 0 {
		return false
	}
	out := make([]string, len(cut))
	copy(out, cut)
	w.bookmarkClipboard = out
	doc.Backend.SetText(strings.Join(remaining, "\n"))
	w.RefreshSummary()
	w.RefreshSelection()
	w.RefreshPosition()
	return true
}

// PasteBookmarkedLinesActiveDocument inserts the window's bookmark
// clipboard before the caret's line (Search > Paste Bookmarked Lines).
// It reports whether lines were pasted: with no window, no document, or
// no backend, or when the clipboard is empty, it reports false and
// changes nothing. Inserted lines arrive unmarked and later bookmarks
// rebase downward through the document model; all three readouts
// refresh on success. The caret is left for the native layer.
func (w *Window) PasteBookmarkedLinesActiveDocument() bool {
	if w == nil {
		return false
	}
	doc := w.GetActiveDocument()
	if doc == nil || doc.Backend == nil {
		return false
	}
	if len(w.bookmarkClipboard) == 0 {
		return false
	}
	lines := strings.Split(doc.Backend.GetText(), "\n")
	at := editor.OffsetLine(doc.Backend.GetText(), doc.Backend.GetCursorPos())
	pasted := make([]string, len(w.bookmarkClipboard))
	copy(pasted, w.bookmarkClipboard)
	doc.Backend.SetText(strings.Join(doc.PasteLinesAt(lines, at, pasted), "\n"))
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
