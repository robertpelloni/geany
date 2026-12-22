package engine

import "testing"

func TestConvertLineEndingsDirections(t *testing.T) {
	if got := ConvertLineEndings("a\r\nb\r\n", LineEndingLF); got != "a\nb\n" {
		t.Fatalf("CRLF->LF wrong: %q", got)
	}
	if got := ConvertLineEndings("a\nb\n", LineEndingCRLF); got != "a\r\nb\r\n" {
		t.Fatalf("LF->CRLF wrong: %q", got)
	}
	if got := ConvertLineEndings("a\rb\r", LineEndingLF); got != "a\nb\n" {
		t.Fatalf("CR->LF wrong: %q", got)
	}
	if got := ConvertLineEndings("a\nb\n", LineEndingCR); got != "a\rb\r" {
		t.Fatalf("LF->CR wrong: %q", got)
	}
	// Mixed input normalizes without doubling: CRLF pairs collapse first.
	if got := ConvertLineEndings("a\r\nb\nc\rd\r\n", LineEndingCRLF); got != "a\r\nb\r\nc\r\nd\r\n" {
		t.Fatalf("mixed->CRLF wrong: %q", got)
	}
}

func TestConvertLineEndingsIdentity(t *testing.T) {
	// Same-style input round-trips byte-identical.
	for _, tc := range []struct {
		text  string
		style LineEndingStyle
	}{
		{"a\nb\n", LineEndingLF},
		{"a\r\nb\r\n", LineEndingCRLF},
		{"a\rb\r", LineEndingCR},
		{"", LineEndingLF},
		{"no breaks", LineEndingCRLF},
	} {
		if got := ConvertLineEndings(tc.text, tc.style); got != tc.text {
			t.Fatalf("identity failed for %q as %s: %q", tc.text, tc.style, got)
		}
	}
	// Unknown and empty styles are documented no-ops, even on mixed text.
	mixed := "a\r\nb\nc\r"
	if got := ConvertLineEndings(mixed, ""); got != mixed {
		t.Fatalf("empty style must not touch text: %q", got)
	}
	if got := ConvertLineEndings(mixed, "bogus"); got != mixed {
		t.Fatalf("bogus style must not touch text: %q", got)
	}
}

func TestDetectLineEndingStyle(t *testing.T) {
	for _, tc := range []struct {
		text string
		want LineEndingStyle
	}{
		{"a\r\nb", LineEndingCRLF},
		{"a\nb", LineEndingLF},
		{"a\rb", LineEndingCR},
		{"\nleading", LineEndingLF},
		{"\rleading", LineEndingCR},
		{"no breaks", ""},
		{"", ""},
		// First break wins in mixed buffers.
		{"a\nb\r\nc", LineEndingLF},
		{"a\rb\nc", LineEndingCR},
	} {
		if got := DetectLineEndingStyle(tc.text); got != tc.want {
			t.Fatalf("detect %q = %q, want %q", tc.text, got, tc.want)
		}
	}
	// Detect/convert round-trip: detected style converts back identically.
	for _, text := range []string{"a\r\nb\r\n", "a\nb\n", "a\rb\r"} {
		style := DetectLineEndingStyle(text)
		if style == "" {
			t.Fatalf("detect found no style in %q", text)
		}
		if got := ConvertLineEndings(text, style); got != text {
			t.Fatalf("round-trip failed for %q: %q", text, got)
		}
	}
}
