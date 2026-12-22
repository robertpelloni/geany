package bobgui

import (
	"testing"

	"github.com/geany/geany-go/ui"
)

func TestWindowDashboardBinding(t *testing.T) {
	w := NewWindow()
	// Lazy default: usable before any attach, and valid.
	if w.Dashboard() == nil {
		t.Fatal("lazy dashboard is nil")
	}
	if err := w.Dashboard().Validate(); err != nil {
		t.Fatalf("lazy dashboard invalid: %v", err)
	}
	if !w.DashboardFindInFiles() {
		t.Fatal("lazy dashboard should surface Find in Files")
	}
	// Nil attach is ignored; the lazy default stays.
	w.SetDashboard(nil)
	if w.Dashboard() == nil || !w.DashboardFindInFiles() {
		t.Fatal("nil attach should keep the lazy dashboard")
	}
	// Identity: the exact attached surface is returned.
	custom := ui.DefaultDashboard()
	w.SetDashboard(custom)
	if w.Dashboard() != custom {
		t.Fatal("Dashboard should return the attached surface")
	}
	// Nil window and nil attach stay safe.
	var nilWindow *Window
	if nilWindow.Dashboard() == nil {
		t.Fatal("nil window should get a default dashboard")
	}
	if nilWindow.DashboardFindInFiles() {
		t.Fatal("nil window has no Tools section to surface")
	}
	nilWindow.SetDashboard(custom) // must not panic
}
