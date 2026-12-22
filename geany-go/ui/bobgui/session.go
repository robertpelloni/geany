package bobgui

import (
	"fmt"
	"time"

	"github.com/geany/geany-go/editor"
	"github.com/geany/geany-go/session"
)

// SaveSession captures the window's open documents (paths, caret
// positions, read-only flags, and encodings through
// DocStateFromDocument; untitled buffers are skipped because
// path-based reopen cannot restore them) plus the active theme into a
// snapshot file at path. A nil window or an empty path is an error;
// otherwise the error (if any) comes from writing the file.
func (w *Window) SaveSession(path string) error {
	if w == nil {
		return fmt.Errorf("bobgui: cannot save a session with a nil window")
	}
	if path == "" {
		return fmt.Errorf("bobgui: cannot save a session with no path")
	}
	var docs []session.DocState
	for _, doc := range w.docs {
		if doc == nil || doc.FileName == "" {
			continue
		}
		docs = append(docs, session.DocStateFromDocument(doc))
	}
	snap := session.Capture(docs, w.ThemeManager().ThemeName(), "bobgui", time.Now().Unix())
	return snap.Save(path)
}

// LoadSession restores a snapshot file: every recorded path reopens
// through OpenDecodedFile with a fresh backend from newBackend,
// recorded carets land through ApplyCarets, and both readouts refresh.
// It returns the per-path restore result. A nil window, a nil factory,
// or an unloadable file is an error with nothing registered; a backend
// factory returning nil fails that path explicitly without aborting
// the rest. Theme restoration stays with the registry/FFI layer, which
// owns the shared theme manager.
func (w *Window) LoadSession(path string, newBackend func(path string) editor.Backend) (session.RestoreResult, error) {
	var res session.RestoreResult
	if w == nil {
		return res, fmt.Errorf("bobgui: cannot load a session with a nil window")
	}
	if newBackend == nil {
		return res, fmt.Errorf("bobgui: cannot load a session with no backend factory")
	}
	snap, err := session.Load(path)
	if err != nil {
		return res, err
	}
	nextID := len(w.docs) + 1
	res, err = snap.Reopen(func(p string) error {
		be := newBackend(p)
		if be == nil {
			return fmt.Errorf("bobgui: no backend for %q", p)
		}
		if _, err := w.OpenDecodedFile(nextID, p, be); err != nil {
			return err
		}
		nextID++
		return nil
	})
	if err != nil {
		return res, err
	}
	snap.ApplyCarets(w.docs)
	w.RefreshSummary()
	w.RefreshSelection()
	w.RefreshPosition()
	return res, nil
}
