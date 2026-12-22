package bobgui

import (
	"github.com/geany/geany-go/editor"
	"github.com/geany/geany-go/ui"
)

// compareViewState returns the window-owned Compare view backend,
// installing one on first use so zero-value windows never hit a nil
// pointer (NewWindow already installs one; this only covers literals).
// A nil window yields nil so every op below stays fail-closed.
func (w *Window) compareViewState() *ui.CompareView {
	if w == nil {
		return nil
	}
	if w.compareView == nil {
		w.compareView = ui.NewCompareView()
	}
	return w.compareView
}

// ShowCompareDocuments runs the active-vs-next diff and opens the
// window-owned compare view on the result (Search > Compare Documents,
// Notepad++ Compare plugin parity). It reports the full edit script
// and whether a comparison ran: a nil window, fewer than two
// documents, or a backend-less peer reports (nil, false) and leaves
// the view untouched. Text, caret, selection, and readouts are
// untouched — only the view state changes. The unified Search menu
// records this action with its live mapper label.
func (w *Window) ShowCompareDocuments() ([]editor.DiffLine, bool) {
	if w == nil {
		return nil, false
	}
	rows, ok := w.CompareActiveDocumentWithNext()
	if !ok {
		return nil, false
	}
	w.compareViewState().Show(rows)
	return rows, true
}

// CompareRows returns a copy of the open view's script for the native
// side-by-side renderer. A nil window reports nil; mutating the return
// never disturbs the view.
func (w *Window) CompareRows() []editor.DiffLine {
	if v := w.compareViewState(); v != nil {
		return v.Rows()
	}
	return nil
}

// IsCompareVisible probes whether the compare pane is open. A nil
// window probes false.
func (w *Window) IsCompareVisible() bool {
	if v := w.compareViewState(); v != nil {
		return v.IsVisible()
	}
	return false
}

// HideCompareDocuments closes the compare pane and drops its script
// (Search > Compare Documents lifecycle). It reports whether a window
// was present to close; an already-closed pane still reports true. A
// nil window reports false and changes nothing.
func (w *Window) HideCompareDocuments() bool {
	if w == nil {
		return false
	}
	w.compareViewState().Hide()
	return true
}

// NextCompareDifference advances the view cursor to the following
// change (Search > Next Difference). It reports whether a step ran: a
// nil window, an identical script, and the last change all report
// false with the cursor parked where it was.
func (w *Window) NextCompareDifference() bool {
	if v := w.compareViewState(); v != nil {
		return v.Next()
	}
	return false
}

// PreviousCompareDifference steps the view cursor back to the
// preceding change (Search > Previous Difference). It reports whether
// a step ran: a nil window, an identical script, and the first change
// all report false with the cursor parked where it was.
func (w *Window) PreviousCompareDifference() bool {
	if v := w.compareViewState(); v != nil {
		return v.Previous()
	}
	return false
}

// CurrentCompareDifference returns the changed row under the view
// cursor for the native renderer to highlight. It reports false when
// the window is nil, the script is identical, or no row is parked.
func (w *Window) CurrentCompareDifference() (editor.DiffLine, bool) {
	if v := w.compareViewState(); v != nil {
		return v.Current()
	}
	return editor.DiffLine{}, false
}
