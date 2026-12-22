package textfx

import "strings"

// DuplicateLine duplicates the 1-based line in text, inserting the copy
// immediately after the original. Lines clamp into the buffer: below 1
// becomes line 1 and past the last line becomes the last line, so an
// empty buffer duplicates its single empty line.
func DuplicateLine(text string, line int) string {
	lines := strings.Split(text, "\n")
	if line < 1 {
		line = 1
	}
	if line > len(lines) {
		line = len(lines)
	}
	dup := make([]string, 0, len(lines)+1)
	dup = append(dup, lines[:line]...)
	dup = append(dup, lines[line-1])
	dup = append(dup, lines[line:]...)
	return strings.Join(dup, "\n")
}

// JoinLines joins 1-based lines start through end with a single space,
// collapsing the range into one line. The range clamps into the buffer
// and normalizes when start exceeds end. It reports whether lines were
// joined: ranges covering fewer than two buffer lines report false and
// leave the text unchanged.
func JoinLines(text string, start, end int) (string, bool) {
	lines := strings.Split(text, "\n")
	if start > end {
		start, end = end, start
	}
	if start < 1 {
		start = 1
	}
	if end > len(lines) {
		end = len(lines)
	}
	if end-start < 1 {
		return text, false
	}
	joined := strings.Join(lines[start-1:end], " ")
	out := make([]string, 0, len(lines)-(end-start))
	out = append(out, lines[:start-1]...)
	out = append(out, joined)
	out = append(out, lines[end:]...)
	return strings.Join(out, "\n"), true
}

// MoveLineUp swaps the 1-based line with the line above it. Lines clamp
// into the buffer; the first line and degenerate single-line buffers
// report false and leave the text unchanged.
func MoveLineUp(text string, line int) (string, bool) {
	lines := strings.Split(text, "\n")
	if line < 1 {
		line = 1
	}
	if line > len(lines) {
		line = len(lines)
	}
	if line < 2 {
		return text, false
	}
	lines[line-1], lines[line-2] = lines[line-2], lines[line-1]
	return strings.Join(lines, "\n"), true
}

// MoveLineDown swaps the 1-based line with the line below it. Lines
// clamp into the buffer; the last line and degenerate single-line
// buffers report false and leave the text unchanged.
func MoveLineDown(text string, line int) (string, bool) {
	lines := strings.Split(text, "\n")
	if line < 1 {
		line = 1
	}
	if line > len(lines) {
		line = len(lines)
	}
	if line >= len(lines) {
		return text, false
	}
	lines[line-1], lines[line] = lines[line], lines[line-1]
	return strings.Join(lines, "\n"), true
}

// CommentLines prefixes every non-blank line with the filetype comment
// prefix plus one space (Notepad++ Comment). Blank lines pass through
// so commenting never injects trailing whitespace, and already
// commented lines stack another level (uncomment strips one level at
// a time). Matching is line-start only: indented code is commented at
// column 0, keeping the round-trip with UncommentLines exact. An empty
// prefix leaves the text unchanged.
func CommentLines(text, prefix string) string {
	if prefix == "" {
		return text
	}
	lines := strings.Split(text, "\n")
	for i, line := range lines {
		if strings.TrimSpace(line) != "" {
			lines[i] = prefix + " " + line
		}
	}
	return strings.Join(lines, "\n")
}

// UncommentLines strips one line-start comment prefix per line
// (Notepad++ Uncomment), plus the single space CommentLines adds when
// present. Lines without the prefix pass through untouched. An empty
// prefix leaves the text unchanged.
func UncommentLines(text, prefix string) string {
	if prefix == "" {
		return text
	}
	lines := strings.Split(text, "\n")
	for i, line := range lines {
		if strings.HasPrefix(line, prefix) {
			line = line[len(prefix):]
			line = strings.TrimPrefix(line, " ")
			lines[i] = line
		}
	}
	return strings.Join(lines, "\n")
}
