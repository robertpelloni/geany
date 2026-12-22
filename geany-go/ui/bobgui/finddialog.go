package bobgui

import (
	"github.com/geany/geany-go/search"
	"github.com/geany/geany-go/ui"
)

// FindInFilesFromDialog searches the dialog's directory tree for the
// dialog's current pattern, flags, and extension filter (Search >
// Find in Files), storing the hits as the window's search results
// and returning them. It scans with no cap counts — the dialog has
// no cap fields, so narrowing waits for that surface. A nil window,
// an empty pattern, or an empty directory reports nil with no error;
// a missing directory or a bad regex reports nil with the engine
// error and stores nothing. The unified Search menu records this
// action with its live mapper label; the directory and filter come
// from the dialog state the native folder picker fills.

// SearchResults returns a copy of the window's last Find in Files hit
// list. A nil window or no run yet reports nil; mutating the return
// never disturbs the stored list.
func (w *Window) SearchResults() []search.FileHit {
	if w == nil {
		return nil
	}
	return append([]search.FileHit(nil), w.searchResults...)
}

func (w *Window) FindInFilesFromDialog() ([]search.FileHit, error) {
	if w == nil {
		return nil, nil
	}
	d := w.FindDialog()
	if d.Pattern == "" || d.Directory == "" {
		return nil, nil
	}
	hits, err := search.NewEngine().FindInFiles(d.Directory, d.Pattern, d.Flags, d.Extensions, 0, 0)
	if err != nil {
		return nil, err
	}
	w.searchResults = append([]search.FileHit(nil), hits...)
	return hits, nil
}

// FindDialog returns the window's Find/Replace dialog state, creating it
// on first use so the Search surface never hits a nil pointer before the
// native dialog attaches. A nil window gets a throwaway state so dialog
// paths need no guards; only the attached instance accumulates.
func (w *Window) FindDialog() *ui.FindDialog {
	if w == nil {
		return &ui.FindDialog{}
	}
	if w.findDialog == nil {
		w.findDialog = &ui.FindDialog{}
	}
	return w.findDialog
}

// FindNextFromDialog runs the dialog's current pattern and flags against
// the active document (Search > Find Next from the Find dialog),
// selecting the match and parking the caret at the match end. It
// reports whether a match was found; a nil window reports false.
func (w *Window) FindNextFromDialog() bool {
	if w == nil {
		return false
	}
	d := w.FindDialog()
	return w.FindNextActiveDocument(d.Pattern, d.Flags)
}

// ReplaceAllFromDialog replaces the dialog's current pattern with its
// replacement text across the active buffer (Search > Replace All from
// the Replace dialog), reporting how many substitutions ran. A nil
// window reports zero with no error; other failures follow
// ReplaceAllActiveDocument.
func (w *Window) ReplaceAllFromDialog() (int, error) {
	if w == nil {
		return 0, nil
	}
	d := w.FindDialog()
	return w.ReplaceAllActiveDocument(d.Pattern, d.Replacement, d.Flags)
}

// FindPreviousFromDialog runs the dialog's current pattern and flags
// backwards from the caret (Search > Find Previous, Shift+F3). It
// reports whether a match was found; a nil window reports false.
func (w *Window) FindPreviousFromDialog() bool {
	if w == nil {
		return false
	}
	d := w.FindDialog()
	return w.FindPreviousActiveDocument(d.Pattern, d.Flags)
}

// MarkAllFromDialog marks the dialog's current pattern across the
// active buffer (Search > Mark All from the Find dialog), returning the
// marked 1-based line numbers. A nil window reports nil with no error;
// other failures follow MarkAllActiveDocument.
func (w *Window) MarkAllFromDialog() ([]int, error) {
	if w == nil {
		return nil, nil
	}
	d := w.FindDialog()
	return w.MarkAllActiveDocument(d.Pattern, d.Flags)
}

// FindNextSelectedFromDialog uses the active buffer's selected text as
// the pattern (Search > Select and Find Next), finding the next
// occurrence after the selection with the dialog's flags. It reports
// whether a match was found; a nil window reports false.
func (w *Window) FindNextSelectedFromDialog() bool {
	if w == nil {
		return false
	}
	d := w.FindDialog()
	return w.FindNextSelectedActiveDocument(d.Flags)
}

// FindPreviousSelectedFromDialog uses the active buffer's selected text
// as the pattern (Search > Select and Find Previous), finding the last
// occurrence before the selection with the dialog's flags. It reports
// whether a match was found; a nil window reports false.
func (w *Window) FindPreviousSelectedFromDialog() bool {
	if w == nil {
		return false
	}
	d := w.FindDialog()
	return w.FindPreviousSelectedActiveDocument(d.Flags)
}

// AddSearchMenu surfaces the single unified Search menu on the given
// menu bar: Find Next, Find Previous, Replace All, and Mark All items
// bound to the dialog-backed delegates (so repeats reuse the dialog's
// current pattern, replacement, and flags with no new input), Go to
// Matching Brace bound straight to the window op, Select and Find
// Next/Previous bound to the selection-backed dialog delegates, plus
// Toggle Bookmark, Next Bookmark, Previous Bookmark, Clear All
// Bookmarks, Remove Bookmarked Lines, Copy/Cut/Paste Bookmarked Lines,
// Inverse Bookmark bound straight to the window ops, Find in
// Files bound to the dialog-backed delegate, Compare Documents
// bound straight to the active-vs-next diff op with Next/Previous
// Difference stepping the view cursor over its changes and Clear
// Active Compare closing the pane. Every item reads
// its
// label from the window's
// shared keybindings manager at build time, so remapping a shortcut
// updates what the menu shows. It returns the created menu, or nil
// when there is no window, no bar, or the bar yields an unexpected
// menu type.
func (w *Window) AddSearchMenu(bar ui.MenuBar) *Menu {
	if w == nil || bar == nil {
		return nil
	}
	menu, ok := bar.AddMenu("Search").(*Menu)
	if !ok {
		return nil
	}
	findNext, _ := w.Keybindings().Shortcut("find-next")
	findPrev, _ := w.Keybindings().Shortcut("find-prev")
	replaceAll, _ := w.Keybindings().Shortcut("replace-all")
	markAll, _ := w.Keybindings().Shortcut("mark-all")
	brace, _ := w.Keybindings().Shortcut("goto-matching-brace")
	nextSel, _ := w.Keybindings().Shortcut("find-next-selected")
	prevSel, _ := w.Keybindings().Shortcut("find-prev-selected")
	toggle, _ := w.Keybindings().Shortcut("toggle-bookmark")
	next, _ := w.Keybindings().Shortcut("next-bookmark")
	prev, _ := w.Keybindings().Shortcut("prev-bookmark")
	clear, _ := w.Keybindings().Shortcut("clear-bookmarks")
	remove, _ := w.Keybindings().Shortcut("remove-bookmarked-lines")
	copyLines, _ := w.Keybindings().Shortcut("copy-bookmarked-lines")
	cutLines, _ := w.Keybindings().Shortcut("cut-bookmarked-lines")
	pasteLines, _ := w.Keybindings().Shortcut("paste-bookmarked-lines")
	inverse, _ := w.Keybindings().Shortcut("inverse-bookmark")
	findInFiles, _ := w.Keybindings().Shortcut("find-in-files")
	compare, _ := w.Keybindings().Shortcut("compare-documents")
	nextDiff, _ := w.Keybindings().Shortcut("compare-next-change")
	prevDiff, _ := w.Keybindings().Shortcut("compare-prev-change")
	clearCompare, _ := w.Keybindings().Shortcut("clear-compare")
	menu.AddItem("Find Next", findNext, func() { w.FindNextFromDialog() })
	menu.AddItem("Find Previous", findPrev, func() { w.FindPreviousFromDialog() })
	menu.AddItem("Replace All", replaceAll, func() { w.ReplaceAllFromDialog() })
	menu.AddItem("Mark All", markAll, func() { w.MarkAllFromDialog() })
	menu.AddItem("Go to Matching Brace", brace, func() { w.GotoMatchingBraceActiveDocument() })
	menu.AddItem("Select and Find Next", nextSel, func() { w.FindNextSelectedFromDialog() })
	menu.AddItem("Select and Find Previous", prevSel, func() { w.FindPreviousSelectedFromDialog() })
	menu.AddItem("Toggle Bookmark", toggle, func() { w.ToggleBookmarkActiveLine() })
	menu.AddItem("Next Bookmark", next, func() { w.GotoNextBookmarkActiveDocument() })
	menu.AddItem("Previous Bookmark", prev, func() { w.GotoPreviousBookmarkActiveDocument() })
	menu.AddItem("Clear All Bookmarks", clear, func() { w.ClearAllBookmarksActiveDocument() })
	menu.AddItem("Remove Bookmarked Lines", remove, func() { w.RemoveBookmarkedLinesActiveDocument() })
	menu.AddItem("Copy Bookmarked Lines", copyLines, func() { w.CopyBookmarkedLinesActiveDocument() })
	menu.AddItem("Cut Bookmarked Lines", cutLines, func() { w.CutBookmarkedLinesActiveDocument() })
	menu.AddItem("Paste Bookmarked Lines", pasteLines, func() { w.PasteBookmarkedLinesActiveDocument() })
	menu.AddItem("Inverse Bookmark", inverse, func() { w.InverseBookmarksActiveDocument() })
	menu.AddItem("Find in Files", findInFiles, func() { w.FindInFilesFromDialog() })
	menu.AddItem("Compare Documents", compare, func() { w.ShowCompareDocuments() })
	menu.AddItem("Next Difference", nextDiff, func() { w.NextCompareDifference() })
	menu.AddItem("Previous Difference", prevDiff, func() { w.PreviousCompareDifference() })
	menu.AddItem("Clear Active Compare", clearCompare, func() { w.HideCompareDocuments() })
	return menu
}
