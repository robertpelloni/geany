package editor

import (
	"strings"
	"unicode/utf8"
)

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

// DeleteForwardChar removes the selected range or, with an empty
// selection, the single character at the caret (the Del key),
// collapsing the caret to the deletion point. Reversed selections
// normalize before deleting, and a \r\n pair at the caret deletes
// as one unit. The delete unit is a full rune — never a bare byte —
// so multibyte characters cannot corrupt into half-runes (an
// undecodable byte still deletes as one byte). It reports whether
// it ran: nil documents and nil backends report false and change
// nothing. An empty selection at end of buffer parks the caret and
// still reports true, mirroring DeleteSelection's collapse-and-report
// contract.
func (d *Document) DeleteForwardChar() bool {
	if d == nil || d.Backend == nil {
		return false
	}
	start, end := d.Backend.GetSelection()
	if start > end {
		start, end = end, start
	}
	if start == end {
		text := d.Backend.GetText()
		if start < 0 {
			start = 0
		}
		if start >= len(text) {
			d.Backend.SetCursorPos(len(text))
			return true
		}
		end = start + 1
		if text[start] == '\r' && start+1 < len(text) && text[start+1] == '\n' {
			end = start + 2
		} else if _, size := utf8.DecodeRuneInString(text[start:]); size > 1 {
			end = start + size
		}
	}
	d.Backend.DeleteRange(start, end)
	d.Backend.SetCursorPos(start)
	return true
}

// BeginSelect records the caret as the selection anchor (Edit > Begin
// Select, the first half of Notepad++'s Begin/End Select). It reports
// whether an anchor was armed: nil documents and nil backends report
// false and change nothing. Arming overwrites any previous anchor;
// the anchor persists across caret moves until BeginSelect runs again.
func (d *Document) BeginSelect() bool {
	if d == nil || d.Backend == nil {
		return false
	}
	d.SelectAnchor = d.Backend.GetCursorPos()
	d.HasSelectAnchor = true
	return true
}

// EndSelect selects from the recorded anchor to the caret (Edit > End
// Select), completing the Begin/End Select pair. Direction rides on the
// stored order (anchor first, caret second) so reversed ranges stay
// visible as such. It reports whether a selection was made: nil
// documents, nil backends, and a missing anchor (no BeginSelect yet)
// report false and change nothing. The anchor stays armed, so moving
// the caret and ending again re-extends from the same anchor.
func (d *Document) EndSelect() bool {
	if d == nil || d.Backend == nil || !d.HasSelectAnchor {
		return false
	}
	d.Backend.SetSelection(d.SelectAnchor, d.Backend.GetCursorPos())
	return true
}

// bracePairs maps each bracket byte to its match; matching counts
// nesting of the same pair only, so mixed brackets never confuse the
// depth. Brackets are ASCII, so byte indexing stays aligned with the
// byte-indexed backend even around multibyte text.
var bracePairs = map[byte]byte{
	'(': ')', ')': '(',
	'[': ']', ']': '[',
	'{': '}', '}': '{',
}

// isBraceOpener reports whether b opens a bracket pair.
func isBraceOpener(b byte) bool {
	return b == '(' || b == '[' || b == '{'
}

// MatchBrace finds the bracket matching the one at the caret (Notepad++
// Search > Go to Matching Brace, Ctrl+B). Offsets are backend byte
// offsets sitting between characters, so the byte at offset wins and
// the byte before it is the fallback; anything else (or an unmatched
// bracket) reports false. Openers scan forward and closers scan
// backward with same-pair depth, so nested brackets resolve to the
// true partner. A miss reports (-1, false); callers ignore the position
// on a miss.
func MatchBrace(text string, offset int) (int, bool) {
	pick := -1
	if offset >= 0 && offset < len(text) {
		pick = offset
	} else if offset > 0 && offset-1 < len(text) {
		pick = offset - 1
	}
	if pick < 0 {
		return -1, false
	}
	match, ok := bracePairs[text[pick]]
	if !ok {
		return -1, false
	}
	if isBraceOpener(text[pick]) {
		depth := 0
		for i := pick; i < len(text); i++ {
			if text[i] == text[pick] {
				depth++
			} else if text[i] == match {
				depth--
				if depth == 0 {
					return i, true
				}
			}
		}
		return -1, false
	}
	depth := 0
	for i := pick; i >= 0; i-- {
		if text[i] == text[pick] {
			depth++
		} else if text[i] == match {
			depth--
			if depth == 0 {
				return i, true
			}
		}
	}
	return -1, false
}

// GotoMatchingBrace moves the caret to the bracket matching the one at
// the caret through MatchBrace. It reports whether the caret moved:
// nil documents, nil backends, and carets beside no (or an unmatched)
// bracket report false and change nothing.
func (d *Document) GotoMatchingBrace() bool {
	if d == nil || d.Backend == nil {
		return false
	}
	match, ok := MatchBrace(d.Backend.GetText(), d.Backend.GetCursorPos())
	if !ok {
		return false
	}
	d.Backend.SetCursorPos(match)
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
