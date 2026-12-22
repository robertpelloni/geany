package engine

import "strings"

// LineEndingStyle names the three line-break conventions the Notepad++
// Edit > EOL Conversion menu switches between: Unix (LF), Windows
// (CRLF), and old Mac (CR).
type LineEndingStyle string

const (
	// LineEndingLF is Unix-style "\n".
	LineEndingLF LineEndingStyle = "LF"
	// LineEndingCRLF is Windows-style "\r\n".
	LineEndingCRLF LineEndingStyle = "CRLF"
	// LineEndingCR is old-Mac-style "\r".
	LineEndingCR LineEndingStyle = "CR"
)

// ConvertLineEndings rewrites every line break in text to style: first
// CRLF pairs collapse to "\n", then any remaining lone "\r" becomes "\n",
// and finally "\n" expands to the target. Mixed input therefore
// normalizes instead of doubling breaks. An unknown or empty style is a
// documented no-op returning text unchanged, so callers can pass
// user-chosen values straight through.
func ConvertLineEndings(text string, style LineEndingStyle) string {
	unified := strings.ReplaceAll(text, "\r\n", "\n")
	unified = strings.ReplaceAll(unified, "\r", "\n")
	switch style {
	case LineEndingLF:
		return unified
	case LineEndingCRLF:
		return strings.ReplaceAll(unified, "\n", "\r\n")
	case LineEndingCR:
		return strings.ReplaceAll(unified, "\n", "\r")
	default:
		return text
	}
}

// DetectLineEndingStyle reports the first line break in text: CRLF when a
// "\r\n" pair leads, LF for a lone "\n", CR for a lone "\r". Text with no
// line break reports "" so callers can keep the buffer's current style
// instead of guessing.
func DetectLineEndingStyle(text string) LineEndingStyle {
	for i := 0; i < len(text); i++ {
		switch text[i] {
		case '\n':
			if i > 0 && text[i-1] == '\r' {
				return LineEndingCRLF
			}
			return LineEndingLF
		case '\r':
			if i+1 < len(text) && text[i+1] == '\n' {
				return LineEndingCRLF
			}
			return LineEndingCR
		}
	}
	return ""
}
