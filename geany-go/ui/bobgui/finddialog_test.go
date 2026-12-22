package bobgui

import (
	"path/filepath"
	"testing"

	"github.com/geany/geany-go/editor"
	"github.com/geany/geany-go/search"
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

func TestFindInFilesFromDialog(t *testing.T) {
	// Nil window reports and stores nothing.
	var nilWindow *Window
	if hits, err := nilWindow.FindInFilesFromDialog(); hits != nil || err != nil {
		t.Fatalf("nil window must report nothing: %v, %v", hits, err)
	}
	if nilWindow.SearchResults() != nil {
		t.Fatal("nil window must store nothing")
	}
	w := NewWindow()
	if got := w.SearchResults(); got != nil {
		t.Fatalf("fresh window must store nothing: %v", got)
	}
	// Empty pattern and empty directory run nothing and store nothing.
	root := t.TempDir()
	writeRaw(t, filepath.Join(root, "a.txt"), []byte("hello\n"))
	writeRaw(t, filepath.Join(root, "b.md"), []byte("hello\n"))
	d := w.FindDialog()
	if hits, err := w.FindInFilesFromDialog(); hits != nil || err != nil {
		t.Fatalf("empty pattern and directory must report nothing: %v, %v", hits, err)
	}
	d.SubmitPattern("hello")
	if hits, err := w.FindInFilesFromDialog(); hits != nil || err != nil {
		t.Fatalf("empty directory must report nothing: %v, %v", hits, err)
	}
	// Missing directory errors and stores nothing.
	d.Directory = filepath.Join(root, "missing")
	if hits, err := w.FindInFilesFromDialog(); err == nil || hits != nil {
		t.Fatalf("missing dir must error: %v, %v", hits, err)
	}
	if got := w.SearchResults(); got != nil {
		t.Fatalf("failed run must store nothing: %v", got)
	}
	// Bad regex errors and stores nothing.
	d.Directory = root
	d.Flags = search.SearchFlags{Regex: true}
	d.SubmitPattern("(")
	if hits, err := w.FindInFilesFromDialog(); err == nil || hits != nil {
		t.Fatalf("bad regex must error: %v, %v", hits, err)
	}
	// Live run honors the extension filter and stores copy-safe hits.
	d.Flags = search.SearchFlags{}
	d.SubmitPattern("hello")
	d.Extensions = []string{".txt"}
	hits, err := w.FindInFilesFromDialog()
	if err != nil || len(hits) != 1 {
		t.Fatalf("filtered run = %v, %v; want 1 hit", hits, err)
	}
	if hits[0].Line != 1 || hits[0].Text != "hello" || filepath.Ext(hits[0].Path) != ".txt" {
		t.Fatalf("hit wrong: %+v", hits[0])
	}
	if stored := w.SearchResults(); len(stored) != 1 {
		t.Fatalf("stored results wrong: %v", stored)
	}
	hits[0].Text = "mutated"
	if w.SearchResults()[0].Text != "hello" {
		t.Fatal("stored results must survive caller mutation")
	}
	// Clearing the filter searches every file.
	d.Extensions = nil
	hits, err = w.FindInFilesFromDialog()
	if err != nil || len(hits) != 2 {
		t.Fatalf("unfiltered run = %v, %v; want 2 hits", hits, err)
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
	// The menu holds the four dialog-backed actions, Go to Matching
	// Brace, the two select-and-find actions, plus the nine bookmark
	// actions, Find in Files, Compare Documents, and Next/Previous
	// Difference in order; on an empty window they all run and
	// safely do nothing.
	menu := w.AddSearchMenu(&MenuBar{})
	if menu == nil {
		t.Fatal("menu must be created")
	}
	items := menu.Items()
	if len(items) != 21 || items[0].Title != "Find Next" || items[1].Title != "Find Previous" || items[2].Title != "Replace All" || items[3].Title != "Mark All" || items[4].Title != "Go to Matching Brace" || items[5].Title != "Select and Find Next" || items[6].Title != "Select and Find Previous" || items[7].Title != "Toggle Bookmark" || items[8].Title != "Next Bookmark" || items[9].Title != "Previous Bookmark" || items[10].Title != "Clear All Bookmarks" || items[11].Title != "Remove Bookmarked Lines" || items[12].Title != "Copy Bookmarked Lines" || items[13].Title != "Cut Bookmarked Lines" || items[14].Title != "Paste Bookmarked Lines" || items[15].Title != "Inverse Bookmark" || items[16].Title != "Find in Files" || items[17].Title != "Compare Documents" || items[18].Title != "Next Difference" || items[19].Title != "Previous Difference" || items[20].Title != "Clear Active Compare" {
		t.Fatalf("Search menu must hold Find Next, Find Previous, Replace All, Mark All, Go to Matching Brace, Select and Find Next/Previous, Toggle Bookmark, Next Bookmark, Previous Bookmark, Clear All Bookmarks, Remove Bookmarked Lines, Copy Bookmarked Lines, Cut Bookmarked Lines, Paste Bookmarked Lines, Inverse Bookmark, Find in Files, Compare Documents, Next Difference, Previous Difference, Clear Active Compare: %+v", items)
	}
	// Search items surface their mapper shortcuts; unbound replace-all, clear-bookmarks, remove-bookmarked-lines, copy/cut/paste-bookmarked-lines, inverse-bookmark, and clear-compare show none, while select-and-find and find-in-files show their shipped keys.
	if items[0].Shortcut != "F3" || items[1].Shortcut != "SHIFT+F3" || items[2].Shortcut != "" || items[3].Shortcut != "CTRL+M" || items[4].Shortcut != "CTRL+B" || items[5].Shortcut != "CTRL+F3" || items[6].Shortcut != "CTRL+SHIFT+F3" || items[7].Shortcut != "CTRL+F2" || items[8].Shortcut != "F2" || items[9].Shortcut != "SHIFT+F2" || items[10].Shortcut != "" || items[11].Shortcut != "" || items[12].Shortcut != "" || items[13].Shortcut != "" || items[14].Shortcut != "" || items[15].Shortcut != "" || items[16].Shortcut != "CTRL+SHIFT+F" || items[17].Shortcut != "ALT+D" || items[18].Shortcut != "" || items[19].Shortcut != "" || items[20].Shortcut != "" {
		t.Fatalf("Search items must show live shortcuts: %+v", items)
	}
	for _, title := range []string{"Find Next", "Find Previous", "Replace All", "Mark All", "Go to Matching Brace", "Select and Find Next", "Select and Find Previous", "Toggle Bookmark", "Next Bookmark", "Previous Bookmark", "Clear All Bookmarks", "Remove Bookmarked Lines", "Copy Bookmarked Lines", "Cut Bookmarked Lines", "Paste Bookmarked Lines", "Inverse Bookmark", "Find in Files", "Compare Documents", "Next Difference", "Previous Difference", "Clear Active Compare"} {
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
	// Menu-driven inverse clears the marked line on the one-line buffer.
	if !menu.Invoke("Inverse Bookmark") {
		t.Fatal("menu Inverse Bookmark must run")
	}
	if doc := w.GetActiveDocument(); len(doc.BookmarkedLines()) != 0 {
		t.Fatalf("menu inverse must clear the single marked line: %v", doc.BookmarkedLines())
	}
	// Menu-driven Find in Files searches the dialog directory.
	fifRoot := t.TempDir()
	writeRaw(t, filepath.Join(fifRoot, "hit.txt"), []byte("needle here\n"))
	d.SubmitPattern("needle")
	d.Directory = fifRoot
	d.Extensions = nil
	if !menu.Invoke("Find in Files") {
		t.Fatal("menu Find in Files must run")
	}
	if stored := w.SearchResults(); len(stored) != 1 || stored[0].Text != "needle here" {
		t.Fatalf("menu find-in-files must store the hit: %v", stored)
	}
	d.SubmitPattern("ab") // restore the pattern the step-back chain below needs
	// Menu-driven Compare Documents diffs the active pair.
	cw := NewWindow()
	cw.AddDocument(editor.NewDocument(10, "c1.txt", &textBackend{text: "a\nb"}))
	cw.AddDocument(editor.NewDocument(11, "c2.txt", &textBackend{text: "a\nx"}))
	cmenu := cw.AddSearchMenu(&MenuBar{})
	if cmenu == nil {
		t.Fatal("compare menu must be created")
	}
	if !cmenu.Invoke("Compare Documents") {
		t.Fatal("menu Compare Documents must run")
	}
	if !cw.IsCompareVisible() {
		t.Fatal("menu Compare Documents must open the view")
	}
	if !cmenu.Invoke("Next Difference") {
		t.Fatal("menu Next Difference must run")
	}
	if cur, _ := cw.CurrentCompareDifference(); cur.Text != "x" {
		t.Fatalf("menu Next must land on Add x: %+v", cur)
	}
	if !cmenu.Invoke("Previous Difference") {
		t.Fatal("menu Previous Difference must run")
	}
	if cur, _ := cw.CurrentCompareDifference(); cur.Text != "b" {
		t.Fatalf("menu Previous must return to Del b: %+v", cur)
	}
	if !cmenu.Invoke("Clear Active Compare") {
		t.Fatal("menu Clear Active Compare must run")
	}
	if cw.IsCompareVisible() || cw.RenderCompareRows() != nil {
		t.Fatal("menu Clear must close the view")
	}
	rows, ok := cw.CompareActiveDocumentWithNext()
	if !ok {
		t.Fatal("menu compare must report a comparison")
	}
	if changed := editor.DiffChanged(rows); len(changed) != 2 || changed[0].Text != "b" || changed[1].Text != "x" {
		t.Fatalf("menu compare must diff b vs x: %+v", changed)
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
	// Go to Matching Brace jumps across the bracket pair and back.
	backend.SetText("(ab)")
	backend.SetCursorPos(0)
	if !menu.Invoke("Go to Matching Brace") {
		t.Fatal("menu Go to Matching Brace must run")
	}
	if got := backend.GetCursorPos(); got != 3 {
		t.Fatalf("menu brace must land on the closer: %d", got)
	}
	if !menu.Invoke("Go to Matching Brace") {
		t.Fatal("menu Go to Matching Brace must run again")
	}
	if got := backend.GetCursorPos(); got != 0 {
		t.Fatalf("menu brace must land back on the opener: %d", got)
	}
	// Select and Find Next/Previous use the selection as the pattern.
	backend.SetText("ab ab ab")
	backend.SetSelection(0, 2)
	if !menu.Invoke("Select and Find Next") {
		t.Fatal("menu Select and Find Next must run")
	}
	if start, end := backend.GetSelection(); start != 3 || end != 5 {
		t.Fatalf("menu selection find must span (3,5): (%d, %d)", start, end)
	}
	if !menu.Invoke("Select and Find Previous") {
		t.Fatal("menu Select and Find Previous must run")
	}
	if start, end := backend.GetSelection(); start != 0 || end != 2 {
		t.Fatalf("menu selection find must step back to (0,2): (%d, %d)", start, end)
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

func TestSearchMenuInvokeShortcut(t *testing.T) {
	w := NewWindow()
	menu := w.AddSearchMenu(&MenuBar{})
	// Equivalent spellings resolve to the recorded shortcut.
	if !menu.InvokeShortcut("f3") {
		t.Fatal("lowercase press must dispatch")
	}
	if !menu.InvokeShortcut("F3") {
		t.Fatal("uppercase press must dispatch")
	}
	// Unknown keys, empty presses, and nil menus match nothing.
	if menu.InvokeShortcut("ctrl+q") {
		t.Fatal("unknown press must miss")
	}
	if menu.InvokeShortcut("") || menu.InvokeShortcut("   ") {
		t.Fatal("empty press must miss")
	}
	var nilMenu *Menu
	if nilMenu.InvokeShortcut("f3") {
		t.Fatal("nil menu must miss")
	}
	// End to end: the submitted pattern dispatches through F3 and selects.
	backend := &textBackend{text: "ab ab"}
	w.AddDocument(editor.NewDocument(1, "t.txt", backend))
	d := w.FindDialog()
	d.SubmitPattern("ab")
	if !menu.InvokeShortcut("f3") {
		t.Fatal("dispatched find-next must run")
	}
	if start, end := backend.GetSelection(); start != 0 || end != 2 {
		t.Fatalf("dispatched find must span (0,2): (%d, %d)", start, end)
	}
	// Remapping find-next updates what a fresh menu dispatches.
	if err := w.Keybindings().SetShortcut("find-next", "ctrl+q"); err != nil {
		t.Fatal(err)
	}
	fresh := w.AddSearchMenu(&MenuBar{})
	if got := fresh.Items()[0].Shortcut; got != "CTRL+Q" {
		t.Fatalf("remapped shortcut must surface: %q", got)
	}
	if !fresh.InvokeShortcut("ctrl+q") {
		t.Fatal("dispatched remap must run")
	}
	if fresh.InvokeShortcut("f3") {
		t.Fatal("stale press must miss after remap")
	}
}
