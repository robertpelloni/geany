package bobgui

import (
	"testing"

	"github.com/geany/geany-go/editor"
)

func TestHideSelectedLinesActiveDocument(t *testing.T) {
	// Nil window, empty window, and backend-less doc hide nothing.
	var nilWindow *Window
	if nilWindow.HideSelectedLinesActiveDocument() {
		t.Fatal("nil window must hide nothing")
	}
	if nilWindow.ShowAllLinesActiveDocument() {
		t.Fatal("nil window must show nothing")
	}
	w := NewWindow()
	if w.HideSelectedLinesActiveDocument() {
		t.Fatal("empty window must hide nothing")
	}
	if w.ShowAllLinesActiveDocument() {
		t.Fatal("empty window must show nothing")
	}
	w.AddDocument(editor.NewDocument(1, "bare.txt", nil))
	if w.HideSelectedLinesActiveDocument() {
		t.Fatal("backend-less doc must hide nothing")
	}
	// A span across lines 1-2 hides both; line 3 stays visible.
	v := NewWindow()
	backend := &textBackend{text: "a\nb\nc"}
	v.AddDocument(editor.NewDocument(2, "t.txt", backend))
	backend.SetSelection(0, 3)
	if !v.HideSelectedLinesActiveDocument() {
		t.Fatal("hide must report a hide")
	}
	doc := v.GetActiveDocument()
	if !doc.IsLineHidden(1) || !doc.IsLineHidden(2) || doc.IsLineHidden(3) {
		t.Fatalf("lines 1-2 must hide, line 3 must not: %v", doc.HiddenLines())
	}
	// Reversed selections normalize to the same lines.
	fresh := NewWindow()
	fresh.AddDocument(editor.NewDocument(3, "u.txt", &textBackend{text: "a\nb\nc"}))
	fresh.GetActiveDocument().Backend.SetSelection(3, 0)
	if !fresh.HideSelectedLinesActiveDocument() {
		t.Fatal("reversed hide must report a hide")
	}
	fdoc := fresh.GetActiveDocument()
	if !fdoc.IsLineHidden(1) || !fdoc.IsLineHidden(2) || fdoc.IsLineHidden(3) {
		t.Fatalf("reversed hide must match: %v", fdoc.HiddenLines())
	}
	// An empty selection hides the caret's single line.
	empty := NewWindow()
	empty.AddDocument(editor.NewDocument(4, "e.txt", &textBackend{text: "a\nb\nc"}))
	empty.GetActiveDocument().Backend.SetSelection(0, 0)
	if !empty.HideSelectedLinesActiveDocument() {
		t.Fatal("collapsed hide must report a hide")
	}
	edoc := empty.GetActiveDocument()
	if !edoc.IsLineHidden(1) || edoc.IsLineHidden(2) {
		t.Fatalf("collapsed hide must pin line 1: %v", edoc.HiddenLines())
	}
	// Show-all reveals everything, backend or not.
	if !v.ShowAllLinesActiveDocument() {
		t.Fatal("show-all must report a show")
	}
	if len(doc.HiddenLines()) != 0 {
		t.Fatalf("show-all must reveal all: %v", doc.HiddenLines())
	}
	if !w.ShowAllLinesActiveDocument() {
		t.Fatal("backend-less show-all must still report a show")
	}
}

func TestViewMenuItems(t *testing.T) {
	// Nil window and nil bar yield no menu.
	var nilWindow *Window
	if nilWindow.AddViewMenu(&MenuBar{}) != nil {
		t.Fatal("nil window must yield no menu")
	}
	w := NewWindow()
	if w.AddViewMenu(nil) != nil {
		t.Fatal("nil bar must yield no menu")
	}
	// The menu holds Hide Selected Lines, Show All Lines, Document Map,
	// the four Show Symbol toggles, Word Wrap, the three Zoom controls,
	// the two chrome toggles, Synchronize Scrolling, and Next/Previous
	// Tab in order; Toggle Full Screen and the tab items carry the
	// shipped shortcuts while the rest are unbound. On an empty window
	// they run and safely do nothing.
	menu := w.AddViewMenu(&MenuBar{})
	if menu == nil {
		t.Fatal("menu must be created")
	}
	items := menu.Items()
	if len(items) != 16 || items[0].Title != "Hide Selected Lines" || items[1].Title != "Show All Lines" || items[2].Title != "Document Map" || items[3].Title != "Show Whitespace" || items[4].Title != "Show End of Line" || items[5].Title != "Show Indent Guide" || items[6].Title != "Show Line Numbers" || items[7].Title != "Word Wrap" || items[8].Title != "Zoom In" || items[9].Title != "Zoom Out" || items[10].Title != "Restore Default Zoom" || items[11].Title != "Toggle Full Screen" || items[12].Title != "Always on Top" || items[13].Title != "Synchronize Scrolling" || items[14].Title != "Next Tab" || items[15].Title != "Previous Tab" {
		t.Fatalf("View menu must hold Hide Selected Lines, Show All Lines, Document Map, Show Whitespace, Show End of Line, Show Indent Guide, Show Line Numbers, Word Wrap, Zoom In, Zoom Out, Restore Default Zoom, Toggle Full Screen, Always on Top, Synchronize Scrolling, Next Tab, Previous Tab: %+v", items)
	}
	if items[0].Shortcut != "" || items[1].Shortcut != "" || items[2].Shortcut != "" || items[3].Shortcut != "" || items[4].Shortcut != "" || items[5].Shortcut != "" || items[6].Shortcut != "" || items[7].Shortcut != "" || items[8].Shortcut != "" || items[9].Shortcut != "" || items[10].Shortcut != "" || items[11].Shortcut != "F11" || items[12].Shortcut != "" || items[13].Shortcut != "" || items[14].Shortcut != "CTRL+TAB" || items[15].Shortcut != "CTRL+SHIFT+TAB" {
		t.Fatalf("shipped labels must show F11 plus tab shortcuts: %+v", items)
	}
	for _, title := range []string{"Hide Selected Lines", "Show All Lines", "Document Map", "Show Whitespace", "Show End of Line", "Show Indent Guide", "Show Line Numbers", "Word Wrap", "Zoom In", "Zoom Out", "Restore Default Zoom", "Toggle Full Screen", "Always on Top", "Synchronize Scrolling", "Next Tab", "Previous Tab"} {
		if !menu.Invoke(title) {
			t.Fatalf("Invoke(%q) must run its action", title)
		}
	}
	// Menu-driven hide and show round-trip on a live buffer.
	backend := &textBackend{text: "a\nb\nc"}
	w.AddDocument(editor.NewDocument(1, "t.txt", backend))
	backend.SetSelection(0, 3)
	if !menu.Invoke("Hide Selected Lines") {
		t.Fatal("menu hide must run")
	}
	doc := w.GetActiveDocument()
	if !doc.IsLineHidden(1) || !doc.IsLineHidden(2) || doc.IsLineHidden(3) {
		t.Fatalf("menu hide must hide lines 1-2: %v", doc.HiddenLines())
	}
	if !menu.Invoke("Show All Lines") {
		t.Fatal("menu show-all must run")
	}
	if len(doc.HiddenLines()) != 0 {
		t.Fatalf("menu show-all must reveal all: %v", doc.HiddenLines())
	}
}

func TestToggleDocumentMap(t *testing.T) {
	// Nil window probes false and toggles nothing.
	var nilWindow *Window
	if nilWindow.IsDocumentMapVisible() {
		t.Fatal("nil window must probe hidden")
	}
	if nilWindow.ToggleDocumentMap() {
		t.Fatal("nil window must toggle nothing")
	}
	// Fresh windows start hidden; toggles flip the shared backend.
	w := NewWindow()
	if w.IsDocumentMapVisible() {
		t.Fatal("fresh window must probe hidden")
	}
	if !w.ToggleDocumentMap() {
		t.Fatal("live toggle must report a toggle")
	}
	if !w.IsDocumentMapVisible() {
		t.Fatal("toggled window must probe visible")
	}
	if w.docMap.Width() != 120 {
		t.Fatalf("toggle must keep backend defaults: %d", w.docMap.Width())
	}
	if !w.ToggleDocumentMap() {
		t.Fatal("second toggle must report a toggle")
	}
	if w.IsDocumentMapVisible() {
		t.Fatal("twice-toggled window must probe hidden")
	}
	// Menu-driven toggles run through the same op.
	menu := w.AddViewMenu(&MenuBar{})
	if !menu.Invoke("Document Map") {
		t.Fatal("menu document map must run")
	}
	if !w.IsDocumentMapVisible() {
		t.Fatal("menu toggle must probe visible")
	}
}

func TestToggleSynchronizedScrolling(t *testing.T) {
	// Nil window probes disabled and toggles nothing.
	var nilWindow *Window
	if nilWindow.IsSynchronizedScrollingEnabled() {
		t.Fatal("nil window must probe disabled")
	}
	if nilWindow.ToggleSynchronizedScrolling() {
		t.Fatal("nil window must toggle nothing")
	}
	// Fresh windows probe disabled; toggles flip the shared group.
	w := NewWindow()
	if w.syncScroll == nil {
		t.Fatal("NewWindow must install a sync group")
	}
	if w.IsSynchronizedScrollingEnabled() {
		t.Fatal("fresh window must probe disabled")
	}
	if !w.ToggleSynchronizedScrolling() {
		t.Fatal("live toggle must report a toggle")
	}
	if !w.IsSynchronizedScrollingEnabled() {
		t.Fatal("toggled window must probe enabled")
	}
	// An enabled group mirrors primary scrolls onto the secondary pane.
	w.syncScroll.ScrollPrimary(7)
	if primary, secondary := w.syncScroll.Offsets(); primary != 7 || secondary != 7 {
		t.Fatalf("enabled group must mirror: (%d, %d)", primary, secondary)
	}
	if !w.ToggleSynchronizedScrolling() {
		t.Fatal("second toggle must report a toggle")
	}
	if w.IsSynchronizedScrollingEnabled() {
		t.Fatal("twice-toggled window must probe disabled")
	}
	// Menu-driven toggle runs through the same op.
	menu := w.AddViewMenu(&MenuBar{})
	if !menu.Invoke("Synchronize Scrolling") {
		t.Fatal("menu sync must run")
	}
	if !w.IsSynchronizedScrollingEnabled() {
		t.Fatal("menu toggle must probe enabled")
	}
}

func TestToggleShowSymbols(t *testing.T) {
	// Nil window probes hidden and toggles nothing on all four flags.
	var nilWindow *Window
	if nilWindow.IsShowingWhitespace() || nilWindow.IsShowingEndOfLine() || nilWindow.IsShowingIndentGuide() || nilWindow.IsShowingLineNumbers() {
		t.Fatal("nil window must probe all hidden")
	}
	if nilWindow.ToggleShowWhitespace() || nilWindow.ToggleShowEndOfLine() || nilWindow.ToggleShowIndentGuide() || nilWindow.ToggleShowLineNumbers() {
		t.Fatal("nil window must toggle nothing")
	}
	// Fresh windows probe all hidden; each toggle flips only its flag.
	w := NewWindow()
	if w.IsShowingWhitespace() || w.IsShowingEndOfLine() || w.IsShowingIndentGuide() || w.IsShowingLineNumbers() {
		t.Fatal("fresh window must probe all hidden")
	}
	if !w.ToggleShowWhitespace() || !w.IsShowingWhitespace() {
		t.Fatal("whitespace toggle must flip and probe visible")
	}
	if w.IsShowingEndOfLine() || w.IsShowingIndentGuide() || w.IsShowingLineNumbers() {
		t.Fatal("whitespace toggle must leave the other flags hidden")
	}
	if !w.ToggleShowEndOfLine() || !w.ToggleShowIndentGuide() || !w.ToggleShowLineNumbers() {
		t.Fatal("remaining toggles must report toggles")
	}
	if !w.IsShowingEndOfLine() || !w.IsShowingIndentGuide() || !w.IsShowingLineNumbers() {
		t.Fatal("all flags must probe visible after toggling")
	}
	if !w.ToggleShowWhitespace() || w.IsShowingWhitespace() {
		t.Fatal("second whitespace toggle must flip back to hidden")
	}
	// Menu-driven toggles run through the same ops.
	menu := w.AddViewMenu(&MenuBar{})
	if !menu.Invoke("Show Whitespace") {
		t.Fatal("menu whitespace must run")
	}
	if !w.IsShowingWhitespace() {
		t.Fatal("menu whitespace toggle must probe visible")
	}
	if !menu.Invoke("Show End of Line") || !menu.Invoke("Show Indent Guide") || !menu.Invoke("Show Line Numbers") {
		t.Fatal("menu symbol toggles must run")
	}
}

func TestToggleWordWrap(t *testing.T) {
	// Nil window probes off and toggles nothing.
	var nilWindow *Window
	if nilWindow.IsWordWrapEnabled() {
		t.Fatal("nil window must probe wrap off")
	}
	if nilWindow.ToggleWordWrap() {
		t.Fatal("nil window must toggle nothing")
	}
	// Fresh windows probe off with the widget default; toggles flip.
	w := NewWindow()
	if w.IsWordWrapEnabled() {
		t.Fatal("fresh window must probe wrap off")
	}
	if !w.ToggleWordWrap() || !w.IsWordWrapEnabled() {
		t.Fatal("wrap toggle must flip and probe on")
	}
	if !w.ToggleWordWrap() || w.IsWordWrapEnabled() {
		t.Fatal("second wrap toggle must flip back to off")
	}
	// Menu-driven toggles run through the same op.
	menu := w.AddViewMenu(&MenuBar{})
	if !menu.Invoke("Word Wrap") {
		t.Fatal("menu word wrap must run")
	}
	if !w.IsWordWrapEnabled() {
		t.Fatal("menu wrap toggle must probe on")
	}
}

func TestToggleWindowChrome(t *testing.T) {
	// Nil window probes normal chrome and toggles nothing.
	var nilWindow *Window
	if nilWindow.IsFullScreen() || nilWindow.IsAlwaysOnTop() {
		t.Fatal("nil window must probe normal chrome")
	}
	if nilWindow.ToggleFullScreen() || nilWindow.ToggleAlwaysOnTop() {
		t.Fatal("nil window must toggle nothing")
	}
	// Fresh windows probe normal; toggles flip independently.
	w := NewWindow()
	if w.IsFullScreen() || w.IsAlwaysOnTop() {
		t.Fatal("fresh window must probe normal chrome")
	}
	if !w.ToggleFullScreen() || !w.IsFullScreen() {
		t.Fatal("fullscreen toggle must flip and probe on")
	}
	if w.IsAlwaysOnTop() {
		t.Fatal("fullscreen must leave always-on-top off")
	}
	if !w.ToggleAlwaysOnTop() || !w.IsAlwaysOnTop() {
		t.Fatal("always-on-top toggle must flip and probe on")
	}
	if !w.ToggleFullScreen() || w.IsFullScreen() {
		t.Fatal("second fullscreen toggle must flip back to normal")
	}
	if !w.IsAlwaysOnTop() {
		t.Fatal("fullscreen must not disturb always-on-top")
	}
	// Menu-driven toggles run through the same ops on a fresh window.
	w2 := NewWindow()
	menu := w2.AddViewMenu(&MenuBar{})
	if !menu.Invoke("Toggle Full Screen") || !w2.IsFullScreen() {
		t.Fatal("menu fullscreen must run and probe on")
	}
	if !menu.Invoke("Always on Top") || !w2.IsAlwaysOnTop() {
		t.Fatal("menu always-on-top must run and probe on")
	}
}

func TestZoomControls(t *testing.T) {
	// Nil window probes default and zooms nothing.
	var nilWindow *Window
	if nilWindow.ZoomLevel() != 0 {
		t.Fatal("nil window must probe the default")
	}
	if nilWindow.ZoomIn() || nilWindow.ZoomOut() || nilWindow.RestoreDefaultZoom() {
		t.Fatal("nil window must zoom nothing")
	}
	// Fresh windows probe the 0 default; restore on default misses.
	w := NewWindow()
	if w.ZoomLevel() != 0 {
		t.Fatalf("fresh window must probe 0: %d", w.ZoomLevel())
	}
	if w.RestoreDefaultZoom() {
		t.Fatal("default restore must miss")
	}
	// Zooming in steps one point at a time up to the +20 cap.
	for i := 1; i <= 3; i++ {
		if !w.ZoomIn() {
			t.Fatalf("zoom in %d must report a zoom", i)
		}
		if got := w.ZoomLevel(); got != i {
			t.Fatalf("zoom level must be %d: %d", i, got)
		}
	}
	for w.ZoomLevel() < 20 {
		if !w.ZoomIn() {
			t.Fatal("zoom must keep stepping below the cap")
		}
	}
	if got := w.ZoomLevel(); got != 20 {
		t.Fatalf("zoom must stop at the +20 cap: %d", got)
	}
	if w.ZoomIn() {
		t.Fatal("capped zoom-in must miss")
	}
	// Zooming out steps down to the -10 floor.
	for w.ZoomLevel() > -10 {
		if !w.ZoomOut() {
			t.Fatal("zoom must keep stepping above the floor")
		}
	}
	if got := w.ZoomLevel(); got != -10 {
		t.Fatalf("zoom must stop at the -10 floor: %d", got)
	}
	if w.ZoomOut() {
		t.Fatal("floored zoom-out must miss")
	}
	// Restore returns to default and misses once there.
	if !w.RestoreDefaultZoom() || w.ZoomLevel() != 0 {
		t.Fatal("restore must report and land on 0")
	}
	if w.RestoreDefaultZoom() {
		t.Fatal("second restore must miss")
	}
	// Menu-driven zooms run through the same ops. Invoke reports item
	// existence (not the op result), so a restore at default still
	// invokes but leaves the level at 0.
	menu := w.AddViewMenu(&MenuBar{})
	if !menu.Invoke("Zoom In") || w.ZoomLevel() != 1 {
		t.Fatal("menu zoom-in must run and land on 1")
	}
	if !menu.Invoke("Zoom Out") || w.ZoomLevel() != 0 {
		t.Fatal("menu zoom-out must run and land on 0")
	}
	if !menu.Invoke("Restore Default Zoom") || w.ZoomLevel() != 0 {
		t.Fatal("menu restore on default must invoke and stay at 0")
	}
}
