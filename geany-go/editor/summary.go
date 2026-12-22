package editor

import (
	"strings"
	"unicode/utf8"
)

// Summary mirrors the Notepad++ View > Summary dialog: byte, character,
// word, and line counts for a buffer. Chars counts runes (so multibyte
// text is measured the way the user sees it), Words counts
// whitespace-separated fields, and Lines counts visual lines after
// unifying CRLF pairs and lone CRs to "\n".
type Summary struct {
	Bytes int
	Chars int
	Words int
	Lines int
}

// Summarize tallies text. Empty text reports all zeros; otherwise lines
// equal the newline count plus one when the buffer does not end in one.
func Summarize(text string) Summary {
	unified := strings.ReplaceAll(text, "\r\n", "\n")
	unified = strings.ReplaceAll(unified, "\r", "\n")
	lines := 0
	if unified != "" {
		lines = strings.Count(unified, "\n")
		if !strings.HasSuffix(unified, "\n") {
			lines++
		}
	}
	return Summary{
		Bytes: len(text),
		Chars: utf8.RuneCountInString(text),
		Words: len(strings.Fields(text)),
		Lines: lines,
	}
}

// Summary tallies the owning document's current backend text. A nil
// document or a nil backend reports the zero Summary so status-bar reads
// never panic before a buffer attaches.
func (d *Document) Summary() Summary {
	if d == nil || d.Backend == nil {
		return Summary{}
	}
	return Summarize(d.Backend.GetText())
}
