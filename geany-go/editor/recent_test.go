package editor

import (
	"os"
	"path/filepath"
	"testing"
)

func TestRecentFilesAddDedupTrim(t *testing.T) {
	r := NewRecentFiles(3)
	r.Add("")
	if r.Len() != 0 {
		t.Fatalf("empty path should be ignored, len=%d", r.Len())
	}
	r.Add("a.txt")
	r.Add("b.txt")
	r.Add("a.txt") // re-add moves to front, no duplicate
	got := r.List()
	if len(got) != 2 || got[0] != "a.txt" || got[1] != "b.txt" {
		t.Fatalf("dedup/move-front failed, got %v", got)
	}
	r.Add("c.txt")
	r.Add("d.txt") // exceeds capacity 3, trims tail
	got = r.List()
	// Trace: [a,b] -> [c,a,b] -> [d,c,a,b] -> trim -> [d,c,a].
	if len(got) != 3 || got[0] != "d.txt" || got[1] != "c.txt" || got[2] != "a.txt" {
		t.Fatalf("capacity trim failed, got %v", got)
	}
	// Returned slice must be a copy.
	got[0] = "mutated"
	if head, _ := r.MostRecent(); head == "mutated" {
		t.Fatalf("List leaked internal storage")
	}
}

func TestRecentFilesRestoreLastOpenAll(t *testing.T) {
	r := NewRecentFiles(0) // defaults to DefaultRecentCapacity
	if r.Len() != 0 {
		t.Fatalf("expected empty history")
	}
	if _, ok := r.RestoreLast(); ok {
		t.Fatalf("RestoreLast on empty history should report false")
	}
	r.Add("a.txt")
	r.Add("b.txt")
	all := r.OpenAll()
	if len(all) != 2 || all[0] != "b.txt" {
		t.Fatalf("OpenAll snapshot wrong, got %v", all)
	}
	head, ok := r.RestoreLast() // "Restore Recent Closed File" pops head
	if !ok || head != "b.txt" {
		t.Fatalf("RestoreLast = %q,%v, want b.txt,true", head, ok)
	}
	if r.Len() != 1 {
		t.Fatalf("expected 1 entry after pop, got %d", r.Len())
	}
	r.Remove("a.txt")
	if r.Len() != 0 {
		t.Fatalf("Remove failed, len=%d", r.Len())
	}
	r.Add("x.txt")
	r.Clear()
	if r.Len() != 0 {
		t.Fatalf("Clear failed, len=%d", r.Len())
	}
}

func TestDocumentTrackClose(t *testing.T) {
	r := NewRecentFiles(5)
	untitled := NewDocument(1, "", nil)
	untitled.TrackClose(r) // untitled buffers contribute nothing
	if r.Len() != 0 {
		t.Fatalf("untitled close should not record history")
	}
	doc := NewDocument(2, "/tmp/example.txt", nil)
	doc.TrackClose(r)
	doc.TrackClose(nil) // nil history is a safe no-op
	if got := r.List(); len(got) != 1 || got[0] != "/tmp/example.txt" {
		t.Fatalf("TrackClose failed, got %v", got)
	}
}

func TestDocumentSaveCopyAs(t *testing.T) {
	dir := t.TempDir()
	orig := filepath.Join(dir, "orig.txt")
	doc := NewDocument(1, orig, nil)
	doc.Changed = true
	if err := doc.Save([]byte("original")); err != nil {
		t.Fatalf("Save failed: %v", err)
	}
	doc.Changed = true // saving a copy must not clear this; re-dirty it
	copyPath := filepath.Join(dir, "copy.txt")
	if err := doc.SaveCopyAs(copyPath, []byte("copied")); err != nil {
		t.Fatalf("SaveCopyAs failed: %v", err)
	}
	data, err := os.ReadFile(copyPath)
	if err != nil || string(data) != "copied" {
		t.Fatalf("copy content = %q, err=%v", string(data), err)
	}
	if doc.FileName != orig {
		t.Fatalf("SaveCopyAs changed FileName to %q", doc.FileName)
	}
	if !doc.Changed {
		t.Fatalf("SaveCopyAs should leave Changed untouched")
	}
	if err := doc.SaveCopyAs("", []byte("x")); err == nil {
		t.Fatalf("expected error for empty destination")
	}
	// BOM sources produce BOM copies.
	bomDoc := NewDocument(2, filepath.Join(dir, "bom.txt"), nil)
	bomDoc.HasBOM = true
	bomDoc.Encoding = "UTF-8"
	bomCopy := filepath.Join(dir, "bom_copy.txt")
	if err := bomDoc.SaveCopyAs(bomCopy, []byte("AB")); err != nil {
		t.Fatalf("BOM SaveCopyAs failed: %v", err)
	}
	raw, _ := os.ReadFile(bomCopy)
	if len(raw) != 5 || raw[0] != 0xEF || raw[1] != 0xBB || raw[2] != 0xBF {
		t.Fatalf("BOM was not preserved in copy, got %v", raw)
	}
}
