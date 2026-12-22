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

// DashboardHexView reports whether the Tools section surfaces the
// Hex View control on this window (Notepad++ Hex-Editor parity).
func (w *Window) DashboardHexView() bool {
	if w == nil {
		return false
	}
	_, ok := w.Dashboard().FindItem("hex-view")
	return ok
}

// ApplyDashboardConfig connects Go backend config metrics to the
// window's dashboard (TODO Phase-2 Dashboard wiring): it reads the
// `[dashboard]` section through getter and withholds disabled controls,
// returning how many items were withheld. A nil window or nil getter
// reports 0 and changes nothing.
func (w *Window) ApplyDashboardConfig(getter ui.ConfigGetter) int {
	if w == nil || getter == nil {
		return 0
	}
	return w.Dashboard().ApplyConfigMetrics(getter)
}

// DashboardSettingsPanel returns the Settings section rows backing the
// native Geany settings panel (TODO Phase-2 settings panel via the
// Dashboard UI): the config-metrics and reset-theme controls with their
// live enabled state. The snapshot is a copy, so the native layer can
// render and mutate it freely; a nil window reports nil.
func (w *Window) DashboardSettingsPanel() []ui.DashboardItem {
	if w == nil {
		return nil
	}
	for _, sec := range w.Dashboard().OrderedSections() {
		if sec.ID == "settings" {
			return append([]ui.DashboardItem(nil), sec.Items...)
		}
	}
	return nil
}
