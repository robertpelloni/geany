package ui

import (
	"github.com/geany/geany-go/keybindings"
)

// KeybindingsWindow is implemented by frontend windows that bind to the
// shared Shortcut Mapper state (bobgui, bobui, btk). The registry uses
// it to fan one shortcut table out to every toolkit, so switching the
// active frontend never forks which keys trigger which command.
type KeybindingsWindow interface {
	Window
	SetKeybindings(m *keybindings.Manager)
	Keybindings() *keybindings.Manager
}

// Keybindings returns the registry's shared shortcut table, lazily
// building one from the shipped defaults so reads never hit a nil
// pointer.
func (r *Registry) Keybindings() *keybindings.Manager {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.keybindings == nil {
		r.keybindings = keybindings.NewManager()
	}
	return r.keybindings
}

// SetKeybindings replaces the shared shortcut table and pushes it to
// every registered keybindings-aware frontend. A nil manager is
// ignored. Frontends whose windows do not implement KeybindingsWindow,
// or report no window, are skipped without error.
func (r *Registry) SetKeybindings(m *keybindings.Manager) {
	if m == nil {
		return
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	r.keybindings = m
	for _, app := range r.frontends {
		r.pushKeybindingsLocked(app)
	}
}

// pushKeybindingsLocked hands the shared shortcut table to one
// frontend's window when the window is keybindings-aware. The caller
// must hold at least the read lock; it never calls back into the
// registry, so holding the write lock is safe.
func (r *Registry) pushKeybindingsLocked(app Application) {
	if app == nil || r.keybindings == nil {
		return
	}
	win := app.MainWindow()
	if win == nil {
		return
	}
	if kw, ok := win.(KeybindingsWindow); ok {
		kw.SetKeybindings(r.keybindings)
	}
}
