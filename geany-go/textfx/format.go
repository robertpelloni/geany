package textfx

import (
	"encoding/base64"
	"strings"
	"time"
)

// TrimTrailingWhitespace removes trailing whitespace from every line in the text.
func TrimTrailingWhitespace(text string) string {
	lines := strings.Split(text, "\n")
	for i, line := range lines {
		lines[i] = strings.TrimRight(line, " \t\r")
	}
	return strings.Join(lines, "\n")
}

// TrimLeadingWhitespace removes leading whitespace from every line in the text.
func TrimLeadingWhitespace(text string) string {
	lines := strings.Split(text, "\n")
	for i, line := range lines {
		lines[i] = strings.TrimLeft(line, " \t\r")
	}
	return strings.Join(lines, "\n")
}

// RemoveDuplicateLines removes consecutive duplicate lines.
func RemoveDuplicateLines(text string) string {
	lines := strings.Split(text, "\n")
	if len(lines) == 0 {
		return text
	}

	var result []string
	result = append(result, lines[0])

	for i := 1; i < len(lines); i++ {
		if lines[i] != lines[i-1] {
			result = append(result, lines[i])
		}
	}

	return strings.Join(result, "\n")
}

// RemoveBlankLines strips lines that are entirely empty or consist only of whitespace characters.
func RemoveBlankLines(text string) string {
	lines := strings.Split(text, "\n")
	var result []string

	for _, line := range lines {
		if strings.TrimSpace(line) != "" {
			result = append(result, line)
		}
	}

	return strings.Join(result, "\n")
}

// EncodeBase64 encodes the input string into standard base64 format.
func EncodeBase64(text string) string {
	return base64.StdEncoding.EncodeToString([]byte(text))
}

// DecodeBase64 decodes a standard base64 string into plain text.
func DecodeBase64(text string) (string, error) {
	bytes, err := base64.StdEncoding.DecodeString(strings.TrimSpace(text))
	if err != nil {
		return "", err
	}
	return string(bytes), nil
}

// indentUnit is the fixed single-level indent (one tab, matching the
// Notepad++ default). It becomes a real indentation setting when one
// exists — same note as tabWidth in sort.go.
const indentUnit = "\t"

// IndentLines prepends one indent level to every line, empty lines
// included, so indent/outdent round-trips exactly.
func IndentLines(text string) string {
	lines := strings.Split(text, "\n")
	for i, line := range lines {
		lines[i] = indentUnit + line
	}
	return strings.Join(lines, "\n")
}

// OutdentLines removes one indent level from every line: a leading tab,
// else up to tabWidth leading spaces (so space-indented buffers outdent
// too). Lines with no leading whitespace pass through untouched.
func OutdentLines(text string) string {
	lines := strings.Split(text, "\n")
	for i, line := range lines {
		if strings.HasPrefix(line, "\t") {
			lines[i] = line[1:]
			continue
		}
		n := 0
		for n < tabWidth && n < len(line) && line[n] == ' ' {
			n++
		}
		lines[i] = line[n:]
	}
	return strings.Join(lines, "\n")
}

// DateTimeStamp formats a timestamp for the Edit > Date Time insertion:
// a sortable fixed-width "YYYY-MM-DD HH:MM:SS" stamp with exactly one
// space, so word counts stay deterministic around insertions.
func DateTimeStamp(now time.Time) string {
	return now.Format("2006-01-02 15:04:05")
}
