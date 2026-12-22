package editor

import "strings"

// LineColOffset converts a 1-based line/column pair to the byte offset
// the backend cursor uses. Lines and columns clamp into the buffer
// (past the last line lands at end of buffer; past line end lands at
// line end), and values below 1 clamp to the buffer origin. Columns
// count bytes from the line start so offsets stay aligned with the
// byte-indexed backend.
func LineColOffset(text string, line, col int) int {
	if line < 1 {
		line = 1
	}
	if col < 1 {
		col = 1
	}
	start := 0
	for l := 1; l < line; l++ {
		idx := strings.IndexByte(text[start:], '\n')
		if idx < 0 {
			return len(text)
		}
		start += idx + 1
	}
	end := len(text)
	if idx := strings.IndexByte(text[start:], '\n'); idx >= 0 {
		end = start + idx
	}
	if col-1 > end-start {
		col = end - start + 1
	}
	return start + col - 1
}

// OffsetLine reports the 1-based line containing the byte offset,
// the inverse of LineColOffset for caret-line callers such as the
// bookmark toggle. Offsets clamp into the buffer: negatives land on
// line 1 and past-the-end offsets land on the last line, so an empty
// buffer always reports line 1.
func OffsetLine(text string, offset int) int {
	if offset < 0 {
		offset = 0
	}
	if offset > len(text) {
		offset = len(text)
	}
	return strings.Count(text[:offset], "\n") + 1
}

// GotoLine moves the caret to the 1-based line/column backing the
// Notepad++ Ctrl+G "Go to Line" dialog, clamping into the buffer. It
// reports whether the caret moved: nil documents and nil backends
// report false and change nothing.
func (d *Document) GotoLine(line, col int) bool {
	if d == nil || d.Backend == nil {
		return false
	}
	d.Backend.SetCursorPos(LineColOffset(d.Backend.GetText(), line, col))
	return true
}

// SelectAll selects the whole backend buffer (Edit > Select All),
// spanning from the buffer origin to the end of the text in backend
// byte offsets. It reports whether a selection was made: nil
// documents and nil backends report false and change nothing. An
// empty buffer still reports a (degenerate) selection.
func (d *Document) SelectAll() bool {
	if d == nil || d.Backend == nil {
		return false
	}
	d.Backend.SetSelection(0, len(d.Backend.GetText()))
	return true
}

// DeleteSelection removes the selected range (backing Delete on a
// selection), collapsing the caret to the range start. Reversed
// selections normalize before deleting. It reports whether it ran:
// nil documents and nil backends report false and change nothing. An
// empty selection still reports true after collapsing the caret,
// changing no text.
func (d *Document) DeleteSelection() bool {
	if d == nil || d.Backend == nil {
		return false
	}
	start, end := d.Backend.GetSelection()
	if start > end {
		start, end = end, start
	}
	d.Backend.DeleteRange(start, end)
	d.Backend.SetCursorPos(start)
	return true
}

// SelectionSummary tallies the selected range (the status-bar selection
// readout in Notepad++), normalizing reversed selections the same way
// DeleteSelection does. A nil document or a nil backend reports the
// zero Summary; an empty selection reports zeros without error.
func (d *Document) SelectionSummary() Summary {
	if d == nil || d.Backend == nil {
		return Summary{}
	}
	start, end := d.Backend.GetSelection()
	if start > end {
		start, end = end, start
	}
	return Summarize(d.Backend.GetTextRange(start, end))
}
