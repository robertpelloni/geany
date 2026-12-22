package bobgui

// NextTab activates the tab right of the active one (View > Next
// Tab), wrapping from the last tab to the first. It reports whether
// the active tab moved: a nil window, an empty window, or a single
// document reports false and changes nothing. Switching refreshes
// all three readouts because counts, selection, and caret follow the
// newly active buffer. The unified View menu records this action
// with its live mapper label.
func (w *Window) NextTab() bool {
	if w == nil || len(w.docs) <= 1 {
		return false
	}
	w.clampActiveDocument()
	w.activeDoc = (w.activeDoc + 1) % len(w.docs)
	w.RefreshSummary()
	w.RefreshSelection()
	w.RefreshPosition()
	return true
}

// PreviousTab activates the tab left of the active one (View >
// Previous Tab), wrapping from the first tab to the last. It reports
// whether the active tab moved: a nil window, an empty window, or a
// single document reports false and changes nothing. Switching
// refreshes all three readouts because counts, selection, and caret
// follow the newly active buffer. The unified View menu records this
// action with its live mapper label.
func (w *Window) PreviousTab() bool {
	if w == nil || len(w.docs) <= 1 {
		return false
	}
	w.clampActiveDocument()
	w.activeDoc = (w.activeDoc + len(w.docs) - 1) % len(w.docs)
	w.RefreshSummary()
	w.RefreshSelection()
	w.RefreshPosition()
	return true
}
