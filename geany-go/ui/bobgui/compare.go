package bobgui

import (
	"strings"

	"github.com/geany/geany-go/editor"
)

// CompareActiveDocumentWithNext diffs the active document against the
// next document in tab order (Search > Compare Documents, Notepad++
// Compare plugin parity) through the editor DiffLines backend. It
// reports the full edit script and whether a comparison ran: a nil
// window, fewer than two documents, or a missing backend on either
// side of the pair reports (nil, false) and touches nothing. Text,
// caret, selection, and readouts are untouched, so no refresh runs;
// the caller renders the returned rows. Identical buffers report
// (all-Same rows, true): equality is a result, not a miss.
func (w *Window) CompareActiveDocumentWithNext() ([]editor.DiffLine, bool) {
	if w == nil || len(w.docs) < 2 {
		return nil, false
	}
	active := w.activeDoc
	if active < 0 || active >= len(w.docs) {
		active = 0
	}
	a := w.docs[active]
	b := w.docs[(active+1)%len(w.docs)]
	if a == nil || b == nil || a.Backend == nil || b.Backend == nil {
		return nil, false
	}
	rows := editor.DiffLines(
		strings.Split(a.Backend.GetText(), "\n"),
		strings.Split(b.Backend.GetText(), "\n"),
	)
	return rows, true
}
