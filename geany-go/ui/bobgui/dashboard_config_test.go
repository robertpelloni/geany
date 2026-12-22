package bobgui

import (
	"testing"
)

type mapGetter map[string]string

func (m mapGetter) GetString(section, key, fallback string) string {
	if section != "dashboard" {
		return fallback
	}
	if v, ok := m[key]; ok {
		return v
	}
	return fallback
}

func TestDashboardHexViewAndConfig(t *testing.T) {
	var nilWindow *Window
	if nilWindow.DashboardHexView() {
		t.Fatal("nil window must not surface hex view")
	}
	if nilWindow.ApplyDashboardConfig(mapGetter{}) != 0 {
		t.Fatal("nil window must withhold nothing")
	}
	w := NewWindow()
	if !w.DashboardHexView() {
		t.Fatal("lazy dashboard should surface hex view")
	}
	if w.ApplyDashboardConfig(nil) != 0 {
		t.Fatal("nil getter must withhold nothing")
	}
	// Withholding keeps the always-shown surface present but disabled
	// with a re-enable reason, matching the dashboard Validate proof.
	if got := w.ApplyDashboardConfig(mapGetter{"hex-view": "disabled"}); got != 1 {
		t.Fatalf("disabling hex-view must withhold 1, got %d", got)
	}
	item, ok := w.Dashboard().FindItem("hex-view")
	if !ok || item.Enabled || item.DisabledReason == "" {
		t.Fatalf("withheld hex view must stay present but disabled with a reason: %+v, %v", item, ok)
	}
	if err := w.Dashboard().Validate(); err != nil {
		t.Fatalf("withheld dashboard must stay valid: %v", err)
	}
	if !w.DashboardHexView() {
		t.Fatal("withheld hex view stays on the always-shown surface")
	}
	if !w.DashboardFindInFiles() {
		t.Fatal("unrelated Tools control must stay surfaced")
	}
	if got := w.ApplyDashboardConfig(mapGetter{"hex-view": "enabled"}); got != 0 {
		t.Fatalf("re-enable must withhold 0, got %d", got)
	}
	item, _ = w.Dashboard().FindItem("hex-view")
	if !item.Enabled {
		t.Fatal("re-enabled hex view must read enabled")
	}
}

func TestDashboardSettingsPanel(t *testing.T) {
	var nilWindow *Window
	if nilWindow.DashboardSettingsPanel() != nil {
		t.Fatal("nil window must report no settings panel")
	}
	w := NewWindow()
	rows := w.DashboardSettingsPanel()
	if len(rows) != 2 || rows[0].ID != "config-metrics" || rows[1].ID != "reset-theme" {
		t.Fatalf("settings panel must carry config-metrics + reset-theme, got %+v", rows)
	}
	if rows[0].Label == "" || rows[0].Tooltip == "" {
		t.Fatal("settings rows must stay labeled with tooltips")
	}
	// Snapshot isolation: caller mutation never disturbs the dashboard.
	rows[0].Label = "MUTATED"
	again, _ := w.Dashboard().FindItem("config-metrics")
	if again.Label == "MUTATED" {
		t.Fatal("settings panel must return copies")
	}
	// Live state follows config: withholding reset-theme shows up disabled.
	if got := w.ApplyDashboardConfig(mapGetter{"reset-theme": "off"}); got != 1 {
		t.Fatalf("disabling reset-theme must withhold 1, got %d", got)
	}
	rows = w.DashboardSettingsPanel()
	if rows[1].Enabled || rows[1].DisabledReason == "" {
		t.Fatalf("withheld reset-theme must read disabled with a reason: %+v", rows[1])
	}
	if rows[0].Enabled != true {
		t.Fatal("unrelated settings row must stay enabled")
	}
}
