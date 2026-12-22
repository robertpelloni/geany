package session

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/geany/geany-go/editor"
	"github.com/geany/geany-go/ui"
)

func TestCaptureSortsAndCopies(t *testing.T) {
	docs := []DocState{
		{Path: "/tmp/b.go", CaretLine: 3, CaretCol: 1},
		{Path: "/tmp/a.go", CaretLine: 1, CaretCol: 0, ReadOnly: true, Encoding: "UTF-8"},
	}
	snap := Capture(docs, "Dark", "bobgui", 1700000000)
	if snap.Version != Version || snap.SavedUnix != 1700000000 {
		t.Fatalf("capture should stamp version and time, got %+v", snap)
	}
	if snap.Theme != "Dark" || snap.ActiveFrontend != "bobgui" {
		t.Fatalf("capture should keep theme and frontend, got %+v", snap)
	}
	got := snap.DocPaths()
	if len(got) != 2 || got[0] != "/tmp/a.go" || got[1] != "/tmp/b.go" {
		t.Fatalf("docs should sort by path, got %v", got)
	}
	// Mutating the input after capture must not move the snapshot.
	docs[0].Path = "/tmp/zzz.go"
	if snap.Docs[1].Path != "/tmp/b.go" {
		t.Fatalf("capture leaked input storage, got %+v", snap.Docs)
	}
}

func TestSnapshotValidate(t *testing.T) {
	good := Capture([]DocState{{Path: "/tmp/a.go"}}, "Dark", "bobgui", 0)
	if err := good.Validate(); err != nil {
		t.Fatalf("valid snapshot rejected: %v", err)
	}
	empty := Capture(nil, "Dark", "bobgui", 0)
	if err := empty.Validate(); err != nil {
		t.Fatalf("empty doc list is valid: %v", err)
	}
	badVersion := good
	badVersion.Version = 99
	if err := badVersion.Validate(); err == nil {
		t.Fatalf("wrong version should fail validation")
	}
	noPath := Capture([]DocState{{Path: ""}}, "Dark", "bobgui", 0)
	if err := noPath.Validate(); err == nil {
		t.Fatalf("pathless doc should fail validation")
	}
	negCaret := Capture([]DocState{{Path: "/tmp/a.go", CaretLine: -1}}, "Dark", "bobgui", 0)
	if err := negCaret.Validate(); err == nil {
		t.Fatalf("negative caret should fail validation")
	}
}

func TestSnapshotApplyTheme(t *testing.T) {
	snap := Capture(nil, "Dark", "bobgui", 0)
	var nilReg *ui.Registry
	snap.ApplyTheme(nilReg) // must not panic
	reg := ui.NewRegistry()
	if got := reg.ThemeManager().ThemeName(); got != "Default" {
		t.Fatalf("fresh registry should default, got %q", got)
	}
	snap.ApplyTheme(reg)
	if got := reg.ThemeManager().ThemeName(); got != "Dark" {
		t.Fatalf("apply should restore theme, got %q", got)
	}
	blank := Capture(nil, "", "bobgui", 0)
	blank.ApplyTheme(reg) // empty theme is a no-op
	if got := reg.ThemeManager().ThemeName(); got != "Dark" {
		t.Fatalf("empty theme must not clobber, got %q", got)
	}
}

func TestSnapshotReopen(t *testing.T) {
	snap := Capture([]DocState{
		{Path: "/tmp/b.go"},
		{Path: "/tmp/a.go"},
		{Path: "/tmp/missing.go"},
	}, "Dark", "bobgui", 0)
	var calls []string
	open := func(path string) error {
		calls = append(calls, path)
		if path == "/tmp/missing.go" {
			return fmt.Errorf("not found: %s", path)
		}
		return nil
	}
	res, err := snap.Reopen(open)
	if err != nil {
		t.Fatalf("valid snapshot should reopen: %v", err)
	}
	// Stable order, every path attempted, failure isolated.
	if len(calls) != 3 || calls[0] != "/tmp/a.go" || calls[1] != "/tmp/b.go" || calls[2] != "/tmp/missing.go" {
		t.Fatalf("reopen should walk sorted paths, got %v", calls)
	}
	if len(res.Opened) != 2 || res.Opened[0] != "/tmp/a.go" || res.Opened[1] != "/tmp/b.go" {
		t.Fatalf("opened set wrong, got %v", res.Opened)
	}
	if len(res.Failed) != 1 || res.Failed["/tmp/missing.go"] == nil {
		t.Fatalf("failed set wrong, got %v", res.Failed)
	}
	// Invalid snapshots open nothing.
	bad := snap
	bad.Version = 99
	called := false
	if _, err := bad.Reopen(func(string) error { called = true; return nil }); err == nil {
		t.Fatalf("invalid snapshot should fail validation")
	}
	if called {
		t.Fatalf("validation failure must open nothing")
	}
	// Nil opener fails every path explicitly instead of panicking.
	res, err = snap.Reopen(nil)
	if err != nil {
		t.Fatalf("nil opener is a per-path failure, not a validation error: %v", err)
	}
	if len(res.Opened) != 0 || len(res.Failed) != 3 {
		t.Fatalf("nil opener should fail all paths, got %+v", res)
	}
}

func TestSnapshotReopenIntoEditor(t *testing.T) {
	ed := editor.NewEditor()
	snap := Capture([]DocState{
		{Path: "/tmp/session_b.go"},
		{Path: "/tmp/session_a.go"},
	}, "Dark", "bobgui", 0)
	res, err := snap.Reopen(EditorOpener(ed))
	if err != nil {
		t.Fatalf("reopen into editor should succeed: %v", err)
	}
	if len(res.Opened) != 2 || len(res.Failed) != 0 {
		t.Fatalf("all paths should open, got %+v", res)
	}
	if ed.DocumentCount() != 2 {
		t.Fatalf("editor should hold 2 documents, got %d", ed.DocumentCount())
	}
	cur := ed.GetCurrentDocument()
	if cur == nil || cur.FileName == "" {
		t.Fatalf("editor should have an active document, got %+v", cur)
	}
	// Nil editor fails explicitly instead of panicking.
	bad, err := snap.Reopen(EditorOpener(nil))
	if err != nil {
		t.Fatalf("nil editor is a per-path failure: %v", err)
	}
	if len(bad.Opened) != 0 || len(bad.Failed) != 2 {
		t.Fatalf("nil editor should fail all paths, got %+v", bad)
	}
}

func TestSnapshotSaveLoad(t *testing.T) {
	snap := Capture([]DocState{
		{Path: "/tmp/b.go", CaretLine: 3, CaretCol: 1},
		{Path: "/tmp/a.go", ReadOnly: true, Encoding: "UTF-8"},
	}, "Dark", "bobgui", 1700000000)
	if err := snap.Save(""); err == nil {
		t.Fatalf("empty path should fail")
	}
	path := filepath.Join(t.TempDir(), "session.json")
	if err := snap.Save(path); err != nil {
		t.Fatalf("save failed: %v", err)
	}
	loaded, err := Load(path)
	if err != nil {
		t.Fatalf("load failed: %v", err)
	}
	if loaded.Version != Version || loaded.SavedUnix != 1700000000 ||
		loaded.Theme != "Dark" || loaded.ActiveFrontend != "bobgui" {
		t.Fatalf("header fields changed, got %+v", loaded)
	}
	got := loaded.DocPaths()
	if len(got) != 2 || got[0] != "/tmp/a.go" || got[1] != "/tmp/b.go" {
		t.Fatalf("doc order/content changed, got %v", got)
	}
	if loaded.Docs[1].CaretLine != 3 || loaded.Docs[1].CaretCol != 1 {
		t.Fatalf("caret changed, got %+v", loaded.Docs[1])
	}
	if !loaded.Docs[0].ReadOnly || loaded.Docs[0].Encoding != "UTF-8" {
		t.Fatalf("flags changed, got %+v", loaded.Docs[0])
	}
	// Saved snapshot restores through the full path: load, reopen, theme.
	ed := editor.NewEditor()
	res, err := loaded.Reopen(EditorOpener(ed))
	if err != nil || len(res.Opened) != 2 || ed.DocumentCount() != 2 {
		t.Fatalf("saved snapshot should restore, got %+v,%v", res, err)
	}
	reg := ui.NewRegistry()
	loaded.ApplyTheme(reg)
	if got := reg.ThemeManager().ThemeName(); got != "Dark" {
		t.Fatalf("saved theme should restore, got %q", got)
	}
	// Missing, corrupt, and schema-violating files all fail.
	if _, err := Load(filepath.Join(t.TempDir(), "absent.json")); err == nil {
		t.Fatalf("missing file should fail")
	}
	corrupt := filepath.Join(t.TempDir(), "corrupt.json")
	if err := os.WriteFile(corrupt, []byte("{oops"), 0644); err != nil {
		t.Fatalf("fixture write failed: %v", err)
	}
	if _, err := Load(corrupt); err == nil {
		t.Fatalf("corrupt file should fail")
	}
	violating := filepath.Join(t.TempDir(), "violating.json")
	if err := os.WriteFile(violating, []byte(`{"Version":99,"Docs":[]}`), 0644); err != nil {
		t.Fatalf("fixture write failed: %v", err)
	}
	if _, err := Load(violating); err == nil {
		t.Fatalf("schema violation should fail")
	}
}
