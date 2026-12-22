package bobgui

import (
	"testing"

	"github.com/geany/geany-go/editor"
)

func TestStyleConfiguratorDialog(t *testing.T) {
	var nilWin *Window
	if nilWin.OpenStyleConfigurator("go") != nil {
		t.Fatalf("nil window should yield no dialog")
	}
	var nilDlg *StyleConfiguratorDialog
	if nilDlg.IsOpen() || nilDlg.Filetype() != "" || nilDlg.Rows() != nil {
		t.Fatalf("nil dialog should read closed, untyped, and rowless")
	}
	if nilDlg.SetRow("keyword", editor.Style{Fore: "#fff"}, true) {
		t.Fatalf("nil dialog should reject writes")
	}
	nilDlg.ResetFiletype() // must not panic
	nilDlg.Close()         // must not panic
}

func TestStyleConfiguratorDialogRoundtrip(t *testing.T) {
	w := NewWindow()
	shared := editor.NewThemeManager("Shared")
	shared.SetStyle("keyword", editor.Style{Fore: "#0000ff"})
	w.SetThemeManager(shared)

	dlg := w.OpenStyleConfigurator("go")
	if dlg == nil || !dlg.IsOpen() || dlg.Filetype() != "go" {
		t.Fatalf("dialog should open for go, got %+v", dlg)
	}
	rows := dlg.Rows()
	if len(rows) != 1 || rows[0].Key != "keyword" || rows[0].Overridden {
		t.Fatalf("base row should list unbadged, got %+v", rows)
	}
	// Base edit: visible everywhere, no override badge.
	if !dlg.SetRow("keyword", editor.Style{Fore: "#00ff00"}, false) {
		t.Fatalf("base edit should apply")
	}
	if got, _ := w.EffectiveStyle("python", "keyword"); got.Fore != "#00ff00" {
		t.Fatalf("base edit should leak to all filetypes, got %+v", got)
	}
	// Override edit: wins for go only, badge on.
	if !dlg.SetRow("keyword", editor.Style{Fore: "#ff0000", Bold: true}, true) {
		t.Fatalf("override edit should apply")
	}
	rows = dlg.Rows()
	if len(rows) != 1 || !rows[0].Overridden || rows[0].Style.Fore != "#ff0000" {
		t.Fatalf("override row should badge and win, got %+v", rows)
	}
	if got, _ := w.EffectiveStyle("python", "keyword"); got.Fore != "#00ff00" {
		t.Fatalf("override must not leak to python, got %+v", got)
	}
	// Empty keys are rejected, never stored.
	if dlg.SetRow("", editor.Style{Fore: "#fff"}, true) {
		t.Fatalf("empty key should be rejected")
	}
	// A filetype-less dialog edits the shared base table.
	baseDlg := w.OpenStyleConfigurator("")
	if !baseDlg.SetRow("comment", editor.Style{Fore: "#111111"}, true) {
		t.Fatalf("baseless override flag should fall back to base")
	}
	if got, ok := w.EffectiveStyle("", "comment"); !ok || got.Fore != "#111111" {
		t.Fatalf("base fallback write failed, got %+v,%v", got, ok)
	}
	// Reset reveals the base row again.
	dlg.ResetFiletype()
	if got, _ := w.EffectiveStyle("go", "keyword"); got.Fore != "#00ff00" {
		t.Fatalf("reset should reveal base, got %+v", got)
	}
	dlg.Close()
	if dlg.IsOpen() {
		t.Fatalf("dialog should read closed after Close")
	}
}

func TestStyleConfiguratorRenderRows(t *testing.T) {
	var nilDlg *StyleConfiguratorDialog
	if nilDlg.RenderRows() != nil {
		t.Fatalf("nil dialog should render nothing")
	}
	w := NewWindow()
	shared := editor.NewThemeManager("Shared")
	shared.SetStyle("b-key", editor.Style{Fore: "#222222"})
	shared.SetStyle("a-key", editor.Style{Fore: "#111111", Back: "#ffffff", Bold: true, Italic: true, FontSize: 14})
	shared.SetFiletypeStyle("go", "b-key", editor.Style{Fore: "#ff0000"})
	w.SetThemeManager(shared)

	rendered := w.OpenStyleConfigurator("go").RenderRows()
	if len(rendered) != 2 || rendered[0].Key != "a-key" || rendered[1].Key != "b-key" {
		t.Fatalf("render order should follow sorted rows, got %+v", rendered)
	}
	a := rendered[0]
	if a.Fore != "#111111" || a.Back != "#ffffff" || !a.Bold || !a.Italic {
		t.Fatalf("render should carry style verbatim, got %+v", a)
	}
	if a.SizeLabel != "14pt" || a.Badge != "" {
		t.Fatalf("sized base row should label 14pt with blank badge, got %+v", a)
	}
	b := rendered[1]
	if b.Fore != "#ff0000" || b.SizeLabel != "default" || b.Badge != "override" {
		t.Fatalf("override row should win with default size and badge, got %+v", b)
	}
}

func TestStyleListWidgetNilSafe(t *testing.T) {
	var nilWin *Window
	if nilWin.NewStyleListWidget() != nil {
		t.Fatalf("nil window should yield no widget")
	}
	var nilList *StyleListWidget
	if nilList.Refresh("go") != 0 || nilList.Count() != 0 || nilList.Rows() != nil {
		t.Fatalf("nil widget should read empty")
	}
	if nilList.Select(0) {
		t.Fatalf("nil widget should reject selection")
	}
	if _, ok := nilList.Selected(); ok {
		t.Fatalf("nil widget should report no selection")
	}
	nilList.ClearSelection() // must not panic
	var zero StyleListWidget
	if zero.Refresh("go") != 0 || zero.Count() != 0 {
		t.Fatalf("zero widget has no window and must read empty")
	}
}

func TestStyleListWidgetRoundtrip(t *testing.T) {
	w := NewWindow()
	list := w.NewStyleListWidget()
	if list == nil {
		t.Fatal("expected a list widget")
	}
	if n := list.Refresh("go"); n != 0 {
		t.Fatalf("empty theme should render no rows, got %d", n)
	}
	if _, ok := list.Selected(); ok {
		t.Fatalf("fresh widget should report no selection")
	}
	shared := editor.NewThemeManager("Shared")
	shared.SetStyle("b-key", editor.Style{Fore: "#222222"})
	w.SetThemeManager(shared)
	if n := list.Refresh("go"); n != 1 {
		t.Fatalf("expected 1 row, got %d", n)
	}
	if !list.Select(0) {
		t.Fatalf("valid index should select")
	}
	if sel, ok := list.Selected(); !ok || sel.Key != "b-key" {
		t.Fatalf("selected row wrong, got %+v,%v", sel, ok)
	}
	if list.Select(5) || list.Select(-1) {
		t.Fatalf("out-of-range select should fail")
	}
	if sel, _ := list.Selected(); sel.Key != "b-key" {
		t.Fatalf("failed select must leave selection unchanged, got %q", sel.Key)
	}
	// Snapshot copies must not leak widget state.
	rows := list.Rows()
	rows[0].Key = "mutated"
	if sel, _ := list.Selected(); sel.Key != "b-key" {
		t.Fatalf("Rows leaked internal storage, got %q", sel.Key)
	}
	// Selection follows the key across a reorder.
	shared.SetStyle("a-key", editor.Style{Fore: "#111111"})
	if n := list.Refresh("go"); n != 2 {
		t.Fatalf("expected 2 rows, got %d", n)
	}
	if sel, ok := list.Selected(); !ok || sel.Key != "b-key" {
		t.Fatalf("selection should follow b-key, got %+v,%v", sel, ok)
	}
	// Selection clears when its key vanishes.
	shared.SetFiletypeStyle("go", "m-only", editor.Style{Fore: "#ff0000"})
	if n := list.Refresh("go"); n != 3 {
		t.Fatalf("expected 3 rows, got %d", n)
	}
	if !list.Select(2) {
		t.Fatalf("override-only row should select")
	}
	if n := list.Refresh("python"); n != 2 {
		t.Fatalf("python should render 2 rows, got %d", n)
	}
	if _, ok := list.Selected(); ok {
		t.Fatalf("vanished key should clear selection")
	}
	list.ClearSelection()
	if _, ok := list.Selected(); ok {
		t.Fatalf("ClearSelection should drop selection")
	}
}

func TestDialogNewListWidget(t *testing.T) {
	var nilDlg *StyleConfiguratorDialog
	if nilDlg.NewListWidget() != nil {
		t.Fatalf("nil dialog should yield no widget")
	}
	w := NewWindow()
	if got := w.OpenStyleConfigurator("go").NewListWidget(); got == nil || got.Count() != 0 {
		t.Fatalf("empty theme should bind zero rows, got %+v", got)
	}
	shared := editor.NewThemeManager("Shared")
	shared.SetStyle("keyword", editor.Style{Fore: "#0000ff"})
	shared.SetFiletypeStyle("go", "keyword", editor.Style{Fore: "#ff0000"})
	w.SetThemeManager(shared)

	bound := w.OpenStyleConfigurator("go").NewListWidget()
	if bound == nil || bound.Count() != 1 {
		t.Fatalf("expected 1 bound row, got %+v", bound)
	}
	rows := bound.Rows()
	if rows[0].Key != "keyword" || rows[0].Fore != "#ff0000" || rows[0].Badge != "override" {
		t.Fatalf("bound widget should carry the override row, got %+v", rows[0])
	}
	if !bound.Select(0) {
		t.Fatalf("bound row should select")
	}
	// Full chain: menu opens the dialog, the dialog binds the widget.
	menu := w.AddStyleConfiguratorMenu(w.CreateMenuBar())
	if !menu.Invoke("Style Configurator...") {
		t.Fatalf("configurator item should invoke")
	}
	chained := w.ConfiguratorDialog().NewListWidget()
	if chained == nil || chained.Count() != 1 {
		t.Fatalf("menu-opened dialog should bind base rows, got %+v", chained)
	}
	lead := chained.Rows()[0]
	if lead.Key != "keyword" || lead.Fore != "#0000ff" || lead.Badge != "" {
		t.Fatalf("base-table bind should carry the base row unbadged, got %+v", lead)
	}
}
