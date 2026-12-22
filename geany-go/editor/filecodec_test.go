package editor

import (
	"os"
	"path/filepath"
	"testing"
)

func TestOpenDecodedRecordsCodec(t *testing.T) {
	root := t.TempDir()
	p := filepath.Join(root, "utf16le.txt")
	if err := os.WriteFile(p, []byte{0xFF, 0xFE, 'h', 0x00, 'i', 0x00}, 0o644); err != nil {
		t.Fatal(err)
	}
	backend := &stubBackend{}
	doc, err := OpenDecoded(7, p, backend)
	if err != nil {
		t.Fatal(err)
	}
	if doc.ID != 7 || doc.FileName != p || doc.BaseName != "utf16le.txt" {
		t.Fatalf("identity wrong: %+v", doc)
	}
	if doc.Encoding != "UTF-16 LE" || !doc.HasBOM {
		t.Fatalf("codec not recorded: %+v", doc)
	}
	if got := backend.GetText(); got != "hi" {
		t.Fatalf("backend text wrong: %q", got)
	}
	if got := doc.Summary(); got.Words != 1 || got.Chars != 2 {
		t.Fatalf("opened doc summary wrong: %+v", got)
	}
}

func TestOpenDecodedPlainAndErrors(t *testing.T) {
	root := t.TempDir()
	p := filepath.Join(root, "plain.txt")
	if err := os.WriteFile(p, []byte("hello"), 0o644); err != nil {
		t.Fatal(err)
	}
	doc, err := OpenDecoded(1, p, &stubBackend{})
	if err != nil {
		t.Fatal(err)
	}
	if doc.Encoding != "UTF-8" || doc.HasBOM {
		t.Fatalf("plain open must be BOM-less UTF-8: %+v", doc)
	}
	// Missing files fail with no document.
	if doc, err := OpenDecoded(2, filepath.Join(root, "missing.txt"), &stubBackend{}); err == nil || doc != nil {
		t.Fatalf("missing file must fail with nil doc: %+v, %v", doc, err)
	}
	// Nil backends fail before touching disk state.
	if doc, err := OpenDecoded(3, p, nil); err == nil || doc != nil {
		t.Fatalf("nil backend must fail with nil doc: %+v, %v", doc, err)
	}
}
