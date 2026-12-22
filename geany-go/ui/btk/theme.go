package btk

import (
	"github.com/geany/geany-go/editor"
	"github.com/geany/geany-go/filetypes"
	"github.com/geany/geany-go/ui"
)

// Compile-time guarantee that Window satisfies the shared-theme contract
// the registry fans out through.
var _ ui.ThemeWindow = (*Window)(nil)

// SetThemeManager attaches the shared Style Configurator state to this
// window so the Qt4/CopperSpice surface edits the same table the Go backend
// and the other frontends read. A nil manager is ignored so call sites need
// no guards when no theme is active yet.
func (w *Window) SetThemeManager(m *editor.ThemeManager) {
	if w == nil || m == nil {
		return
	}
	w.theme = m
}

// ThemeManager returns the attached manager, lazily creating a Default one
// so configurator reads never hit a nil pointer before attach.
func (w *Window) ThemeManager() *editor.ThemeManager {
	if w == nil {
		return editor.NewThemeManager("Default")
	}
	if w.theme == nil {
		w.theme = editor.NewThemeManager("Default")
	}
	return w.theme
}

// EffectiveStyle resolves the style this window would render for a
// filetype and style key, honoring per-filetype overrides first.
func (w *Window) EffectiveStyle(filetype, key string) (editor.Style, bool) {
	if w == nil {
		return editor.Style{}, false
	}
	return w.ThemeManager().GetStyle(filetype, key)
}

// AddStyleConfiguratorMenu surfaces the Style Configurator on the given
// menu bar under a "Settings" menu bound to this window's shared
// ThemeManager. "Style Configurator..." marks the surface open (see
// IsConfiguratorOpen) until a native Qt4 dialog exists, and "Reset Theme
// to Defaults" clears all base styles and filetype overrides. It returns
// the created menu, or nil when there is no window, no bar, or the bar
// yields an unexpected menu type.
func (w *Window) AddStyleConfiguratorMenu(bar ui.MenuBar) *Menu {
	if w == nil || bar == nil {
		return nil
	}
	menu, ok := bar.AddMenu("Settings").(*Menu)
	if !ok {
		return nil
	}
	menu.AddItem("Style Configurator...", "", func() { w.openConfigurator() })
	menu.AddItem("Reset Theme to Defaults", "", func() { w.ThemeManager().ResetAll() })
	return menu
}

// openConfigurator opens the dialog model scoped to the active document's
// language and marks the surface open. It is a no-op on a nil window.
func (w *Window) openConfigurator() {
	if w == nil {
		return
	}
	w.configuratorDlg = w.OpenStyleConfigurator(w.activeFiletype())
	w.configuratorOpen = true
}

// activeFiletype detects the active document's language ID for scoping the
// configurator, or "" for the shared base table when nothing usable is open.
func (w *Window) activeFiletype() string {
	if w == nil {
		return ""
	}
	doc := w.GetActiveDocument()
	if doc == nil || doc.FileName == "" {
		return ""
	}
	ft := filetypes.NewManager().DetectType(doc.FileName)
	if ft == nil || ft.ID == "" || ft.ID == "none" {
		return ""
	}
	return ft.ID
}

// ConfiguratorDialog returns the dialog opened through the Settings menu,
// or nil when the menu item has never fired.
func (w *Window) ConfiguratorDialog() *StyleConfiguratorDialog {
	if w == nil {
		return nil
	}
	return w.configuratorDlg
}

// IsConfiguratorOpen reports whether the configurator surface was opened
// through the Settings menu.
func (w *Window) IsConfiguratorOpen() bool {
	return w != nil && w.configuratorOpen
}
