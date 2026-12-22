package bobgui

import (
	"github.com/geany/geany-go/ui"
)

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

// AddSearchMenu surfaces the single unified Search menu on the given
// menu bar: Find Next, Find Previous, Replace All, and Mark All items
// bound to the dialog-backed delegates (so repeats reuse the dialog's
// current pattern, replacement, and flags with no new input), plus
// Toggle Bookmark, Next Bookmark, Previous Bookmark, and Clear All
// Bookmarks bound straight to the window ops. Every item reads its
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
	toggle, _ := w.Keybindings().Shortcut("toggle-bookmark")
	next, _ := w.Keybindings().Shortcut("next-bookmark")
	prev, _ := w.Keybindings().Shortcut("prev-bookmark")
	clear, _ := w.Keybindings().Shortcut("clear-bookmarks")
	remove, _ := w.Keybindings().Shortcut("remove-bookmarked-lines")
	menu.AddItem("Find Next", findNext, func() { w.FindNextFromDialog() })
	menu.AddItem("Find Previous", findPrev, func() { w.FindPreviousFromDialog() })
	menu.AddItem("Replace All", replaceAll, func() { w.ReplaceAllFromDialog() })
	menu.AddItem("Mark All", markAll, func() { w.MarkAllFromDialog() })
	menu.AddItem("Toggle Bookmark", toggle, func() { w.ToggleBookmarkActiveLine() })
	menu.AddItem("Next Bookmark", next, func() { w.GotoNextBookmarkActiveDocument() })
	menu.AddItem("Previous Bookmark", prev, func() { w.GotoPreviousBookmarkActiveDocument() })
	menu.AddItem("Clear All Bookmarks", clear, func() { w.ClearAllBookmarksActiveDocument() })
	menu.AddItem("Remove Bookmarked Lines", remove, func() { w.RemoveBookmarkedLinesActiveDocument() })
	return menu
}
