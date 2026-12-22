package ui

import (
	"testing"

	"github.com/geany/geany-go/editor"
)

// mockThemeWindow is a theme-aware Window double: it embeds MockWindow for
// the base surface and records the attached ThemeManager by identity.
type mockThemeWindow struct {
	*MockWindow
	theme *editor.ThemeManager
}

func (m *mockThemeWindow) SetThemeManager(t *editor.ThemeManager) {
	if t == nil {
		return
	}
	m.theme = t
}

func (m *mockThemeWindow) ThemeManager() *editor.ThemeManager {
	if m.theme == nil {
		m.theme = editor.NewThemeManager("Default")
	}
	return m.theme
}

// mockThemeApp exposes a fixed window to the registry.
type mockThemeApp struct {
	win Window
}

func (m *mockThemeApp) Init(args []string) error { return nil }
func (m *mockThemeApp) Run() int                 { return 0 }
func (m *mockThemeApp) Quit()                    {}
func (m *mockThemeApp) MainWindow() Window       { return m.win }

// mockPlainApp exposes a window that is not theme-aware.
type mockPlainApp struct {
	win *MockWindow
}

func (m *mockPlainApp) Init(args []string) error { return nil }
func (m *mockPlainApp) Run() int                 { return 0 }
func (m *mockPlainApp) Quit()                    {}
func (m *mockPlainApp) MainWindow() Window       { return m.win }

func TestRegistryThemeLazyDefault(t *testing.T) {
	reg := NewRegistry()
	first := reg.ThemeManager()
	if first == nil || first.ThemeName() != "Default" {
		t.Fatalf("lazy theme should default, got %+v", first)
	}
	if second := reg.ThemeManager(); second != first {
		t.Fatalf("ThemeManager should be stable, got %p vs %p", second, first)
	}
}

func TestRegistrySetThemeManagerNilIgnored(t *testing.T) {
	reg := NewRegistry()
	reg.SetThemeManager(nil) // must not clear or panic
	if got := reg.ThemeManager().ThemeName(); got != "Default" {
		t.Fatalf("nil set should be ignored, got %q", got)
	}
}

func TestRegistryThemePropagation(t *testing.T) {
	reg := NewRegistry()
	themed := &mockThemeWindow{MockWindow: &MockWindow{}}
	reg.Register(FrontendBobGUI, &mockThemeApp{win: themed})
	reg.Register(FrontendBobUI, &mockPlainApp{win: &MockWindow{}})
	reg.Register(FrontendBTK, &mockApp{name: "nil-window"}) // MainWindow is nil

	shared := editor.NewThemeManager("Shared")
	reg.SetThemeManager(shared)
	if reg.ThemeManager() != shared {
		t.Fatalf("registry should keep the shared manager")
	}
	if themed.ThemeManager() != shared {
		t.Fatalf("theme-aware window should receive the shared manager")
	}
}

func TestRegistryRegisterAfterSet(t *testing.T) {
	reg := NewRegistry()
	shared := editor.NewThemeManager("Shared")
	reg.SetThemeManager(shared)

	late := &mockThemeWindow{MockWindow: &MockWindow{}}
	reg.Register(FrontendBobGUI, &mockThemeApp{win: late})
	if late.ThemeManager() != shared {
		t.Fatalf("late-registered window should join the shared theme")
	}
}
