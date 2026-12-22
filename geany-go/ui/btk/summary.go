package btk

import (
	"fmt"

	"github.com/geany/geany-go/editor"
)

// SetSummary stores the active document's word/character counts on the
// status bar so the CopperSpice surface reflects the editor Summary
// backend. It is nil-safe so refresh paths need no guards before a bar
// exists.
func (sb *StatusBar) SetSummary(s editor.Summary) {
	if sb == nil {
		return
	}
	sb.mu.Lock()
	defer sb.mu.Unlock()
	sb.words = s.Words
	sb.chars = s.Chars
}

// SummaryText renders the stored counts beside the position readout. It
// leaves GetText untouched so existing position/encoding/filetype
// assertions keep passing.
func (sb *StatusBar) SummaryText() string {
	if sb == nil {
		return "Words 0, Chars 0"
	}
	sb.mu.RLock()
	defer sb.mu.RUnlock()
	return fmt.Sprintf("Words %d, Chars %d", sb.words, sb.chars)
}

// RefreshSummary recomputes the active document's Summary into the
// window's status bar. With no open document the bar resets to zeros;
// documents without backend text summarize to zeros through the
// backend's nil guards.
func (w *Window) RefreshSummary() {
	if w == nil || w.statusBar == nil {
		return
	}
	var s editor.Summary
	if doc := w.GetActiveDocument(); doc != nil {
		s = doc.Summary()
	}
	w.statusBar.SetSummary(s)
}

// SetSelection stores the active document's selected word/character
// counts on the status bar so the CopperSpice surface shows what the
// selection readout action tallies. It is nil-safe like SetSummary.
func (sb *StatusBar) SetSelection(s editor.Summary) {
	if sb == nil {
		return
	}
	sb.mu.Lock()
	defer sb.mu.Unlock()
	sb.selWords = s.Words
	sb.selChars = s.Chars
}

// SelectionText renders the stored selection counts. Empty selections
// read zeros so the bar never shows a stale span after it collapses.
func (sb *StatusBar) SelectionText() string {
	if sb == nil {
		return "Sel 0 words, 0 chars"
	}
	sb.mu.RLock()
	defer sb.mu.RUnlock()
	return fmt.Sprintf("Sel %d words, %d chars", sb.selWords, sb.selChars)
}

// RefreshSelection recomputes the active document's selected counts into
// the window's status bar. With no selection the bar resets to zeros.
func (w *Window) RefreshSelection() {
	if w == nil || w.statusBar == nil {
		return
	}
	w.statusBar.SetSelection(w.SelectionSummaryActiveDocument())
}

// RefreshPosition recomputes the caret's 1-based line/column into the
// window's status bar. With no open document or no backend the readout
// resets to the origin, matching a fresh bar. Call sites keep the three
// readouts together: every RefreshSummary/RefreshSelection site also
// refreshes the position, so the bar never shows a pre-move caret.
func (w *Window) RefreshPosition() {
	if w == nil || w.statusBar == nil {
		return
	}
	line, col := 1, 1
	if doc := w.GetActiveDocument(); doc != nil && doc.Backend != nil {
		text := doc.Backend.GetText()
		offset := doc.Backend.GetCursorPos()
		line = editor.OffsetLine(text, offset)
		col = offset - editor.LineColOffset(text, line, 1) + 1
		if col < 1 {
			col = 1
		}
	}
	w.statusBar.SetPosition(line, col)
}
