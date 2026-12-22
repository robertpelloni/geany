package bobgui

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/geany/geany-go/keybindings"
)

func TestWindowKeybindingsBinding(t *testing.T) {
	w := NewWindow()
	// Lazy default: conflict-free shipped shortcuts.
	if w.Keybindings() == nil {
		t.Fatal("lazy manager is nil")
	}
	if conflicts := w.KeybindingConflicts(); len(conflicts) != 0 {
		t.Fatalf("lazy manager must be conflict-free: %v", conflicts)
	}
	// Nil attach is ignored; the lazy default stays.
	w.SetKeybindings(nil)
	if w.Keybindings() == nil || len(w.KeybindingConflicts()) != 0 {
		t.Fatal("nil attach should keep the lazy manager")
	}
	// Identity: the exact attached manager is returned.
	custom := keybindings.NewManager()
	w.SetKeybindings(custom)
	if w.Keybindings() != custom {
		t.Fatal("Keybindings should return the attached manager")
	}
	// Conflicts surface through the window for the mapper UI.
	if err := custom.SetShortcut("save-copy-as", "ctrl+s"); err != nil {
		t.Fatal(err)
	}
	conflicts := w.KeybindingConflicts()
	if len(conflicts) != 1 || len(conflicts["CTRL+S"]) != 2 {
		t.Fatalf("conflicts must surface: %v", conflicts)
	}
	// Nil window and nil attach stay safe.
	var nilWindow *Window
	if nilWindow.Keybindings() == nil {
		t.Fatal("nil window should get a default manager")
	}
	if len(nilWindow.KeybindingConflicts()) != 0 {
		t.Fatal("nil window has no bindings to conflict")
	}
	nilWindow.SetKeybindings(custom) // must not panic
}

func TestWindowShortcutMapperMenu(t *testing.T) {
	w := NewWindow()
	menu := w.AddShortcutMapperMenu(&MenuBar{})
	if menu == nil {
		t.Fatal("menu must be created")
	}
	if got := len(menu.Items()); got != 2 {
		t.Fatalf("items = %d, want mapper + reset", got)
	}
	if w.IsShortcutMapperOpen() {
		t.Fatal("mapper must start closed")
	}
	if !menu.Invoke("Shortcut Mapper...") || !w.IsShortcutMapperOpen() {
		t.Fatal("mapper item must open the surface")
	}
	// Reset item restores shipped combinations through the window.
	custom := keybindings.NewManager()
	if err := custom.SetShortcut("save", ""); err != nil {
		t.Fatal(err)
	}
	w.SetKeybindings(custom)
	if !menu.Invoke("Reset All Shortcuts") {
		t.Fatal("reset item must run")
	}
	if got, _ := w.Keybindings().Shortcut("save"); got != "CTRL+S" {
		t.Fatalf("reset item must restore defaults: %q", got)
	}
	// Nil window and nil bar yield no menu.
	var nilWindow *Window
	if nilWindow.AddShortcutMapperMenu(&MenuBar{}) != nil {
		t.Fatal("nil window must yield no menu")
	}
	if w.AddShortcutMapperMenu(nil) != nil {
		t.Fatal("nil bar must yield no menu")
	}
}

func TestWindowKeybindingsPersistence(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "geany.conf")
	w := NewWindow()
	if err := w.Keybindings().SetShortcut("goto-line", ""); err != nil {
		t.Fatal(err)
	}
	if err := w.SaveKeybindings(path); err != nil {
		t.Fatal(err)
	}
	// A fresh window loads the stored table, unbind included.
	other := NewWindow()
	if err := other.LoadKeybindings(path); err != nil {
		t.Fatal(err)
	}
	if got, _ := other.Keybindings().Shortcut("goto-line"); got != "" {
		t.Fatalf("unbound shortcut must survive the file: %q", got)
	}
	if got, _ := other.Keybindings().Shortcut("save"); got != "CTRL+S" {
		t.Fatalf("shipped shortcut must survive the file: %q", got)
	}
	// Missing files error; nil windows error on both paths.
	if err := other.LoadKeybindings(filepath.Join(root, "missing.conf")); err == nil {
		t.Fatal("missing file must error")
	}
	var nilWindow *Window
	if err := nilWindow.SaveKeybindings(path); err == nil {
		t.Fatal("nil window save must error")
	}
	if err := nilWindow.LoadKeybindings(path); err == nil {
		t.Fatal("nil window load must error")
	}
}

func TestMenuInvokeShortcut(t *testing.T) {
	w := NewWindow()
	menu := w.AddFileMenu(&MenuBar{})
	// Equivalent spellings resolve to the recorded shortcut.
	if !menu.InvokeShortcut("ctrl+s") {
		t.Fatal("lowercase press must dispatch")
	}
	if !menu.InvokeShortcut("CTRL+S") {
		t.Fatal("uppercase press must dispatch")
	}
	// Unknown keys, empty presses, and shortcut-less menus match nothing.
	if menu.InvokeShortcut("alt+f4") {
		t.Fatal("unknown press must miss")
	}
	if menu.InvokeShortcut("") || menu.InvokeShortcut("   ") {
		t.Fatal("empty press must miss")
	}
	plain := w.AddEOLConversionMenu(&MenuBar{})
	if plain.InvokeShortcut("ctrl+x") {
		t.Fatal("shortcut-less items must never match")
	}
	var nilMenu *Menu
	if nilMenu.InvokeShortcut("ctrl+s") {
		t.Fatal("nil menu must miss")
	}
	// End to end: the dispatched Save writes the open file.
	root := t.TempDir()
	p := filepath.Join(root, "dispatch.txt")
	os.WriteFile(p, []byte("v1"), 0o644)
	backend := &textBackend{}
	if _, err := w.OpenDecodedFile(1, p, backend); err != nil {
		t.Fatal(err)
	}
	backend.text = "v2"
	if !menu.InvokeShortcut("ctrl+s") {
		t.Fatal("dispatched save must run")
	}
	disk, _ := os.ReadFile(p)
	if string(disk) != "v2" {
		t.Fatalf("dispatched save must write the file: %q", disk)
	}
	// End to end: the dispatched Close drops the open doc and tracks it.
	q := filepath.Join(root, "close.txt")
	os.WriteFile(q, []byte("Q"), 0o644)
	if _, err := w.OpenDecodedFile(2, q, &textBackend{}); err != nil {
		t.Fatal(err)
	}
	if !menu.InvokeShortcut("ctrl+w") {
		t.Fatal("dispatched close must run")
	}
	if got := w.GetActiveDocument(); got == nil || got.FileName != q {
		t.Fatalf("dispatched close must advance to the next doc: %+v", got)
	}
	if head, ok := w.RecentFiles().MostRecent(); !ok || head != p {
		t.Fatalf("dispatched close must track the closed path: %q, %v", head, ok)
	}
}

func TestWindowInitKeybindings(t *testing.T) {
	root := t.TempDir()
	// First run with no config file keeps shipped defaults silently.
	w := NewWindow()
	if err := w.InitKeybindings(filepath.Join(root, "missing.conf")); err != nil {
		t.Fatalf("missing file must init silently: %v", err)
	}
	if got, _ := w.Keybindings().Shortcut("save"); got != "CTRL+S" {
		t.Fatalf("defaults must survive first run: %q", got)
	}
	// A stored rebind applies through the startup hook.
	path := filepath.Join(root, "geany.conf")
	if err := w.Keybindings().SetShortcut("save", ""); err != nil {
		t.Fatal(err)
	}
	if err := w.SaveKeybindings(path); err != nil {
		t.Fatal(err)
	}
	other := NewWindow()
	if err := other.InitKeybindings(path); err != nil {
		t.Fatal(err)
	}
	if got, _ := other.Keybindings().Shortcut("save"); got != "" {
		t.Fatalf("stored unbind must apply at startup: %q", got)
	}
	// Unreadable paths surface instead of passing silently.
	if err := other.InitKeybindings(root); err == nil {
		t.Fatal("directory config must error")
	}
	var nilWindow *Window
	if err := nilWindow.InitKeybindings(path); err == nil {
		t.Fatal("nil window init must error")
	}
}
