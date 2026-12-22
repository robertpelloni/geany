package ui

import (
	"sync"

	"github.com/geany/geany-go/editor"
)

// CompareView is the Go-side state backend for the side-by-side Compare
// view (Notepad++ Compare plugin parity). Native frontends render from
// this state: the last diff edit script verbatim from editor.DiffLines,
// whether the compare pane is open, and a cursor over the changed-only
// rows for Next/Previous Difference navigation. Same-row runs render
// aligned on both sides; Del rows render left-only and Add rows
// right-only — the native layer owns that layout, this type only holds
// the script it renders from.
type CompareView struct {
	mu      sync.RWMutex
	rows    []editor.DiffLine
	cursor  int // index into the changed-only subset; -1 when none
	visible bool
}

// NewCompareView returns a closed view with no script and no cursor.
func NewCompareView() *CompareView {
	return &CompareView{cursor: -1}
}

// Show stores a copy of rows, opens the pane, and parks the cursor on
// the first change (-1 when the buffers are identical). A nil script
// opens an empty identical view rather than failing, so callers never
// branch on empty diffs. Mutating rows after the call never disturbs
// the stored script.
func (v *CompareView) Show(rows []editor.DiffLine) {
	if v == nil {
		return
	}
	v.mu.Lock()
	defer v.mu.Unlock()
	v.rows = append([]editor.DiffLine(nil), rows...)
	v.visible = true
	v.cursor = firstChanged(v.rows)
}

// Hide closes the pane and drops the stored script (cursor back to -1).
// Reopening requires a fresh Show; there is nothing stale to render.
// A nil view reports nothing and changes nothing.
func (v *CompareView) Hide() {
	if v == nil {
		return
	}
	v.mu.Lock()
	defer v.mu.Unlock()
	v.rows = nil
	v.cursor = -1
	v.visible = false
}

// IsVisible reports whether the compare pane is open. A nil view
// probes false.
func (v *CompareView) IsVisible() bool {
	if v == nil {
		return false
	}
	v.mu.RLock()
	defer v.mu.RUnlock()
	return v.visible
}

// Rows returns a copy of the stored script. A nil view or an empty
// script reports nil; mutating the return never disturbs the view.
func (v *CompareView) Rows() []editor.DiffLine {
	if v == nil {
		return nil
	}
	v.mu.RLock()
	defer v.mu.RUnlock()
	return append([]editor.DiffLine(nil), v.rows...)
}

// Changed returns only the added and deleted rows the cursor walks.
// A nil view reports nil.
func (v *CompareView) Changed() []editor.DiffLine {
	if v == nil {
		return nil
	}
	v.mu.RLock()
	defer v.mu.RUnlock()
	return editor.DiffChanged(v.rows)
}

// IsClean reports whether the stored script holds no differences. An
// empty script and a nil view both report clean: there is nothing to
// navigate.
func (v *CompareView) IsClean() bool {
	if v == nil {
		return true
	}
	v.mu.RLock()
	defer v.mu.RUnlock()
	return editor.DiffClean(v.rows)
}

// Current returns the changed row under the cursor. It reports false
// when the view is nil, the script is identical, or no row is parked.
func (v *CompareView) Current() (editor.DiffLine, bool) {
	if v == nil {
		return editor.DiffLine{}, false
	}
	v.mu.RLock()
	defer v.mu.RUnlock()
	changed := editor.DiffChanged(v.rows)
	if v.cursor < 0 || v.cursor >= len(changed) {
		return editor.DiffLine{}, false
	}
	return changed[v.cursor], true
}

// Next advances the cursor to the following change. It reports whether
// a step ran: a nil view, an identical script, and the last change all
// report false with the cursor parked where it was.
func (v *CompareView) Next() bool {
	if v == nil {
		return false
	}
	v.mu.Lock()
	defer v.mu.Unlock()
	changed := editor.DiffChanged(v.rows)
	if v.cursor < 0 || v.cursor+1 >= len(changed) {
		return false
	}
	v.cursor++
	return true
}

// Previous steps the cursor back to the preceding change. It reports
// whether a step ran: a nil view, an identical script, and the first
// change all report false with the cursor parked where it was.
func (v *CompareView) Previous() bool {
	if v == nil {
		return false
	}
	v.mu.Lock()
	defer v.mu.Unlock()
	if v.cursor <= 0 {
		return false
	}
	changed := editor.DiffChanged(v.rows)
	if v.cursor >= len(changed) {
		return false
	}
	v.cursor--
	return true
}

// firstChanged returns the cursor a fresh Show should park on: 0 when
// the script holds any difference (the first change is always
// changed-subset index 0), -1 when every row is Same.
func firstChanged(rows []editor.DiffLine) int {
	for _, r := range rows {
		if r.Op != editor.DiffSame {
			return 0
		}
	}
	return -1
}
