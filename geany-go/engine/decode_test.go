package engine

import "testing"

func TestDecodeToUTF8BOMs(t *testing.T) {
	for _, tc := range []struct {
		name string
		data []byte
		text string
		enc  string
	}{
		{"utf8", []byte{0xEF, 0xBB, 0xBF, 'A'}, "A", "UTF-8"},
		{"utf16le", []byte{0xFF, 0xFE, 0x41, 0x00}, "A", "UTF-16 LE"},
		{"utf16be hello", []byte{0xFE, 0xFF, 0x00, 0x68, 0x00, 0xE9, 0x00, 0x6C, 0x00, 0x6C, 0x00, 0x6F}, "héllo", "UTF-16 BE"},
		{"utf32le", []byte{0xFF, 0xFE, 0x00, 0x00, 0x41, 0x00, 0x00, 0x00}, "A", "UTF-32 LE"},
		{"utf32be", []byte{0x00, 0x00, 0xFE, 0xFF, 0x00, 0x00, 0x00, 0x41}, "A", "UTF-32 BE"},
		{"plain", []byte("hello"), "hello", "UTF-8"},
		{"empty", nil, "", "UTF-8"},
	} {
		text, enc := DecodeToUTF8(tc.data)
		if text != tc.text || enc != tc.enc {
			t.Fatalf("%s: got (%q, %q), want (%q, %q)", tc.name, text, enc, tc.text, tc.enc)
		}
	}
}

func TestDecodeToUTF8Degenerate(t *testing.T) {
	// Trailing partial units drop: one leftover byte holds no UTF-16 unit.
	if text, enc := DecodeToUTF8([]byte{0xFF, 0xFE, 0x41}); text != "" || enc != "UTF-16 LE" {
		t.Fatalf("odd body must decode empty: (%q, %q)", text, enc)
	}
	// Three leftover bytes hold no UTF-32 word.
	if text, enc := DecodeToUTF8([]byte{0xFF, 0xFE, 0x00, 0x00, 0x41, 0x00, 0x00}); text != "" || enc != "UTF-32 LE" {
		t.Fatalf("short body must decode empty: (%q, %q)", text, enc)
	}
	// Unpaired UTF-16 surrogate becomes U+FFFD, the following unit survives.
	text, enc := DecodeToUTF8([]byte{0xFF, 0xFE, 0x3D, 0xD8, 0x41, 0x00})
	if text != "�A" || enc != "UTF-16 LE" {
		t.Fatalf("unpaired surrogate wrong: (%q, %q)", text, enc)
	}
	// Out-of-range UTF-32 word becomes U+FFFD.
	text, enc = DecodeToUTF8([]byte{0x00, 0x00, 0xFE, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF})
	if text != "�" || enc != "UTF-32 BE" {
		t.Fatalf("out-of-range word wrong: (%q, %q)", text, enc)
	}
	// Surrogate-half UTF-32 BE word (0xD83D) becomes U+FFFD.
	text, enc = DecodeToUTF8([]byte{0x00, 0x00, 0xFE, 0xFF, 0x00, 0x00, 0xD8, 0x3D})
	if text != "�" || enc != "UTF-32 BE" {
		t.Fatalf("surrogate word wrong: (%q, %q)", text, enc)
	}
	// Unknown input passes its bytes through untouched for manual choice.
	raw := []byte{0x80}
	text, enc = DecodeToUTF8(raw)
	if enc != "Unknown" || text != string(raw) {
		t.Fatalf("unknown passthrough wrong: (%q, %q)", text, enc)
	}
}
