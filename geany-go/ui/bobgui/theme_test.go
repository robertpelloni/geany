package bobgui

import (
	"testing"

	"github.com/geany/geany-go/editor"
)

func TestWindowThemeBinding(t *testing.T) {
	w := NewWindow()
	if got := w.ThemeManager().ThemeName(); got != "Default" {
		t.Fatalf("lazy theme should default, got %q", got)
	}
	w.SetThemeManager(nil) // ignored: keeps lazy default
	if got := w.ThemeManager().ThemeName(); got != "Default" {
		t.Fatalf("nil attach should be ignored, got %q", got)
	}
	shared := editor.NewThemeManager("Shared")
	shared.SetStyle("keyword", editor.Style{Fore: "#0000ff"})
	shared.SetFiletypeStyle("go", "keyword", editor.Style{Fore: "#ff0000", Bold: true})
	w.SetThemeManager(shared)
	if w.ThemeManager() != shared {
		t.Fatalf("attach should keep manager identity")
	}
	got, ok := w.EffectiveStyle("go", "keyword")
	if !ok || got.Fore != "#ff0000" || !got.Bold {
		t.Fatalf("override should win, got %+v,%v", got, ok)
	}
	got, ok = w.EffectiveStyle("python", "keyword")
	if !ok || got.Fore != "#0000ff" {
		t.Fatalf("base fallback failed, got %+v,%v", got, ok)
	}
	if _, ok := w.EffectiveStyle("go", "missing"); ok {
		t.Fatalf("missing key should report false")
	}
	var nilWin *Window
	nilWin.SetThemeManager(shared) // must not panic
	if _, ok := nilWin.EffectiveStyle("go", "keyword"); ok {
		t.Fatalf("nil window carries no state, should report false")
	}
	if m := nilWin.ThemeManager(); m == nil || m.ThemeName() != "Default" {
		t.Fatalf("nil window ThemeManager should return a Default, got %v", m)
	}
}

func TestWindowStyleConfiguratorMenu(t *testing.T) {
	w := NewWindow()
	if w.IsConfiguratorOpen() {
		t.Fatalf("configurator should start closed")
	}
	if w.AddStyleConfiguratorMenu(nil) != nil {
		t.Fatalf("nil bar should yield no menu")
	}
	var nilWin *Window
	if nilWin.AddStyleConfiguratorMenu(w.CreateMenuBar()) != nil {
		t.Fatalf("nil window should yield no menu")
	}
	if nilWin.IsConfiguratorOpen() {
		t.Fatalf("nil window configurator should read closed")
	}
	if nilWin.ConfiguratorDialog() != nil {
		t.Fatalf("nil window should report no dialog")
	}
	if w.ConfiguratorDialog() != nil {
		t.Fatalf("dialog should be absent before the menu fires")
	}
	menu := w.AddStyleConfiguratorMenu(w.CreateMenuBar())
	if menu == nil {
		t.Fatal("expected a Settings menu")
	}
	items := menu.Items()
	if len(items) != 2 || items[0].Title != "Style Configurator..." || items[1].Title != "Reset Theme to Defaults" {
		t.Fatalf("unexpected Settings items, got %+v", items)
	}
	// Dirty the theme, then reset through the real menu item.
	w.ThemeManager().SetStyle("keyword", editor.Style{Fore: "#0000ff"})
	w.ThemeManager().SetFiletypeStyle("go", "keyword", editor.Style{Fore: "#ff0000"})
	if !menu.Invoke("Reset Theme to Defaults") {
		t.Fatalf("reset item should invoke")
	}
	if _, ok := w.EffectiveStyle("go", "keyword"); ok {
		t.Fatalf("menu reset should clear base styles and overrides")
	}
	if !menu.Invoke("Style Configurator...") {
		t.Fatalf("configurator item should invoke")
	}
	if !w.IsConfiguratorOpen() {
		t.Fatalf("configurator item should open the surface")
	}
	dlg := w.ConfiguratorDialog()
	if dlg == nil || !dlg.IsOpen() || dlg.Filetype() != "" {
		t.Fatalf("menu should open a live base-table dialog, got %+v", dlg)
	}
	if menu.Invoke("Nonexistent") {
		t.Fatalf("unknown item should report false")
	}
}

func TestConfiguratorActiveFiletype(t *testing.T) {
	// Go document open: dialog scopes to go.
	w := NewWindow()
	w.AddDocument(&editor.Document{ID: 1, BaseName: "main.go", FileName: "/tmp/main.go"})
	menu := w.AddStyleConfiguratorMenu(w.CreateMenuBar())
	if !menu.Invoke("Style Configurator...") {
		t.Fatalf("configurator item should invoke")
	}
	if dlg := w.ConfiguratorDialog(); dlg == nil || dlg.Filetype() != "go" {
		t.Fatalf("go document should scope the dialog to go, got %+v", dlg)
	}
	// Untitled buffer: base table.
	plain := NewWindow()
	plain.AddDocument(&editor.Document{ID: 2, BaseName: "untitled"})
	plainMenu := plain.AddStyleConfiguratorMenu(plain.CreateMenuBar())
	plainMenu.Invoke("Style Configurator...")
	if dlg := plain.ConfiguratorDialog(); dlg == nil || dlg.Filetype() != "" {
		t.Fatalf("untitled buffer should open the base table, got %+v", dlg)
	}
	// Unknown extension: base table.
	odd := NewWindow()
	odd.AddDocument(&editor.Document{ID: 3, BaseName: "notes.xyz", FileName: "/tmp/notes.xyz"})
	oddMenu := odd.AddStyleConfiguratorMenu(odd.CreateMenuBar())
	oddMenu.Invoke("Style Configurator...")
	if dlg := odd.ConfiguratorDialog(); dlg == nil || dlg.Filetype() != "" {
		t.Fatalf("unknown extension should open the base table, got %+v", dlg)
	}
}
