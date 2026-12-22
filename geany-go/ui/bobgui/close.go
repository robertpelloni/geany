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

// CloseActiveDocument closes the active document (File > Close) and
// records its path in the window's recent history via TrackClose, so
// untitled buffers leave no entry while real files become restorable.
// The next document becomes active and both readouts refresh to
// the new state (zeros when nothing remains). It reports whether a
// close ran: a nil window or an empty window closes nothing. Tab-widget
// removal still needs native toolkit calls and is left to that layer.
func (w *Window) CloseActiveDocument() bool {
	if w == nil || len(w.docs) == 0 {
		return false
	}
	closed := w.docs[0]
	w.docs = append([]*editor.Document(nil), w.docs[1:]...)
	closed.TrackClose(w.RecentFiles())
	w.RefreshSummary()
	w.RefreshSelection()
	w.RefreshPosition()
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
// or an empty window reports nil. Tab-widget removal still needs native
// toolkit calls and is left to that layer.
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
	w.RefreshSummary()
	w.RefreshSelection()
	w.RefreshPosition()
	return closed
}

// CloseOtherDocuments closes every document except the active one
// ("Close All BUT This"), recording each real closed path in the
// window's recent history in doc order — so the last document becomes
// the history head — and refreshing both readouts on the document that
// stays open. It returns the tracked paths in close order;
// untitled buffers close silently and contribute nothing. A nil window,
// an empty window, or a single-document window reports nil.
// Tab-widget removal still needs native toolkit calls and is left to
// that layer.
func (w *Window) CloseOtherDocuments() []string {
	if w == nil || len(w.docs) <= 1 {
		return nil
	}
	active := w.docs[0]
	var closed []string
	kept := []*editor.Document{active}
	for _, doc := range w.docs[1:] {
		if doc == nil {
			continue
		}
		if doc.FileName != "" {
			closed = append(closed, doc.FileName)
		}
		doc.TrackClose(w.RecentFiles())
	}
	w.docs = kept
	w.RefreshSummary()
	w.RefreshSelection()
	w.RefreshPosition()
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
