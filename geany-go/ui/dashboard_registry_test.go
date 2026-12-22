package ui

import "testing"

// mockDashboardWindow is a dashboard-aware Window double: it embeds
// MockWindow for the base surface and records the attached Dashboard
// by identity.
type mockDashboardWindow struct {
	*MockWindow
	dashboard *Dashboard
}

func (m *mockDashboardWindow) SetDashboard(d *Dashboard) {
	if d == nil {
		return
	}
	m.dashboard = d
}

func (m *mockDashboardWindow) Dashboard() *Dashboard {
	if m.dashboard == nil {
		m.dashboard = DefaultDashboard()
	}
	return m.dashboard
}

// mockDashboardApp exposes a fixed dashboard-aware window to the registry.
type mockDashboardApp struct {
	win Window
}

func (m *mockDashboardApp) Init(args []string) error { return nil }
func (m *mockDashboardApp) Run() int                 { return 0 }
func (m *mockDashboardApp) Quit()                    {}
func (m *mockDashboardApp) MainWindow() Window       { return m.win }

// mockNilWindowApp exposes no window to the registry.
type mockNilWindowApp struct{}

func (m *mockNilWindowApp) Init(args []string) error { return nil }
func (m *mockNilWindowApp) Run() int                 { return 0 }
func (m *mockNilWindowApp) Quit()                    {}
func (m *mockNilWindowApp) MainWindow() Window       { return nil }

func TestRegistryDashboardLazyDefault(t *testing.T) {
	reg := NewRegistry()
	first := reg.Dashboard()
	if first == nil {
		t.Fatal("lazy dashboard must default")
	}
	if err := first.Validate(); err != nil {
		t.Fatalf("lazy dashboard must validate: %v", err)
	}
	if second := reg.Dashboard(); second != first {
		t.Fatal("Dashboard should be stable")
	}
}

func TestRegistrySetDashboardNilIgnored(t *testing.T) {
	reg := NewRegistry()
	reg.SetDashboard(nil) // must not clear or panic
	if reg.Dashboard() == nil {
		t.Fatal("nil set should be ignored")
	}
}

func TestRegistryDashboardPropagation(t *testing.T) {
	reg := NewRegistry()
	aware := &mockDashboardWindow{MockWindow: &MockWindow{}}
	plain := &mockPlainApp{win: &MockWindow{}}
	reg.Register(FrontendBobGUI, &mockDashboardApp{win: aware})
	reg.Register(FrontendBTK, plain)
	reg.Register(FrontendBobUI, &mockNilWindowApp{})
	custom := DefaultDashboard()
	reg.SetDashboard(custom)
	if aware.Dashboard() != custom {
		t.Fatal("dashboard-aware window must receive the shared surface")
	}
	// Late joiners receive the current surface on registration.
	late := &mockDashboardWindow{MockWindow: &MockWindow{}}
	reg.Register("late-frontend", &mockDashboardApp{win: late})
	if late.Dashboard() != custom {
		t.Fatal("late joiners must receive the shared surface")
	}
	// Plain and windowless frontends are skipped without error; the
	// registry keeps serving the shared surface.
	if reg.Dashboard() != custom {
		t.Fatal("registry must keep the shared surface")
	}
}
