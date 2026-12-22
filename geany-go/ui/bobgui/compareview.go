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
// (Search > Clear Active Compare, ending the Compare Documents
// lifecycle). It reports whether a window was present to close; an
// already-closed pane still reports true. A nil window reports false
// and changes nothing.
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

// CompareRenderRow is the display-ready projection of one DiffLine
// that native side-by-side panes bind to 1:1: the left-pane and
// right-pane cell text plus whether the row is a difference. Same
// rows fill both cells with the shared text; Del rows fill only Left
// and Add rows only Right. Current marks the row under the view
// cursor for the native highlight; it resolves at render time, so
// cursor moves need no separate refresh call.
type CompareRenderRow struct {
	Left    string
	Right   string
	Changed bool
	Current bool
}

// RenderCompareRows snapshots the open view's script into display
// rows for the native renderer, in script order. A nil window or a
// closed view reports nil; mutating the return never disturbs the
// view.
func (w *Window) RenderCompareRows() []CompareRenderRow {
	v := w.compareViewState()
	if v == nil {
		return nil
	}
	rows := v.Rows()
	if len(rows) == 0 {
		return nil
	}
	cur, _ := v.Current()
	out := make([]CompareRenderRow, 0, len(rows))
	for _, r := range rows {
		var row CompareRenderRow
		switch r.Op {
		case editor.DiffDel:
			row = CompareRenderRow{Left: r.Text, Changed: true}
		case editor.DiffAdd:
			row = CompareRenderRow{Right: r.Text, Changed: true}
		default:
			row = CompareRenderRow{Left: r.Text, Right: r.Text}
		}
		if row.Changed && r.Op == cur.Op && r.AIndex == cur.AIndex && r.BIndex == cur.BIndex {
			row.Current = true
		}
		out = append(out, row)
	}
	return out
}

// refreshCompareView keeps an open compare view truthful across
// document closes and reloads: with a comparable active-vs-next pair
// left it re-runs the diff, otherwise it closes the pane. A closed
// view stays closed, so windows that never compare pay nothing. Tab
// switches alone never refresh — the user may keep reading a diff
// while editing elsewhere; only destructive or content-changing ops
// call this. It relies on CompareActiveDocumentWithNext failing
// closed, so backend-less peers hide the pane instead of rendering
// stale rows.
func (w *Window) refreshCompareView() {
	if w == nil {
		return
	}
	v := w.compareViewState()
	if v == nil || !v.IsVisible() {
		return
	}
	if rows, ok := w.CompareActiveDocumentWithNext(); ok {
		v.Show(rows)
		return
	}
	v.Hide()
}
