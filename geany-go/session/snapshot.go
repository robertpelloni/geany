// Package session captures and reapplies cross-toolkit session state:
// which documents were open, which theme was active, and which frontend
// owned the session. Document contents stay with the editor backend; the
// snapshot carries reopen metadata plus the UI state needed to make a
// restored session look identical. Callers reopen DocPaths through the
// editor and hand the snapshot's theme to the registry.
package session

import (
	"encoding/json"
	"fmt"
	"os"
	"sort"

	"github.com/geany/geany-go/editor"
	"github.com/geany/geany-go/ui"
)

// Version is the only snapshot schema this code reads back.
const Version = 1

// DocState is the reopen metadata for one open document.
type DocState struct {
	Path      string
	CaretLine int
	CaretCol  int
	ReadOnly  bool
	Encoding  string
}

// Snapshot is a stable, sorted capture of one IDE session.
type Snapshot struct {
	Version        int
	SavedUnix      int64
	Theme          string
	ActiveFrontend string
	Docs           []DocState
}

// Capture copies and path-sorts the open documents into a Snapshot so
// repeated captures of the same session compare equal.
func Capture(docs []DocState, theme, frontend string, nowUnix int64) Snapshot {
	cp := make([]DocState, len(docs))
	copy(cp, docs)
	sort.Slice(cp, func(i, j int) bool { return cp[i].Path < cp[j].Path })
	return Snapshot{
		Version:        Version,
		SavedUnix:      nowUnix,
		Theme:          theme,
		ActiveFrontend: frontend,
		Docs:           cp,
	}
}

// Validate rejects snapshots this code cannot read back: wrong schema
// versions, pathless documents, and negative caret positions. An empty
// document list is valid and means "nothing was open".
func (s Snapshot) Validate() error {
	if s.Version != Version {
		return fmt.Errorf("unsupported session version %d", s.Version)
	}
	for i, d := range s.Docs {
		if d.Path == "" {
			return fmt.Errorf("doc %d has no path", i)
		}
		if d.CaretLine < 0 || d.CaretCol < 0 {
			return fmt.Errorf("doc %q has a negative caret", d.Path)
		}
	}
	return nil
}

// DocPaths returns the snapshot's document paths in stable order for the
// caller to reopen through the editor backend.
func (s Snapshot) DocPaths() []string {
	out := make([]string, 0, len(s.Docs))
	for _, d := range s.Docs {
		out = append(out, d.Path)
	}
	return out
}

// ApplyTheme renames the registry's shared theme to the snapshot's theme
// so every frontend renders the restored session identically. A nil
// registry or an empty snapshot theme is a no-op.
func (s Snapshot) ApplyTheme(r *ui.Registry) {
	if r == nil || s.Theme == "" {
		return
	}
	r.ThemeManager().Rename(s.Theme)
}

// Save writes the snapshot as indented JSON to path so sessions survive
// restarts. An empty path is rejected.
func (s Snapshot) Save(path string) error {
	if path == "" {
		return fmt.Errorf("no snapshot path")
	}
	data, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0644)
}

// Load reads, parses, and validates a snapshot file written by Save.
// Corrupt files and schema violations both return errors with nothing
// left half-loaded.
func Load(path string) (Snapshot, error) {
	var s Snapshot
	data, err := os.ReadFile(path)
	if err != nil {
		return s, err
	}
	if err := json.Unmarshal(data, &s); err != nil {
		return s, err
	}
	if err := s.Validate(); err != nil {
		return s, err
	}
	return s, nil
}

// EditorOpener adapts an editor.Editor into a Reopen opener so snapshots
// restore straight into the backend document registry. A nil editor fails
// every path explicitly instead of panicking.
func EditorOpener(e *editor.Editor) func(path string) error {
	return func(path string) error {
		if e == nil {
			return fmt.Errorf("no editor for %q", path)
		}
		_, err := e.OpenDocument(path)
		return err
	}
}

// RestoreResult reports what a reopen pass did: every path the opener
// accepted, plus each path it refused with the opener's error.
type RestoreResult struct {
	Opened []string
	Failed map[string]error
}

// Reopen validates the snapshot, then asks open to reopen every snapshot
// path in stable order for the caller (typically the editor backend). It
// attempts every path even when some fail, so one missing file cannot
// abort the rest of the session. A validation failure opens nothing and
// returns the validation error; a nil opener fails every path explicitly
// instead of silently succeeding.
func (s Snapshot) Reopen(open func(path string) error) (RestoreResult, error) {
	res := RestoreResult{Failed: make(map[string]error)}
	if err := s.Validate(); err != nil {
		return res, err
	}
	for _, path := range s.DocPaths() {
		if open == nil {
			res.Failed[path] = fmt.Errorf("no opener for %q", path)
			continue
		}
		if err := open(path); err != nil {
			res.Failed[path] = err
			continue
		}
		res.Opened = append(res.Opened, path)
	}
	return res, nil
}
