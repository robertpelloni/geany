package ui

import (
	"github.com/geany/geany-go/search"
)

// MaxFindHistory bounds the remembered Find/Replace pattern history so
// the dialog dropdown stays short and memory stays flat.
const MaxFindHistory = 20

// FindDialog holds the Find/Replace dialog state backing Search > Find
// and Search > Replace: the current pattern, the replacement text,
// the match flags, the Find in Files root directory, and the Find in
// Files extension filter. SubmitPattern records each committed pattern
// at the head of a deduplicated, capped history for the dialog's
// dropdown; stepping (Find Next) never touches history on its own.
// The directory and filter are plain fields the native folder picker
// fills; the engine only reads the filter. Like the rest of the ui
// package, it assumes single-goroutine UI-thread use and carries no
// locking.
type FindDialog struct {
	Pattern     string
	Replacement string
	Flags       search.SearchFlags
	// Directory is the Find in Files search root; empty means no
	// search runs. Extensions limits hits to those file suffixes
	// (e.g. ".go"); nil or empty means every file.
	Directory  string
	Extensions []string
	history    []string
}

// SubmitPattern commits p as the current pattern, moving any existing
// entry to the head and trimming past MaxFindHistory. Empty patterns
// update the field but enter no history, since there is nothing to
// re-run from the dropdown.
func (d *FindDialog) SubmitPattern(p string) {
	if d == nil {
		return
	}
	d.Pattern = p
	if p == "" {
		return
	}
	kept := make([]string, 0, len(d.history)+1)
	for _, h := range d.history {
		if h != p {
			kept = append(kept, h)
		}
	}
	d.history = append([]string{p}, kept...)
	if len(d.history) > MaxFindHistory {
		d.history = d.history[:MaxFindHistory]
	}
}

// History returns a copy of the committed patterns, most recent first,
// so callers cannot mutate the dialog state through the slice.
func (d *FindDialog) History() []string {
	if d == nil {
		return nil
	}
	out := make([]string, len(d.history))
	copy(out, d.history)
	return out
}

// ClearHistory empties the remembered patterns, e.g. for a dialog
// "Clear History" control. The current Pattern field is untouched.
func (d *FindDialog) ClearHistory() {
	if d == nil {
		return
	}
	d.history = nil
}
