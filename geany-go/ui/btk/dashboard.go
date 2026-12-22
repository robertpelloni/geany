package btk

import (
	"github.com/geany/geany-go/ui"
)

// Compile-time guarantee that Window satisfies the shared-dashboard
// contract the registry fans out through.
var _ ui.DashboardWindow = (*Window)(nil)

// SetDashboard attaches the single unified dashboard surface to this
// window so the CopperSpice frontend reads the same sections, ordering,
// and enablement the Go backend publishes. A nil dashboard is ignored so
// call sites need no guards when no dashboard is active yet.
func (w *Window) SetDashboard(d *ui.Dashboard) {
	if w == nil || d == nil {
		return
	}
	w.dashboard = d
}

// Dashboard returns the attached surface, lazily building the default
// one so reads never hit a nil pointer before attach.
func (w *Window) Dashboard() *ui.Dashboard {
	if w == nil {
		return ui.DefaultDashboard()
	}
	if w.dashboard == nil {
		w.dashboard = ui.DefaultDashboard()
	}
	return w.dashboard
}

// DashboardFindInFiles reports whether the Tools section surfaces the
// Find in Files control on this window.
func (w *Window) DashboardFindInFiles() bool {
	if w == nil {
		return false
	}
	_, ok := w.Dashboard().FindItem("find-in-files")
	return ok
}
