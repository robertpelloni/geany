package btk

import (
	"fmt"

	"github.com/geany/geany-go/editor"
)

// StyleRow is one editable configurator row: the resolved style for a key
// plus whether the key carries an explicit override for the dialog's
// filetype. Native Qt4/CopperSpice widgets bind to these rows.
type StyleRow struct {
	Key        string
	Style      editor.Style
	Overridden bool
}

// StyleConfiguratorDialog is the testable state model behind the native
// Style Configurator dialog: it is opened for one filetype, lists the
// effective rows, edits base rows or filetype overrides, and resets the
// filetype. All edits hit the window's shared ThemeManager directly, so
// every frontend renders the same state.
type StyleConfiguratorDialog struct {
	window   *Window
	filetype string
	open     bool
}

// OpenStyleConfigurator opens the dialog model for filetype ("" edits the
// base table). It returns nil for a nil window.
func (w *Window) OpenStyleConfigurator(filetype string) *StyleConfiguratorDialog {
	if w == nil {
		return nil
	}
	w.ThemeManager() // ensure the shared manager exists before editing
	return &StyleConfiguratorDialog{window: w, filetype: filetype, open: true}
}

// IsOpen reports whether the dialog is currently open.
func (d *StyleConfiguratorDialog) IsOpen() bool {
	return d != nil && d.open
}

// Close marks the dialog closed. It is a no-op on a nil dialog.
func (d *StyleConfiguratorDialog) Close() {
	if d != nil {
		d.open = false
	}
}

// Filetype returns the filetype this dialog edits ("" means base table).
func (d *StyleConfiguratorDialog) Filetype() string {
	if d == nil {
		return ""
	}
	return d.filetype
}

// Rows returns the effective rows visible for the dialog's filetype in
// ascending key order. It returns nil for a nil dialog.
func (d *StyleConfiguratorDialog) Rows() []StyleRow {
	if d == nil || d.window == nil {
		return nil
	}
	m := d.window.ThemeManager()
	keys := m.ListEffectiveStyles(d.filetype)
	rows := make([]StyleRow, 0, len(keys))
	for _, k := range keys {
		st, ok := m.GetStyle(d.filetype, k)
		if !ok {
			continue
		}
		rows = append(rows, StyleRow{Key: k, Style: st, Overridden: m.IsFiletypeOverride(d.filetype, k)})
	}
	return rows
}

// SetRow writes one style row: a filetype override when asOverride is set
// and the dialog has a filetype, otherwise the shared base row. Empty keys
// are rejected. It reports whether the write happened.
func (d *StyleConfiguratorDialog) SetRow(key string, style editor.Style, asOverride bool) bool {
	if d == nil || d.window == nil || key == "" {
		return false
	}
	m := d.window.ThemeManager()
	if asOverride && d.filetype != "" {
		m.SetFiletypeStyle(d.filetype, key, style)
		return true
	}
	m.SetStyle(key, style)
	return true
}

// ResetFiletype drops every override for the dialog's filetype, revealing
// the base table. It is a no-op on a nil dialog.
func (d *StyleConfiguratorDialog) ResetFiletype() {
	if d == nil || d.window == nil {
		return
	}
	d.window.ThemeManager().ResetFiletype(d.filetype)
}

// RenderedRow is the display-ready projection of one StyleRow that native
// Qt4/CopperSpice list widgets bind to 1:1: resolved colors, emphasis
// flags, a human size label, and the override badge text.
type RenderedRow struct {
	Key       string
	Fore      string
	Back      string
	Bold      bool
	Italic    bool
	SizeLabel string
	Badge     string
}

// NewListWidget creates a list widget bound to this dialog: it snapshots
// the dialog's filetype rows immediately, so native views render without
// a separate refresh call. It returns nil on a nil dialog or a dialog
// with no window.
func (d *StyleConfiguratorDialog) NewListWidget() *StyleListWidget {
	if d == nil || d.window == nil {
		return nil
	}
	l := d.window.NewStyleListWidget()
	l.Refresh(d.filetype)
	return l
}

// StyleListWidget is the Go-side model of the native configurator list
// widget: it snapshots RenderRows for one filetype and tracks the user's
// selected row, following the selection by key across refreshes. Native
// Qt4/CopperSpice list widgets refresh from Snapshot and report clicks via Select.
type StyleListWidget struct {
	window   *Window
	rows     []RenderedRow
	selected int
}

// NewStyleListWidget creates the list model for a window, with no
// selection. It returns nil for a nil window.
func (w *Window) NewStyleListWidget() *StyleListWidget {
	if w == nil {
		return nil
	}
	return &StyleListWidget{window: w, selected: -1}
}

// Refresh re-snapshots the rendered rows for filetype and returns the row
// count. A surviving selected key keeps its selection at its new position;
// otherwise the selection clears. It is a no-op returning 0 on nil models.
func (l *StyleListWidget) Refresh(filetype string) int {
	if l == nil || l.window == nil {
		return 0
	}
	prev := ""
	if l.selected >= 0 && l.selected < len(l.rows) {
		prev = l.rows[l.selected].Key
	}
	l.rows = l.window.OpenStyleConfigurator(filetype).RenderRows()
	l.selected = -1
	for i, r := range l.rows {
		if r.Key == prev && prev != "" {
			l.selected = i
			break
		}
	}
	return len(l.rows)
}

// Count reports the snapshotted row count.
func (l *StyleListWidget) Count() int {
	if l == nil {
		return 0
	}
	return len(l.rows)
}

// Rows returns a copy of the snapshotted rows so callers cannot mutate
// widget state through the slice.
func (l *StyleListWidget) Rows() []RenderedRow {
	if l == nil {
		return nil
	}
	out := make([]RenderedRow, len(l.rows))
	copy(out, l.rows)
	return out
}

// Select chooses the row at idx and reports true. Out-of-range indexes
// leave the selection unchanged and report false.
func (l *StyleListWidget) Select(idx int) bool {
	if l == nil || idx < 0 || idx >= len(l.rows) {
		return false
	}
	l.selected = idx
	return true
}

// ClearSelection drops any selection.
func (l *StyleListWidget) ClearSelection() {
	if l != nil {
		l.selected = -1
	}
}

// Selected returns the selected row, or false when nothing is selected.
func (l *StyleListWidget) Selected() (RenderedRow, bool) {
	if l == nil || l.selected < 0 || l.selected >= len(l.rows) {
		return RenderedRow{}, false
	}
	return l.rows[l.selected], true
}

// RenderRows projects the dialog's rows into display order for native
// widget binding. FontSize <= 0 renders as "default"; overridden rows
// carry the "override" badge, base rows a blank badge. It returns nil for
// a nil dialog.
func (d *StyleConfiguratorDialog) RenderRows() []RenderedRow {
	rows := d.Rows()
	if rows == nil {
		return nil
	}
	out := make([]RenderedRow, 0, len(rows))
	for _, r := range rows {
		size := "default"
		if r.Style.FontSize > 0 {
			size = fmt.Sprintf("%dpt", r.Style.FontSize)
		}
		badge := ""
		if r.Overridden {
			badge = "override"
		}
		out = append(out, RenderedRow{
			Key:       r.Key,
			Fore:      r.Style.Fore,
			Back:      r.Style.Back,
			Bold:      r.Style.Bold,
			Italic:    r.Style.Italic,
			SizeLabel: size,
			Badge:     badge,
		})
	}
	return out
}
