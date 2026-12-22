package editor

import (
	"testing"

	"github.com/geany/geany-go/engine"
)

func TestDocumentConvertLineEndings(t *testing.T) {
	backend := &stubBackend{text: "a\r\nb\r\n"}
	doc := NewDocument(1, "notes.txt", backend)
	if !doc.ConvertLineEndings(engine.LineEndingLF) {
		t.Fatal("CRLF->LF must report a conversion")
	}
	if got := backend.GetText(); got != "a\nb\n" {
		t.Fatalf("backend text wrong: %q", got)
	}
	// Unknown and empty styles are no-ops that leave text untouched.
	if doc.ConvertLineEndings("bogus") {
		t.Fatal("bogus style must report no conversion")
	}
	if doc.ConvertLineEndings("") {
		t.Fatal("empty style must report no conversion")
	}
	if got := backend.GetText(); got != "a\nb\n" {
		t.Fatalf("no-op styles must not touch text: %q", got)
	}
	// Nil document and nil backend stay safe.
	var nilDoc *Document
	if nilDoc.ConvertLineEndings(engine.LineEndingLF) {
		t.Fatal("nil document must report no conversion")
	}
	bare := &Document{}
	if bare.ConvertLineEndings(engine.LineEndingLF) {
		t.Fatal("nil backend must report no conversion")
	}
}
