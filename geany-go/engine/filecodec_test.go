package engine

import (
	"os"
	"path/filepath"
	"testing"
)

func writeRaw(t *testing.T, path string, raw []byte) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, raw, 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestReadDecodedRoundTrip(t *testing.T) {
	root := t.TempDir()
	// UTF-16 LE with BOM decodes to plain text and records the codec.
	p := filepath.Join(root, "utf16le.txt")
	writeRaw(t, p, []byte{0xFF, 0xFE, 'h', 0x00, 'i', 0x00})
	got, err := ReadDecoded(p)
	if err != nil {
		t.Fatal(err)
	}
	if got.Text != "hi" || got.Encoding != "UTF-16 LE" || !got.HasBOM {
		t.Fatalf("utf16le open wrong: %+v", got)
	}
	// Plain UTF-8 records no BOM.
	p = filepath.Join(root, "plain.txt")
	writeRaw(t, p, []byte("hello"))
	got, err = ReadDecoded(p)
	if err != nil {
		t.Fatal(err)
	}
	if got.Text != "hello" || got.Encoding != "UTF-8" || got.HasBOM {
		t.Fatalf("plain open wrong: %+v", got)
	}
	// Missing files error instead of decoding zeros.
	if _, err := ReadDecoded(filepath.Join(root, "missing.txt")); err == nil {
		t.Fatal("missing file must error")
	}
}

func TestEncodeDecodeRoundTrip(t *testing.T) {
	for _, enc := range []string{"UTF-8", "UTF-16 LE", "UTF-16 BE", "UTF-32 LE", "UTF-32 BE"} {
		raw, err := EncodeToBytes("héllo", enc, true)
		if err != nil {
			t.Fatalf("%s encode: %v", enc, err)
		}
		text, decoded := DecodeToUTF8(raw)
		if text != "héllo" || decoded != enc {
			t.Fatalf("%s round-trip = (%q, %q)", enc, text, decoded)
		}
	}
	// UTF-8 without BOM is the identity.
	raw, err := EncodeToBytes("hi", "UTF-8", false)
	if err != nil || string(raw) != "hi" {
		t.Fatalf("utf-8 plain wrong: %q, %v", raw, err)
	}
	// Unknown encodings fail instead of misencoding.
	if _, err := EncodeToBytes("hi", "bogus", false); err == nil {
		t.Fatal("bogus encoding must error")
	}
}

func TestWriteEncodedFileRoundTrip(t *testing.T) {
	root := t.TempDir()
	p := filepath.Join(root, "sub", "doc.txt")
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := WriteEncodedFile(p, "héllo", "UTF-16 BE", true); err != nil {
		t.Fatal(err)
	}
	got, err := ReadDecoded(p)
	if err != nil {
		t.Fatal(err)
	}
	if got.Text != "héllo" || got.Encoding != "UTF-16 BE" || !got.HasBOM {
		t.Fatalf("encoded-file round-trip wrong: %+v", got)
	}
	// Bad encoding names fail before touching disk.
	bad := filepath.Join(root, "bad.txt")
	if err := WriteEncodedFile(bad, "hi", "bogus", false); err == nil {
		t.Fatal("bogus encoding must error")
	}
	if _, statErr := os.Stat(bad); !os.IsNotExist(statErr) {
		t.Fatal("failed encode must not create the file")
	}
}
