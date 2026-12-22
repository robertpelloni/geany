package editor

import "testing"

// stubBackend is a minimal Backend holding plain text for Summary tests.
type stubBackend struct {
	text     string
	readOnly bool
	cursor   int
	selStart int
	selEnd   int
}

func (s *stubBackend) GetText() string                  { return s.text }
func (s *stubBackend) SetText(text string)              { s.text = text }
func (s *stubBackend) GetTextRange(start, end int) string {
	if start < 0 {
		start = 0
	}
	if end > len(s.text) {
		end = len(s.text)
	}
	if start >= end {
		return ""
	}
	return s.text[start:end]
}
func (s *stubBackend) InsertText(pos int, text string) {
	if pos < 0 {
		pos = 0
	}
	if pos > len(s.text) {
		pos = len(s.text)
	}
	s.text = s.text[:pos] + text + s.text[pos:]
}
func (s *stubBackend) DeleteRange(start, end int) {
	if start < 0 {
		start = 0
	}
	if end > len(s.text) {
		end = len(s.text)
	}
	if start < end {
		s.text = s.text[:start] + s.text[end:]
	}
}
func (s *stubBackend) GetLineCount() int            { return 0 }
func (s *stubBackend) GetLineLength(line int) int   { return 0 }
func (s *stubBackend) SetReadOnly(ro bool)          { s.readOnly = ro }
func (s *stubBackend) IsReadOnly() bool             { return s.readOnly }
func (s *stubBackend) GetCursorPos() int            { return s.cursor }
func (s *stubBackend) SetCursorPos(pos int)         { s.cursor = pos }
func (s *stubBackend) GetSelection() (int, int)      { return s.selStart, s.selEnd }
func (s *stubBackend) SetSelection(start, end int)   { s.selStart, s.selEnd = start, end }

func TestSummarizeTable(t *testing.T) {
	for _, tc := range []struct {
		text string
		want Summary
	}{
		{"", Summary{}},
		{"hello", Summary{Bytes: 5, Chars: 5, Words: 1, Lines: 1}},
		{"hello world\nsecond line\n", Summary{Bytes: 24, Chars: 24, Words: 4, Lines: 2}},
		{"a\r\nb\r\n", Summary{Bytes: 6, Chars: 6, Words: 2, Lines: 2}},
		{"a\rb", Summary{Bytes: 3, Chars: 3, Words: 2, Lines: 2}},
		// Multibyte: 2 runes, 6 bytes, still one word and one line.
		{"héllo", Summary{Bytes: 6, Chars: 5, Words: 1, Lines: 1}},
		// Whitespace-only: bytes and lines exist, words do not.
		{"  \n\t\n", Summary{Bytes: 5, Chars: 5, Words: 0, Lines: 2}},
	} {
		if got := Summarize(tc.text); got != tc.want {
			t.Fatalf("Summarize(%q) = %+v, want %+v", tc.text, got, tc.want)
		}
	}
}

func TestDocumentSummary(t *testing.T) {
	var nilDoc *Document
	if got := nilDoc.Summary(); got != (Summary{}) {
		t.Fatalf("nil document must summarize zero: %+v", got)
	}
	bare := &Document{}
	if got := bare.Summary(); got != (Summary{}) {
		t.Fatalf("nil backend must summarize zero: %+v", got)
	}
	doc := NewDocument(1, "notes.txt", &stubBackend{text: "hello world\nsecond line\n"})
	if got := doc.Summary(); got != (Summary{Bytes: 24, Chars: 24, Words: 4, Lines: 2}) {
		t.Fatalf("document summary wrong: %+v", got)
	}
}
