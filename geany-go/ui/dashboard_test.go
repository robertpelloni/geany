package ui

import "testing"

// mapGetter is a ConfigGetter fake: section "dashboard", key item ID.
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

func TestDefaultDashboardSingleSurface(t *testing.T) {
	d := DefaultDashboard()
	if d == nil {
		t.Fatal("DefaultDashboard returned nil")
	}
	if got := len(d.Sections); got != 6 {
		t.Fatalf("sections = %d, want 6 on the one unified page", got)
	}
	// Primary focal zones first, secondary visible last (never hidden).
	seenSecondary := false
	for _, sec := range d.Sections {
		if !sec.Primary {
			seenSecondary = true
		} else if seenSecondary {
			t.Fatalf("primary section %q appears after a secondary zone", sec.ID)
		}
	}
	if err := d.Validate(); err != nil {
		t.Fatalf("default dashboard invalid: %v", err)
	}
	for _, id := range []string{"replace-all", "mark-all", "find-in-files", "compare-diff", "save-copy-as", "style-configurator", "config-metrics"} {
		if _, ok := d.FindItem(id); !ok {
			t.Fatalf("FindItem(%q) missing from the single surface", id)
		}
	}
}

func TestDashboardOrderingFollowsCriticality(t *testing.T) {
	d := DefaultDashboard()
	for _, sec := range d.Sections {
		for i := 1; i < len(sec.Items); i++ {
			a, b := sec.Items[i-1], sec.Items[i]
			if b.Criticality > a.Criticality {
				t.Fatalf("section %q: %q (crit %d) before %q (crit %d)", sec.ID, a.ID, a.Criticality, b.ID, b.Criticality)
			}
			if b.Criticality == a.Criticality && b.Frequency > a.Frequency {
				t.Fatalf("section %q: %q (freq %d) before %q (freq %d)", sec.ID, a.ID, a.Frequency, b.ID, b.Frequency)
			}
		}
	}
	// Search: find-next outranks replace-all on both axes in the default table.
	d2 := DefaultDashboard()
	fn, _ := d2.FindItem("find-next")
	ra, _ := d2.FindItem("replace-all")
	if !(fn.Criticality >= ra.Criticality && fn.Frequency >= ra.Frequency) {
		t.Fatalf("find-next %+v should outrank replace-all %+v", fn, ra)
	}
}

func TestDashboardConfigMetrics(t *testing.T) {
	d := DefaultDashboard()
	if n := d.ApplyConfigMetrics(nil); n != 0 {
		t.Fatalf("nil getter withheld %d, want 0", n)
	}
	if _, ok := d.FindItem("hex-view"); !ok {
		t.Fatal("hex-view missing before metrics")
	}
	got := d.ApplyConfigMetrics(mapGetter{"hex-view": "disabled", "plugin-list": "OFF"})
	if got != 2 {
		t.Fatalf("withheld = %d, want 2", got)
	}
	hex, _ := d.FindItem("hex-view")
	if hex.Enabled || hex.DisabledReason == "" {
		t.Fatalf("hex-view should be withheld with a reason, got %+v", hex)
	}
	plug, _ := d.FindItem("plugin-list")
	if plug.Enabled || plug.DisabledReason == "" {
		t.Fatalf("plugin-list should be withheld with a reason, got %+v", plug)
	}
	still, _ := d.FindItem("find-next")
	if !still.Enabled || still.DisabledReason != "" {
		t.Fatalf("unmentioned items stay enabled, got %+v", still)
	}
	if err := d.Validate(); err != nil {
		t.Fatalf("withheld dashboard invalid: %v", err)
	}
	// Re-enabling restores the control and clears the reason.
	d.ApplyConfigMetrics(mapGetter{})
	hex, _ = d.FindItem("hex-view")
	if !hex.Enabled || hex.DisabledReason != "" {
		t.Fatalf("re-enabled hex-view should clear the reason, got %+v", hex)
	}
}

func TestDashboardCopyIsolation(t *testing.T) {
	d := DefaultDashboard()
	secs := d.OrderedSections()
	if len(secs) == 0 || len(secs[0].Items) == 0 {
		t.Fatal("no sections to isolate")
	}
	secs[0].Items[0].Label = "MUTATED"
	again, ok := d.FindItem(secs[0].Items[0].ID)
	if !ok {
		t.Fatal("item vanished after copy")
	}
	if again.Label == "MUTATED" {
		t.Fatal("OrderedSections leaked mutation into the dashboard")
	}
	if _, ok := d.FindItem("does-not-exist"); ok {
		t.Fatal("FindItem should miss unknown IDs")
	}
}
