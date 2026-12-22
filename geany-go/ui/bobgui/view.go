package bobgui

import (
	"github.com/geany/geany-go/editor"
	"github.com/geany/geany-go/ui"
)

// HideSelectedLinesActiveDocument hides every line overlapped by the
// active buffer's selection (View > Hide Lines), from the first line
// the selection touches through the last, normalizing reversed
// selections the same way SelectionSummary does. It reports whether a
// hide ran: a nil window, no document, or no backend reports false and
// hides nothing. An empty selection hides the single line the caret
// sits on. The unified View menu records this action with its live
// mapper label.
func (w *Window) HideSelectedLinesActiveDocument() bool {
	if w == nil {
		return false
	}
	doc := w.GetActiveDocument()
	if doc == nil || doc.Backend == nil {
		return false
	}
	text := doc.Backend.GetText()
	start, end := doc.Backend.GetSelection()
	lo, hi := editor.OffsetLine(text, start), editor.OffsetLine(text, end)
	if lo > hi {
		lo, hi = hi, lo
	}
	lines := make([]int, 0, hi-lo+1)
	for l := lo; l <= hi; l++ {
		lines = append(lines, l)
	}
	doc.HideLines(lines)
	return true
}

// ShowAllLinesActiveDocument unhides every hidden line in the active
// buffer (View > Show All Lines). It reports whether a document was
// present to show; the marks live on the document itself, so no
// backend is needed. The unified View menu records this action with
// its live mapper label.
func (w *Window) ShowAllLinesActiveDocument() bool {
	if w == nil {
		return false
	}
	doc := w.GetActiveDocument()
	if doc == nil {
		return false
	}
	doc.UnhideAllLines()
	return true
}

// ToggleDocumentMap flips the window-owned minimap backend visibility
// (View > Document Map, Notepad++ Document Map parity). The backend is
// what the native frontends render from; width/scale stay at their
// defaults and only visibility toggles here. It reports whether a
// toggle ran: a nil window or a missing backend reports false and
// changes nothing (NewWindow always installs one, so a live window
// toggles). The unified View menu records this action with its live
// mapper label.
func (w *Window) ToggleDocumentMap() bool {
	if w == nil || w.docMap == nil {
		return false
	}
	w.docMap.SetVisible(!w.docMap.IsVisible())
	return true
}

// IsDocumentMapVisible probes the window-owned minimap backend (View >
// Document Map state). A nil window or missing backend probes false.
func (w *Window) IsDocumentMapVisible() bool {
	if w == nil || w.docMap == nil {
		return false
	}
	return w.docMap.IsVisible()
}

// ToggleSynchronizedScrolling flips the window-owned split-view
// scroll-sync group (View > Synchronize Scrolling, Notepad++
// synchronized-scrolling parity). When enabled, the native split
// views mirror first-visible lines through the group; the group
// itself only records the toggle here. It reports whether a toggle
// ran: a nil window or a missing group reports false and changes
// nothing (NewWindow always installs one, so a live window toggles).
// The unified View menu records this action with its live mapper
// label.
func (w *Window) ToggleSynchronizedScrolling() bool {
	if w == nil || w.syncScroll == nil {
		return false
	}
	w.syncScroll.SetEnabled(!w.syncScroll.IsEnabled())
	return true
}

// IsSynchronizedScrollingEnabled probes the window-owned scroll-sync
// group (View > Synchronize Scrolling state). A nil window or a
// missing group probes false.
func (w *Window) IsSynchronizedScrollingEnabled() bool {
	if w == nil || w.syncScroll == nil {
		return false
	}
	return w.syncScroll.IsEnabled()
}

// showSymbolToggles backs the four Notepad++ View > Show Symbol
// items (whitespace/TAB, end of line, indent guide, line numbers).
// Each entry names the window flag it flips and the mapper action
// recorded on the menu. The flags are window-owned state the native
// frontends render from; a nil window reports false and changes
// nothing.
func (w *Window) toggleShowSymbol(flag *bool) bool {
	if w == nil || flag == nil {
		return false
	}
	*flag = !*flag
	return true
}

// ToggleShowWhitespace flips the window-owned whitespace/TAB symbol
// flag (View > Show Whitespace). It reports whether a toggle ran.
func (w *Window) ToggleShowWhitespace() bool {
	if w == nil {
		return false
	}
	return w.toggleShowSymbol(&w.showWhitespace)
}

// IsShowingWhitespace probes the window-owned whitespace/TAB symbol
// flag. A nil window probes false.
func (w *Window) IsShowingWhitespace() bool {
	return w != nil && w.showWhitespace
}

// ToggleShowEndOfLine flips the window-owned end-of-line symbol flag
// (View > Show End of Line). It reports whether a toggle ran.
func (w *Window) ToggleShowEndOfLine() bool {
	if w == nil {
		return false
	}
	return w.toggleShowSymbol(&w.showEndOfLine)
}

// IsShowingEndOfLine probes the window-owned end-of-line symbol flag.
// A nil window probes false.
func (w *Window) IsShowingEndOfLine() bool {
	return w != nil && w.showEndOfLine
}

// ToggleShowIndentGuide flips the window-owned indent-guide symbol
// flag (View > Show Indent Guide). It reports whether a toggle ran.
func (w *Window) ToggleShowIndentGuide() bool {
	if w == nil {
		return false
	}
	return w.toggleShowSymbol(&w.showIndentGuide)
}

// IsShowingIndentGuide probes the window-owned indent-guide symbol
// flag. A nil window probes false.
func (w *Window) IsShowingIndentGuide() bool {
	return w != nil && w.showIndentGuide
}

// ToggleShowLineNumbers flips the window-owned line-numbers symbol
// flag (View > Show Line Numbers). It reports whether a toggle ran.
func (w *Window) ToggleShowLineNumbers() bool {
	if w == nil {
		return false
	}
	return w.toggleShowSymbol(&w.showLineNumbers)
}

// IsShowingLineNumbers probes the window-owned line-numbers symbol
// flag. A nil window probes false.
func (w *Window) IsShowingLineNumbers() bool {
	return w != nil && w.showLineNumbers
}

// ToggleWordWrap flips the window-owned word-wrap flag (View > Word
// Wrap, Notepad++ Word Wrap parity). It reports whether a toggle ran:
// a nil window reports false and changes nothing.
func (w *Window) ToggleWordWrap() bool {
	if w == nil {
		return false
	}
	w.wordWrap = !w.wordWrap
	return true
}

// IsWordWrapEnabled probes the window-owned word-wrap flag. A nil
// window probes false.
func (w *Window) IsWordWrapEnabled() bool {
	return w != nil && w.wordWrap
}

// zoomBounds clamp the window-owned zoom level the way Scintilla
// clamps its own: -10..+20 relative points, 0 the default size.
const (
	minZoomLevel = -10
	maxZoomLevel = 20
)

// ZoomLevel probes the window-owned relative zoom in points (View >
// Zoom state). A nil window probes the 0 default.
func (w *Window) ZoomLevel() int {
	if w == nil {
		return 0
	}
	return w.zoomLevel
}

// ZoomIn raises the window zoom one point (View > Zoom In). It reports
// whether a zoom ran: a nil window or the +20 cap reports false and
// changes nothing.
func (w *Window) ZoomIn() bool {
	if w == nil || w.zoomLevel >= maxZoomLevel {
		return false
	}
	w.zoomLevel++
	return true
}

// ZoomOut lowers the window zoom one point (View > Zoom Out). It
// reports whether a zoom ran: a nil window or the -10 floor reports
// false and changes nothing.
func (w *Window) ZoomOut() bool {
	if w == nil || w.zoomLevel <= minZoomLevel {
		return false
	}
	w.zoomLevel--
	return true
}

// RestoreDefaultZoom returns the window zoom to 0 (View > Restore
// Default Zoom). It reports whether a zoom ran: a nil window or an
// already-default level reports false and changes nothing.
func (w *Window) RestoreDefaultZoom() bool {
	if w == nil || w.zoomLevel == 0 {
		return false
	}
	w.zoomLevel = 0
	return true
}

// ToggleFullScreen flips the window-owned fullscreen chrome flag (View
// > Toggle Full Screen). It reports whether a toggle ran: a nil window
// reports false and changes nothing.
func (w *Window) ToggleFullScreen() bool {
	if w == nil {
		return false
	}
	w.fullscreen = !w.fullscreen
	return true
}

// IsFullScreen probes the window-owned fullscreen chrome flag. A nil
// window probes false.
func (w *Window) IsFullScreen() bool {
	return w != nil && w.fullscreen
}

// ToggleAlwaysOnTop flips the window-owned always-on-top chrome flag
// (View > Always on Top). It reports whether a toggle ran: a nil
// window reports false and changes nothing.
func (w *Window) ToggleAlwaysOnTop() bool {
	if w == nil {
		return false
	}
	w.alwaysOnTop = !w.alwaysOnTop
	return true
}

// IsAlwaysOnTop probes the window-owned always-on-top chrome flag. A
// nil window probes false.
func (w *Window) IsAlwaysOnTop() bool {
	return w != nil && w.alwaysOnTop
}

// AddViewMenu surfaces the single unified View menu on the given menu
// bar: Hide Selected Lines, Show All Lines, Document Map, the four
// Show Symbol toggles, Word Wrap, the three Zoom controls, the two
// window chrome toggles, Synchronize Scrolling, and Next/Previous
// Tab bound straight to the window ops. Every item
// reads its label from the window's shared keybindings manager at
// build time, so remapping a shortcut updates what the menu shows. It
// returns the created menu, or nil when there is no window, no bar, or
// the bar yields an unexpected menu type.
func (w *Window) AddViewMenu(bar ui.MenuBar) *Menu {
	if w == nil || bar == nil {
		return nil
	}
	menu, ok := bar.AddMenu("View").(*Menu)
	if !ok {
		return nil
	}
	hide, _ := w.Keybindings().Shortcut("hide-lines")
	show, _ := w.Keybindings().Shortcut("show-all-lines")
	docmap, _ := w.Keybindings().Shortcut("toggle-document-map")
	whitespace, _ := w.Keybindings().Shortcut("show-whitespace")
	eol, _ := w.Keybindings().Shortcut("show-end-of-line")
	indent, _ := w.Keybindings().Shortcut("show-indent-guide")
	numbers, _ := w.Keybindings().Shortcut("show-line-numbers")
	wrap, _ := w.Keybindings().Shortcut("toggle-word-wrap")
	zoomIn, _ := w.Keybindings().Shortcut("zoom-in")
	zoomOut, _ := w.Keybindings().Shortcut("zoom-out")
	zoomReset, _ := w.Keybindings().Shortcut("restore-zoom")
	fullscreen, _ := w.Keybindings().Shortcut("toggle-full-screen")
	alwaysOnTop, _ := w.Keybindings().Shortcut("always-on-top")
	syncScroll, _ := w.Keybindings().Shortcut("synchronize-scrolling")
	nextTab, _ := w.Keybindings().Shortcut("next-tab")
	prevTab, _ := w.Keybindings().Shortcut("previous-tab")
	menu.AddItem("Hide Selected Lines", hide, func() { w.HideSelectedLinesActiveDocument() })
	menu.AddItem("Show All Lines", show, func() { w.ShowAllLinesActiveDocument() })
	menu.AddItem("Document Map", docmap, func() { w.ToggleDocumentMap() })
	menu.AddItem("Show Whitespace", whitespace, func() { w.ToggleShowWhitespace() })
	menu.AddItem("Show End of Line", eol, func() { w.ToggleShowEndOfLine() })
	menu.AddItem("Show Indent Guide", indent, func() { w.ToggleShowIndentGuide() })
	menu.AddItem("Show Line Numbers", numbers, func() { w.ToggleShowLineNumbers() })
	menu.AddItem("Word Wrap", wrap, func() { w.ToggleWordWrap() })
	menu.AddItem("Zoom In", zoomIn, func() { w.ZoomIn() })
	menu.AddItem("Zoom Out", zoomOut, func() { w.ZoomOut() })
	menu.AddItem("Restore Default Zoom", zoomReset, func() { w.RestoreDefaultZoom() })
	menu.AddItem("Toggle Full Screen", fullscreen, func() { w.ToggleFullScreen() })
	menu.AddItem("Always on Top", alwaysOnTop, func() { w.ToggleAlwaysOnTop() })
	menu.AddItem("Synchronize Scrolling", syncScroll, func() { w.ToggleSynchronizedScrolling() })
	menu.AddItem("Next Tab", nextTab, func() { w.NextTab() })
	menu.AddItem("Previous Tab", prevTab, func() { w.PreviousTab() })
	return menu
}
