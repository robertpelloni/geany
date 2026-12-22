package ui

import (
	"testing"

	"github.com/geany/geany-go/keybindings"
)

// mockKeybindingsWindow is a keybindings-aware Window double: it embeds
// MockWindow for the base surface and records the attached Manager by
// identity.
type mockKeybindingsWindow struct {
	*MockWindow
	manager *keybindings.Manager
}

func (m *mockKeybindingsWindow) SetKeybindings(kb *keybindings.Manager) {
	if kb == nil {
		return
	}
	m.manager = kb
}

func (m *mockKeybindingsWindow) Keybindings() *keybindings.Manager {
	if m.manager == nil {
		m.manager = keybindings.NewManager()
	}
	return m.manager
}

// mockKeybindingsApp exposes a fixed keybindings-aware window to the registry.
type mockKeybindingsApp struct {
	win Window
}

func (m *mockKeybindingsApp) Init(args []string) error { return nil }
func (m *mockKeybindingsApp) Run() int                 { return 0 }
func (m *mockKeybindingsApp) Quit()                    {}
func (m *mockKeybindingsApp) MainWindow() Window       { return m.win }

func TestRegistryKeybindingsLazyDefault(t *testing.T) {
	reg := NewRegistry()
	first := reg.Keybindings()
	if first == nil {
		t.Fatal("lazy manager must default")
	}
	if second := reg.Keybindings(); second != first {
		t.Fatal("Keybindings should be stable")
	}
}

func TestRegistrySetKeybindingsNilIgnored(t *testing.T) {
	reg := NewRegistry()
	reg.SetKeybindings(nil) // must not clear or panic
	if reg.Keybindings() == nil {
		t.Fatal("nil set should be ignored")
	}
}

func TestRegistryKeybindingsPropagation(t *testing.T) {
	reg := NewRegistry()
	aware := &mockKeybindingsWindow{MockWindow: &MockWindow{}}
	plain := &mockPlainApp{win: &MockWindow{}}
	reg.Register(FrontendBobGUI, &mockKeybindingsApp{win: aware})
	reg.Register(FrontendBTK, plain)
	reg.Register(FrontendBobUI, &mockNilWindowApp{})
	custom := keybindings.NewManager()
	reg.SetKeybindings(custom)
	if aware.Keybindings() != custom {
		t.Fatal("aware window must receive the shared table")
	}
	// Late joiners receive the current table on registration.
	late := &mockKeybindingsWindow{MockWindow: &MockWindow{}}
	reg.Register("late-frontend", &mockKeybindingsApp{win: late})
	if late.Keybindings() != custom {
		t.Fatal("late joiners must receive the shared table")
	}
	// Plain and windowless frontends are skipped without error; the
	// registry keeps serving the shared table.
	if reg.Keybindings() != custom {
		t.Fatal("registry must keep the shared table")
	}
}
