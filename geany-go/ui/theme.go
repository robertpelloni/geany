package ui

import (
	"github.com/geany/geany-go/editor"
)

// ThemeWindow is implemented by frontend windows that bind to a shared
// ThemeManager for the Style Configurator (bobgui, bobui, btk). The
// registry uses it to fan one theme out to every toolkit, so switching
// the active frontend never forks the visible style state.
type ThemeWindow interface {
	Window
	SetThemeManager(m *editor.ThemeManager)
	ThemeManager() *editor.ThemeManager
}

// ThemeManager returns the registry's shared theme, lazily creating a
// Default one so configurator reads never hit a nil pointer.
func (r *Registry) ThemeManager() *editor.ThemeManager {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.theme == nil {
		r.theme = editor.NewThemeManager("Default")
	}
	return r.theme
}

// SetThemeManager replaces the shared theme and pushes it to every
// registered theme-aware frontend. A nil manager is ignored. Frontends
// whose windows do not implement ThemeWindow, or report no window, are
// skipped without error.
func (r *Registry) SetThemeManager(m *editor.ThemeManager) {
	if m == nil {
		return
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	r.theme = m
	for _, app := range r.frontends {
		r.pushThemeLocked(app)
	}
}

// pushThemeLocked hands the shared theme to one frontend's window when the
// window is theme-aware. The caller must hold at least the read lock; it
// never calls back into the registry, so holding the write lock is safe.
func (r *Registry) pushThemeLocked(app Application) {
	if app == nil || r.theme == nil {
		return
	}
	win := app.MainWindow()
	if win == nil {
		return
	}
	if tw, ok := win.(ThemeWindow); ok {
		tw.SetThemeManager(r.theme)
	}
}
