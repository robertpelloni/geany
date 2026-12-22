package btk

// SyncTabsWithDocuments reconciles the CopperSpice tab strip with the
// window's document registry (TODO Phase-2 tab lifecycle wiring): the
// close ops mutate w.docs, so without a sync the strip keeps ghost tabs,
// stale titles, and a stale cursor. The strip drains and rebuilds from
// the documents' BaseName in order ("" for a nil entry), and the cursor
// parks on the clamped active document — an empty window leaves the
// strip empty. It reports whether a sync ran: a nil window or a nil
// tab strip reports false and changes nothing. Title refresh on rename
// still needs native toolkit calls; only the registry-driven rebuild
// syncs here.
func (w *Window) SyncTabsWithDocuments() bool {
	if w == nil || w.tabWidget == nil {
		return false
	}
	for w.tabWidget.Count() > 0 {
		if err := w.tabWidget.RemoveTab(0); err != nil {
			return false
		}
	}
	for _, doc := range w.docs {
		title := ""
		if doc != nil {
			title = doc.BaseName
		}
		w.tabWidget.AddTab(title)
	}
	if len(w.docs) == 0 {
		return true
	}
	idx := w.activeDoc
	if idx < 0 || idx >= len(w.docs) {
		idx = 0
	}
	if err := w.tabWidget.SetActiveTab(idx); err != nil {
		return false
	}
	return true
}
