package btk

import (
	"fmt"
	"os"

	"github.com/geany/geany-go/config"
	"github.com/geany/geany-go/keybindings"
	"github.com/geany/geany-go/ui"
)

// Compile-time guarantee that Window satisfies the shared-shortcuts
// contract the registry fans out through.
var _ ui.KeybindingsWindow = (*Window)(nil)

// SetKeybindings attaches the shared Shortcut Mapper state to this
// window so the CopperSpice surface reads the same shortcuts the Go
// backend and the other frontends publish. A nil manager is ignored so
// call sites need no guards when no mapper is active yet.
func (w *Window) SetKeybindings(m *keybindings.Manager) {
	if w == nil || m == nil {
		return
	}
	w.keybindings = m
}

// Keybindings returns the attached manager, lazily building one from
// the shipped defaults so shortcut reads never hit a nil pointer
// before attach.
func (w *Window) Keybindings() *keybindings.Manager {
	if w == nil {
		return keybindings.NewManager()
	}
	if w.keybindings == nil {
		w.keybindings = keybindings.NewManager()
	}
	return w.keybindings
}

// KeybindingConflicts surfaces the attached manager's conflicts for the
// mapper UI to warn about before the user loses a binding.
func (w *Window) KeybindingConflicts() map[string][]string {
	if w == nil {
		return map[string][]string{}
	}
	return w.Keybindings().Conflicts()
}

// AddShortcutMapperMenu surfaces the Shortcut Mapper on the given menu
// bar under a "Settings" menu bound to this window's shared manager.
// "Shortcut Mapper..." marks the surface open (see
// IsShortcutMapperOpen) until a native CopperSpice dialog exists, and
// "Reset All Shortcuts" restores the shipped combinations. It returns
// the created menu, or nil when there is no window, no bar, or the bar
// yields an unexpected menu type.
func (w *Window) AddShortcutMapperMenu(bar ui.MenuBar) *Menu {
	if w == nil || bar == nil {
		return nil
	}
	menu, ok := bar.AddMenu("Settings").(*Menu)
	if !ok {
		return nil
	}
	menu.AddItem("Shortcut Mapper...", "", func() { w.shortcutMapperOpen = true })
	menu.AddItem("Reset All Shortcuts", "", func() { w.Keybindings().ResetAll() })
	return menu
}

// IsShortcutMapperOpen reports whether the mapper surface was opened
// through the Settings menu.
func (w *Window) IsShortcutMapperOpen() bool {
	return w != nil && w.shortcutMapperOpen
}

// InvokeShortcut runs the first actionable menu item whose recorded
// shortcut matches the pressed keys after normalization, reporting
// whether one ran. It is the model-level half of native shortcut
// dispatch: the toolkit forwards the key press, the menu resolves it
// to the recorded action. Items without shortcuts never match, and a
// nil menu or an empty press matches nothing.
func (m *Menu) InvokeShortcut(pressed string) bool {
	if m == nil {
		return false
	}
	want := keybindings.NormalizeShortcut(pressed)
	if want == "" {
		return false
	}
	for _, it := range m.items {
		if it.Action == nil || it.Separator || it.Shortcut == "" {
			continue
		}
		if keybindings.NormalizeShortcut(it.Shortcut) == want {
			it.Action()
			return true
		}
	}
	return false
}

// SaveKeybindings persists the window's shortcuts to path in the
// [shortcuts] config format. A nil window is an error; otherwise the
// error (if any) comes from writing the file.
func (w *Window) SaveKeybindings(path string) error {
	if w == nil {
		return fmt.Errorf("btk: cannot save shortcuts with a nil window")
	}
	cfg := config.NewManager()
	w.Keybindings().SaveToConfig(cfg)
	return cfg.Save(path)
}

// LoadKeybindings replaces the window's shortcuts with the [shortcuts]
// section stored at path. Unknown stored keys are ignored and missing
// keys keep their current shortcuts; a missing file is an error, so
// startup callers that tolerate first-run absence should ignore
// not-exist errors and keep the shipped defaults.
func (w *Window) LoadKeybindings(path string) error {
	if w == nil {
		return fmt.Errorf("btk: cannot load shortcuts with a nil window")
	}
	cfg := config.NewManager()
	if err := cfg.Load(path); err != nil {
		return err
	}
	w.Keybindings().LoadFromConfig(cfg)
	return nil
}

// InitKeybindings is the startup hook that loads the window's shortcuts
// before the event loop starts: a missing file on first run keeps the
// shipped defaults silently, while any other load failure is reported
// so a corrupt config never passes unnoticed.
func (w *Window) InitKeybindings(path string) error {
	if w == nil {
		return fmt.Errorf("btk: cannot init shortcuts with a nil window")
	}
	if err := w.LoadKeybindings(path); err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	return nil
}
