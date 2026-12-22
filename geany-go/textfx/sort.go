package textfx

import (
	"sort"
	"strings"
)

// SortLines splits text into lines and sorts them.
// ascending dictates the sort direction.
// caseSensitive dictates whether case matters during sorting.
func SortLines(text string, ascending bool, caseSensitive bool) string {
	lines := strings.Split(text, "\n")

	sort.Slice(lines, func(i, j int) bool {
		a := lines[i]
		b := lines[j]

		if !caseSensitive {
			a = strings.ToLower(a)
			b = strings.ToLower(b)
		}

		if ascending {
			return a < b
		}
		return a > b
	})

	return strings.Join(lines, "\n")
}

// ReverseLineOrder flips the order of lines in the text, bottom to top.
func ReverseLineOrder(text string) string {
	lines := strings.Split(text, "\n")
	for i, j := 0, len(lines)-1; i < j; i, j = i+1, j-1 {
		lines[i], lines[j] = lines[j], lines[i]
	}
	return strings.Join(lines, "\n")
}

// ConvertEOLToSpace converts all end-of-line characters (\r\n, \n, \r)
// into a single space each, mirroring the engine's EOL to Space blank
// operation.
func ConvertEOLToSpace(text string) string {
	text = strings.ReplaceAll(text, "\r\n", " ")
	text = strings.ReplaceAll(text, "\n", " ")
	text = strings.ReplaceAll(text, "\r", " ")
	return text
}

// ConvertSpaceToEOL converts every space into a newline, mirroring the
// engine's Space to EOL blank operation. Runs of spaces become runs of
// newlines: there is no collapsing, matching the engine's raw parity.
func ConvertSpaceToEOL(text string) string {
	return strings.ReplaceAll(text, " ", "\n")
}

// DeleteLine removes the 1-based line from text. Lines clamp into the
// buffer: below 1 removes the first line and past the last line removes
// the last line, so deleting from an empty buffer yields empty text.
func DeleteLine(text string, line int) string {
	lines := strings.Split(text, "\n")
	if line < 1 {
		line = 1
	}
	if line > len(lines) {
		line = len(lines)
	}
	return strings.Join(append(lines[:line-1], lines[line:]...), "\n")
}

// tabWidth is the fixed tab stop width used by the TAB to Space and
// Space to TAB conversions, matching the Notepad++ default. It becomes
// a real indentation setting when one exists.
const tabWidth = 4

// TabToSpace expands every tab into tabWidth spaces.
func TabToSpace(text string) string {
	return strings.ReplaceAll(text, "\t", strings.Repeat(" ", tabWidth))
}

// SpaceToTab converts leading indentation runs of tabWidth spaces into
// tabs, one tab per full run. Shorter remainders and interior spacing
// stay untouched.
func SpaceToTab(text string) string {
	lines := strings.Split(text, "\n")
	pad := strings.Repeat(" ", tabWidth)
	for i, line := range lines {
		n := 0
		for strings.HasPrefix(line[n:], pad) {
			n += tabWidth
		}
		lines[i] = strings.Repeat("\t", n/tabWidth) + line[n:]
	}
	return strings.Join(lines, "\n")
}

// DefaultSplitWidth is the column width the Split Lines menu action
// uses, matching the classic right-margin default. It should follow the
// edge-margin setting when one exists.
const DefaultSplitWidth = 80

// SplitLines breaks lines longer than maxWidth into shorter ones,
// preferring word boundaries: it cuts at the last space within the
// limit, hard-splitting when a line has no space there, and trims the
// leading space off each remainder. Non-positive widths leave the text
// unchanged.
func SplitLines(text string, maxWidth int) string {
	if maxWidth <= 0 {
		return text
	}
	lines := strings.Split(text, "\n")
	var sb strings.Builder
	for i, line := range lines {
		for len(line) > maxWidth {
			cutIndex := strings.LastIndex(line[:maxWidth], " ")
			if cutIndex == -1 {
				cutIndex = maxWidth
			}
			sb.WriteString(line[:cutIndex])
			sb.WriteString("\n")
			line = strings.TrimLeft(line[cutIndex:], " ")
		}
		sb.WriteString(line)
		if i < len(lines)-1 {
			sb.WriteString("\n")
		}
	}
	return sb.String()
}
