package bobgui

import (
	"github.com/geany/geany-go/ui"
)

// OpenHexViewActiveDocument snapshots the active document's backend
// bytes into its document-owned HexView (Notepad++ Hex-Editor parity:
// Tools > Open Hex View). It reports whether a view opened: a nil
// window, no document, or a backend-less document reports false and
// changes nothing. Backend text is untouched; only the hex snapshot
// is (re)created. The unified Tools menu records this action with
// its live mapper label.
func (w *Window) OpenHexViewActiveDocument() bool {
	if w == nil {
		return false
	}
	doc := w.GetActiveDocument()
	if doc == nil || doc.Backend == nil {
		return false
	}
	doc.OpenHexView([]byte(doc.Backend.GetText()))
	return true
}

// CloseHexViewActiveDocument drops the active document's Hex view
// (Tools > Close Hex View, ending the Open Hex View lifecycle). It
// reports whether a window and document were present to close; an
// already-closed view still reports true. A nil window, no document,
// or backend-less document reports false.
func (w *Window) CloseHexViewActiveDocument() bool {
	if w == nil {
		return false
	}
	doc := w.GetActiveDocument()
	if doc == nil || doc.Backend == nil {
		return false
	}
	doc.CloseHexView()
	return true
}

// IsHexViewOpenActiveDocument probes whether the active document has
// an open Hex view. A nil window, no document, or backend-less
// document probes false.
func (w *Window) IsHexViewOpenActiveDocument() bool {
	if w == nil {
		return false
	}
	doc := w.GetActiveDocument()
	if doc == nil || doc.Backend == nil {
		return false
	}
	_, ok := doc.HexViewHandle()
	return ok
}

// HexDumpActiveDocument renders the active document's open Hex view
// as classic hexdump rows for the native renderer. It reports false
// when the window is nil, no document or backend exists, or no Hex
// view is open; mutating the string never disturbs the view.
func (w *Window) HexDumpActiveDocument(bytesPerRow int) (string, bool) {
	if w == nil {
		return "", false
	}
	doc := w.GetActiveDocument()
	if doc == nil || doc.Backend == nil {
		return "", false
	}
	view, ok := doc.HexViewHandle()
	if !ok {
		return "", false
	}
	return view.Dump(bytesPerRow), true
}

// SetHexByteActiveDocument edits one byte of the active document's
// open Hex view (the model half of the native hex grid). Backend
// text is untouched; the native layer commits the view back through
// its own save path. It reports whether the edit ran: a nil window,
// no document, no backend, no open view, or an out-of-range offset
// reports false with the view preserved.
func (w *Window) SetHexByteActiveDocument(offset int, value byte) bool {
	if w == nil {
		return false
	}
	doc := w.GetActiveDocument()
	if doc == nil || doc.Backend == nil {
		return false
	}
	view, ok := doc.HexViewHandle()
	if !ok {
		return false
	}
	return view.SetByte(offset, value) == nil
}

// AddToolsMenu surfaces the single unified Tools menu: Open Hex View
// and Close Hex View bound straight to the window ops, with the open
// item's shortcut read live from the shared keybindings manager. It
// returns the created menu, or nil when there is no window, no bar,
// or the bar yields an unexpected menu type.
func (w *Window) AddToolsMenu(bar ui.MenuBar) *Menu {
	if w == nil || bar == nil {
		return nil
	}
	menu, ok := bar.AddMenu("Tools").(*Menu)
	if !ok {
		return nil
	}
	open, _ := w.Keybindings().Shortcut("hex-view")
	menu.AddItem("Open Hex View", open, func() { w.OpenHexViewActiveDocument() })
	menu.AddItem("Close Hex View", "", func() { w.CloseHexViewActiveDocument() })
	return menu
}
