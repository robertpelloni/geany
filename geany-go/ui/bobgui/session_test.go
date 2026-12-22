package bobgui

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/geany/geany-go/editor"
	"github.com/geany/geany-go/session"
)

func TestWindowSessionRoundTrip(t *testing.T) {
	newBackend := func(string) editor.Backend { return &textBackend{} }
	// Nil window, empty path, nil factory, and missing files fail clean.
	var nilWindow *Window
	if err := nilWindow.SaveSession(filepath.Join(t.TempDir(), "s.json")); err == nil {
		t.Fatal("nil window save must fail")
	}
	if err := NewWindow().SaveSession(""); err == nil {
		t.Fatal("empty path save must fail")
	}
	if _, err := nilWindow.LoadSession("x", newBackend); err == nil {
		t.Fatal("nil window load must fail")
	}
	if _, err := NewWindow().LoadSession("x", nil); err == nil {
		t.Fatal("nil factory load must fail")
	}
	missing := filepath.Join(t.TempDir(), "missing.json")
	if res, err := NewWindow().LoadSession(missing, newBackend); err == nil || len(res.Opened) != 0 {
		t.Fatalf("missing file must fail with nothing opened: %+v, %v", res, err)
	}
	// Save two files plus an untitled buffer; only paths persist.
	root := t.TempDir()
	a := filepath.Join(root, "a.txt")
	b := filepath.Join(root, "b.txt")
	os.WriteFile(a, []byte("hello"), 0o644)
	os.WriteFile(b, []byte("line1\nline2"), 0o644)
	w := NewWindow()
	ba := &textBackend{}
	if _, err := w.OpenDecodedFile(1, a, ba); err != nil {
		t.Fatal(err)
	}
	ba.SetCursorPos(3)
	bb := &textBackend{}
	if _, err := w.OpenDecodedFile(2, b, bb); err != nil {
		t.Fatal(err)
	}
	w.AddDocument(editor.NewDocument(3, "", &textBackend{text: "untitled"}))
	sp := filepath.Join(root, "session.json")
	if err := w.SaveSession(sp); err != nil {
		t.Fatal(err)
	}
	snap, err := session.Load(sp)
	if err != nil {
		t.Fatal(err)
	}
	if len(snap.Docs) != 2 {
		t.Fatalf("untitled must not persist: %+v", snap.Docs)
	}
	if snap.Theme != "Default" {
		t.Fatalf("snapshot must record the theme: %q", snap.Theme)
	}
	// A fresh window restores both paths with the caret on doc a.
	v := NewWindow()
	res, err := v.LoadSession(sp, newBackend)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Opened) != 2 || len(res.Failed) != 0 {
		t.Fatalf("restore must open both paths: %+v", res)
	}
	if len(v.docs) != 2 {
		t.Fatalf("restored window must hold two docs: %d", len(v.docs))
	}
	if got := v.GetActiveDocument().Backend.GetText(); got != "hello" {
		t.Fatalf("first restored doc must be a.txt: %q", got)
	}
	if got := v.GetActiveDocument().GetCursorPosition(); got != 3 {
		t.Fatalf("caret must restore to offset 3: %d", got)
	}
	// A nil backend from the factory fails that path without aborting.
	v2 := NewWindow()
	res, err = v2.LoadSession(sp, func(path string) editor.Backend {
		if path == a {
			return nil
		}
		return &textBackend{}
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Opened) != 1 || len(res.Failed) != 1 {
		t.Fatalf("nil-backend path must fail alone: %+v", res)
	}
	if len(v2.docs) != 1 {
		t.Fatalf("failed path must register nothing: %d", len(v2.docs))
	}
}
