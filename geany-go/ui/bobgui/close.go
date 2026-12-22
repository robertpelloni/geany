package bobgui

import (
	"fmt"

	"github.com/geany/geany-go/editor"
	"github.com/geany/geany-go/session"
)

// RecentFiles returns the window's recent-files history, creating it on
// first use from the shipped default capacity. A nil window gets a
// throwaway history so close paths need no guards; only the attached
// instance accumulates across closes.
func (w *Window) RecentFiles() *editor.RecentFiles {
	if w == nil {
		return editor.NewRecentFiles(editor.DefaultRecentCapacity)
	}
	if w.recent == nil {
		w.recent = editor.NewRecentFiles(editor.DefaultRecentCapacity)
	}
	return w.recent
}

// ClearRecentHistory empties the window's recent-files history (File >
// Empty Recent Files List, Notepad++ parity). It reports whether any
// entry was dropped: a nil window reports false, and an already-empty
// history reports false with nothing changed.
func (w *Window) ClearRecentHistory() bool {
	if w == nil {
		return false
	}
	history := w.RecentFiles()
	if history.Len() == 0 {
		return false
	}
	history.Clear()
	return true
}

// clampActiveDocument folds a stale active tab index back onto the
// first document. Only the close ops mutate the doc list, and each
// one normalizes afterwards, so a stale index only arises if docs
// were touched behind the window's back; clamping keeps the close
// family total instead of panicking. Readers (GetActiveDocument,
// ActiveDocumentIndex) clamp without writing.
func (w *Window) clampActiveDocument() {
	if w.activeDoc < 0 || w.activeDoc >= len(w.docs) {
		w.activeDoc = 0
	}
}

// CloseActiveDocument closes the active document (File > Close) and
// records its path in the window's recent history via TrackClose, so
// untitled buffers leave no entry while real files become restorable.
// The document sliding into the active index becomes active and all
// three readouts refresh to the new state (zeros when nothing
// remains). It reports whether a close ran: a nil window or an empty
// window closes nothing. The tab strip syncs through
// SyncTabsWithDocuments; only native rendering needs toolkit calls.
func (w *Window) CloseActiveDocument() bool {
	if w == nil || len(w.docs) == 0 {
		return false
	}
	w.clampActiveDocument()
	closed := w.docs[w.activeDoc]
	kept := make([]*editor.Document, 0, len(w.docs)-1)
	kept = append(kept, w.docs[:w.activeDoc]...)
	kept = append(kept, w.docs[w.activeDoc+1:]...)
	closed.TrackClose(w.RecentFiles())
	w.docs = kept
	if len(w.docs) == 0 {
		w.activeDoc = 0
	} else if w.activeDoc >= len(w.docs) {
		w.activeDoc = len(w.docs) - 1
	}
	w.SyncTabsWithDocuments()
	w.RefreshSummary()
	w.RefreshSelection()
	w.RefreshPosition()
	w.refreshCompareView()
	return true
}

// ReopenLastClosed restores the most recently closed file (File >
// Restore Recent Closed File) by popping the history head and opening
// it with the caller-supplied id and native backend, refreshing the
// summary on success. A popped path whose open fails stays popped and
// surfaces as an error with nothing registered. A nil window or an
// empty history is an error.
func (w *Window) ReopenLastClosed(id int, backend editor.Backend) (*editor.Document, error) {
	if w == nil {
		return nil, fmt.Errorf("bobgui: cannot reopen with a nil window")
	}
	path, ok := w.RecentFiles().RestoreLast()
	if !ok {
		return nil, fmt.Errorf("bobgui: no recently closed file to reopen")
	}
	return w.OpenDecodedFile(id, path, backend)
}

// CloseAllDocuments closes every open document (File > Close All),
// recording each real file path in the window's recent history in doc
// order — so the last document becomes the history head — and
// refreshing both readouts to zeros. It returns the tracked
// paths in close order so callers can confirm what entered history;
// untitled buffers close silently and contribute nothing. A nil window
// or an empty window reports nil. The tab strip syncs through
// SyncTabsWithDocuments; only native rendering needs toolkit calls.
func (w *Window) CloseAllDocuments() []string {
	if w == nil || len(w.docs) == 0 {
		return nil
	}
	var closed []string
	for _, doc := range w.docs {
		if doc == nil {
			continue
		}
		if doc.FileName != "" {
			closed = append(closed, doc.FileName)
		}
		doc.TrackClose(w.RecentFiles())
	}
	w.docs = nil
	w.activeDoc = 0
	w.SyncTabsWithDocuments()
	w.RefreshSummary()
	w.RefreshSelection()
	w.RefreshPosition()
	w.refreshCompareView()
	return closed
}

// CloseOtherDocuments closes every document except the active one
// ("Close All BUT This"), recording each real closed path in the
// window's recent history in doc order — so the last document becomes
// the history head — and refreshing all three readouts on the document
// that stays open. File > Close Others invokes it with a live mapper
// label. It returns the tracked paths in close order; untitled buffers
// close silently and contribute nothing. A nil window, an empty window,
// or a single-document window reports nil. The tab strip syncs through
// SyncTabsWithDocuments; only native rendering needs toolkit calls.
func (w *Window) CloseOtherDocuments() []string {
	if w == nil || len(w.docs) <= 1 {
		return nil
	}
	w.clampActiveDocument()
	active := w.docs[w.activeDoc]
	var closed []string
	for i, doc := range w.docs {
		if i == w.activeDoc || doc == nil {
			continue
		}
		if doc.FileName != "" {
			closed = append(closed, doc.FileName)
		}
		doc.TrackClose(w.RecentFiles())
	}
	w.docs = []*editor.Document{active}
	w.activeDoc = 0
	w.SyncTabsWithDocuments()
	w.RefreshSummary()
	w.RefreshSelection()
	w.RefreshPosition()
	w.refreshCompareView()
	return closed
}

// CloseLeftDocuments closes every document left of the active tab
// ("Close All to the Left"), recording each real closed path in the
// window's recent history in doc order — so the last closed path
// becomes the history head — and refreshing all three readouts on
// the survivors. It returns the tracked paths in close order;
// untitled buffers close silently and contribute nothing. The active
// tab re-bases to index 0 since only left-side tabs left. A nil
// window, an empty window, a single-document window, or an active
// first tab reports nil. File > Close to the Left invokes it with a
// live mapper label. The tab strip syncs through SyncTabsWithDocuments;
// only native rendering needs toolkit calls.
func (w *Window) CloseLeftDocuments() []string {
	if w == nil || len(w.docs) <= 1 {
		return nil
	}
	w.clampActiveDocument()
	if w.activeDoc == 0 {
		return nil
	}
	var closed []string
	for _, doc := range w.docs[:w.activeDoc] {
		if doc == nil {
			continue
		}
		if doc.FileName != "" {
			closed = append(closed, doc.FileName)
		}
		doc.TrackClose(w.RecentFiles())
	}
	kept := make([]*editor.Document, 0, len(w.docs)-w.activeDoc)
	kept = append(kept, w.docs[w.activeDoc:]...)
	w.docs = kept
	w.activeDoc = 0
	w.SyncTabsWithDocuments()
	w.RefreshSummary()
	w.RefreshSelection()
	w.RefreshPosition()
	w.refreshCompareView()
	return closed
}

// CloseRightDocuments closes every document right of the active tab
// ("Close All to the Right"), recording each real closed path in the
// window's recent history in doc order — so the last closed path
// becomes the history head — and refreshing all three readouts on
// the survivors. It returns the tracked paths in close order;
// untitled buffers close silently and contribute nothing. Survivor
// indices below the active tab never move, so the active index
// stands. A nil window, an empty window, a single-document window,
// or an active last tab reports nil. File > Close to the Right invokes
// it with a live mapper label. The tab strip syncs through
// SyncTabsWithDocuments; only native rendering needs toolkit calls.
func (w *Window) CloseRightDocuments() []string {
	if w == nil || len(w.docs) <= 1 {
		return nil
	}
	w.clampActiveDocument()
	if w.activeDoc >= len(w.docs)-1 {
		return nil
	}
	var closed []string
	for _, doc := range w.docs[w.activeDoc+1:] {
		if doc == nil {
			continue
		}
		if doc.FileName != "" {
			closed = append(closed, doc.FileName)
		}
		doc.TrackClose(w.RecentFiles())
	}
	kept := make([]*editor.Document, 0, w.activeDoc+1)
	kept = append(kept, w.docs[:w.activeDoc+1]...)
	w.docs = kept
	w.SyncTabsWithDocuments()
	w.RefreshSummary()
	w.RefreshSelection()
	w.RefreshPosition()
	w.refreshCompareView()
	return closed
}

// OpenAllRecentFiles reopens every path in the window's recent history
// (File > Open All Recent Files) through OpenDecodedFile, assigning ids
// upward from startID with a fresh backend per path from newBackend. The
// history is snapshotted first, so entries stay put however each open
// lands — unlike RestoreLast, reopening all never pops the history — and
// one failed open never aborts the rest. Both readouts refresh once at
// the end. A nil window or a nil factory is an error with nothing opened.
// There is no menu item: the id sequence and backend factory can only
// come from the native layer, so an item here would be a dead button
// until toolkit code supplies them.
func (w *Window) OpenAllRecentFiles(startID int, newBackend func(path string) editor.Backend) (session.RestoreResult, error) {
	var res session.RestoreResult
	if w == nil {
		return res, fmt.Errorf("bobgui: cannot open recent files with a nil window")
	}
	if newBackend == nil {
		return res, fmt.Errorf("bobgui: cannot open recent files with no backend factory")
	}
	nextID := startID
	for _, path := range w.RecentFiles().OpenAll() {
		be := newBackend(path)
		if be == nil {
			if res.Failed == nil {
				res.Failed = make(map[string]error)
			}
			res.Failed[path] = fmt.Errorf("bobgui: no backend for %q", path)
			continue
		}
		if _, err := w.OpenDecodedFile(nextID, path, be); err != nil {
			if res.Failed == nil {
				res.Failed = make(map[string]error)
			}
			res.Failed[path] = err
			continue
		}
		res.Opened = append(res.Opened, path)
		nextID++
	}
	w.RefreshSummary()
	w.RefreshSelection()
	w.RefreshPosition()
	return res, nil
}
