package bobgui

import (
	"testing"

	"github.com/geany/geany-go/editor"
)

func TestFindDialogBinding(t *testing.T) {
	// Nil windows stay safe with a throwaway state.
	var nilWindow *Window
	if nilWindow.FindDialog() == nil {
		t.Fatal("nil window must yield a state")
	}
	if nilWindow.FindNextFromDialog() {
		t.Fatal("nil window must miss")
	}
	if nilWindow.FindPreviousFromDialog() {
		t.Fatal("nil window previous must miss")
	}
	if n, err := nilWindow.ReplaceAllFromDialog(); n != 0 || err != nil {
		t.Fatalf("nil window must replace nothing: %d, %v", n, err)
	}
	if marked, err := nilWindow.MarkAllFromDialog(); marked != nil || err != nil {
		t.Fatalf("nil window must mark nothing: %v, %v", marked, err)
	}
	// The accessor is stable: repeated calls share one state.
	w := NewWindow()
	if w.FindDialog() != w.FindDialog() {
		t.Fatal("accessor must return the attached state")
	}
	// Round trip: submit a pattern, find from the dialog, replace from it.
	backend := &textBackend{text: "ab ab"}
	w.AddDocument(editor.NewDocument(1, "t.txt", backend))
	d := w.FindDialog()
	d.SubmitPattern("ab")
	d.Replacement = "AB"
	if !w.FindNextFromDialog() {
		t.Fatal("dialog find must report the hit")
	}
	if start, end := backend.GetSelection(); start != 0 || end != 2 {
		t.Fatalf("dialog find must span (0,2): (%d, %d)", start, end)
	}
	n, err := w.ReplaceAllFromDialog()
	if err != nil || n != 2 {
		t.Fatalf("dialog replace must report 2: %d, %v", n, err)
	}
	if backend.text != "AB AB" {
		t.Fatalf("dialog replace must rewrite: %q", backend.text)
	}
	// Stepping never pollutes history: only the explicit submit is there.
	if got := d.History(); len(got) != 1 || got[0] != "ab" {
		t.Fatalf("history must hold only the submit: %v", got)
	}
}

func TestMarkAllFromDialog(t *testing.T) {
	// Mark All from the dialog marks the submitted pattern's lines.
	w := NewWindow()
	w.AddDocument(editor.NewDocument(1, "m.txt", &textBackend{text: "foo\nx foo"}))
	d := w.FindDialog()
	d.SubmitPattern("foo")
	marked, err := w.MarkAllFromDialog()
	if err != nil || len(marked) != 2 || marked[0] != 1 || marked[1] != 2 {
		t.Fatalf("dialog mark-all must report lines 1-2: %v, %v", marked, err)
	}
	if doc := w.GetActiveDocument(); !doc.HasBookmark(1) || !doc.HasBookmark(2) {
		t.Fatal("dialog mark-all must flip bookmarks")
	}
}

func TestSearchMenuItems(t *testing.T) {
	// Nil window and nil bar yield no menu.
	var nilWindow *Window
	if nilWindow.AddSearchMenu(&MenuBar{}) != nil {
		t.Fatal("nil window must yield no menu")
	}
	w := NewWindow()
	if w.AddSearchMenu(nil) != nil {
		t.Fatal("nil bar must yield no menu")
	}
	// The menu holds the four dialog-backed actions plus the four
	// bookmark actions in order; on an empty window they all run and
	// safely do nothing.
	menu := w.AddSearchMenu(&MenuBar{})
	if menu == nil {
		t.Fatal("menu must be created")
	}
	items := menu.Items()
	if len(items) != 9 || items[0].Title != "Find Next" || items[1].Title != "Find Previous" || items[2].Title != "Replace All" || items[3].Title != "Mark All" || items[4].Title != "Toggle Bookmark" || items[5].Title != "Next Bookmark" || items[6].Title != "Previous Bookmark" || items[7].Title != "Clear All Bookmarks" || items[8].Title != "Remove Bookmarked Lines" {
		t.Fatalf("Search menu must hold Find Next, Find Previous, Replace All, Mark All, Toggle Bookmark, Next Bookmark, Previous Bookmark, Clear All Bookmarks, Remove Bookmarked Lines: %+v", items)
	}
	// Search items surface their mapper shortcuts; unbound replace-all, clear-bookmarks, and remove-bookmarked-lines show none.
	if items[0].Shortcut != "F3" || items[1].Shortcut != "SHIFT+F3" || items[2].Shortcut != "" || items[3].Shortcut != "CTRL+M" || items[4].Shortcut != "CTRL+F2" || items[5].Shortcut != "F2" || items[6].Shortcut != "SHIFT+F2" || items[7].Shortcut != "" || items[8].Shortcut != "" {
		t.Fatalf("Search items must show live shortcuts: %+v", items)
	}
	for _, title := range []string{"Find Next", "Find Previous", "Replace All", "Mark All", "Toggle Bookmark", "Next Bookmark", "Previous Bookmark", "Clear All Bookmarks", "Remove Bookmarked Lines"} {
		if !menu.Invoke(title) {
			t.Fatalf("Invoke(%q) must run its action", title)
		}
	}
	// Live chain through the menu: find selects, replace rewrites, mark
	// bookmarks the rewritten line.
	backend := &textBackend{text: "ab ab"}
	w.AddDocument(editor.NewDocument(1, "t.txt", backend))
	d := w.FindDialog()
	d.SubmitPattern("ab")
	d.Replacement = "AB"
	if !menu.Invoke("Find Next") {
		t.Fatal("menu Find Next must run")
	}
	if start, end := backend.GetSelection(); start != 0 || end != 2 {
		t.Fatalf("menu Find Next must span (0,2): (%d, %d)", start, end)
	}
	if !menu.Invoke("Replace All") {
		t.Fatal("menu Replace All must run")
	}
	if backend.text != "AB AB" {
		t.Fatalf("menu Replace All must rewrite: %q", backend.text)
	}
	if !menu.Invoke("Mark All") {
		t.Fatal("menu Mark All must run")
	}
	if doc := w.GetActiveDocument(); !doc.HasBookmark(1) {
		t.Fatal("menu Mark All must bookmark the rewritten line")
	}
	// Find Previous steps back through the dialog pattern from the end.
	backend.SetCursorPos(len(backend.text))
	if !menu.Invoke("Find Previous") {
		t.Fatal("menu Find Previous must run")
	}
	if start, end := backend.GetSelection(); start != 3 || end != 5 {
		t.Fatalf("menu Find Previous must span (3,5): (%d, %d)", start, end)
	}
	if backend.cursor != 3 {
		t.Fatal("menu Find Previous must park at the match start")
	}
	// Bookmark items toggle and jump through the menu.
	bm := NewWindow()
	bar := &textBackend{text: "a\nb\nc"}
	bm.AddDocument(editor.NewDocument(2, "b.txt", bar))
	bmenu := bm.AddSearchMenu(&MenuBar{})
	if bmenu == nil {
		t.Fatal("bookmark menu must be created")
	}
	if !bmenu.Invoke("Toggle Bookmark") {
		t.Fatal("menu Toggle Bookmark must run")
	}
	if doc := bm.GetActiveDocument(); !doc.HasBookmark(1) {
		t.Fatal("menu toggle must mark the caret line")
	}
	bar.SetCursorPos(4)
	if !bmenu.Invoke("Toggle Bookmark") {
		t.Fatal("menu Toggle Bookmark must run")
	}
	bar.SetCursorPos(0)
	if !bmenu.Invoke("Next Bookmark") {
		t.Fatal("menu Next Bookmark must run")
	}
	if got := bar.GetCursorPos(); got != 4 {
		t.Fatalf("menu next must park at line 3: %d", got)
	}
	if !bmenu.Invoke("Previous Bookmark") {
		t.Fatal("menu Previous Bookmark must run")
	}
	if got := bar.GetCursorPos(); got != 0 {
		t.Fatalf("menu previous must park at line 1: %d", got)
	}
	// Clear All Bookmarks empties the marks through the menu.
	if !bmenu.Invoke("Clear All Bookmarks") {
		t.Fatal("menu Clear All Bookmarks must run")
	}
	if doc := bm.GetActiveDocument(); len(doc.BookmarkedLines()) != 0 {
		t.Fatalf("menu clear must empty the marks: %v", doc.BookmarkedLines())
	}
}
