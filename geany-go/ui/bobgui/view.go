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

// AddViewMenu surfaces the single unified View menu on the given menu
// bar: Hide Selected Lines and Show All Lines bound straight to the
// window ops. Every item reads its label from the window's shared
// keybindings manager at build time, so remapping a shortcut updates
// what the menu shows. It returns the created menu, or nil when there
// is no window, no bar, or the bar yields an unexpected menu type.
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
	menu.AddItem("Hide Selected Lines", hide, func() { w.HideSelectedLinesActiveDocument() })
	menu.AddItem("Show All Lines", show, func() { w.ShowAllLinesActiveDocument() })
	return menu
}
