package editor

import (
	"github.com/geany/geany-go/engine"
)

// ConvertLineEndings rewrites the backend text's line breaks to style,
// backing the Edit > EOL Conversion menu. It reports whether a
// conversion ran: nil documents, nil backends, and unknown or empty
// styles report false and leave the buffer untouched so no-op requests
// never dirty the document.
func (d *Document) ConvertLineEndings(style engine.LineEndingStyle) bool {
	if d == nil || d.Backend == nil {
		return false
	}
	switch style {
	case engine.LineEndingLF, engine.LineEndingCRLF, engine.LineEndingCR:
	default:
		return false
	}
	d.Backend.SetText(engine.ConvertLineEndings(d.Backend.GetText(), style))
	return true
}
