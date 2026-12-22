package ui

import "testing"

func TestDocumentMapVisibilityRoundtrip(t *testing.T) {
	m := NewDocumentMap()
	if m.IsVisible() {
		t.Fatalf("minimap must start hidden")
	}
	m.SetVisible(true)
	if !m.IsVisible() {
		t.Fatalf("visibility write must read back")
	}
}

func TestDocumentMapDefaultsAndClamps(t *testing.T) {
	m := NewDocumentMap()
	if m.Width() != DefaultDocumentMapWidth || m.Scale() != DefaultDocumentMapScale {
		t.Fatalf("unexpected defaults width=%d scale=%v", m.Width(), m.Scale())
	}
	m.SetWidth(5)
	if m.Width() != 40 {
		t.Fatalf("width must clamp to minimum, got %d", m.Width())
	}
	m.SetWidth(5000)
	if m.Width() != 480 {
		t.Fatalf("width must clamp to maximum, got %d", m.Width())
	}
	m.SetScale(0)
	if m.Scale() != 0.05 {
		t.Fatalf("scale must clamp to minimum, got %v", m.Scale())
	}
	m.SetScale(99)
	if m.Scale() != 1.0 {
		t.Fatalf("scale must clamp to maximum, got %v", m.Scale())
	}
}

func TestDocumentMapRowMapping(t *testing.T) {
	m := NewDocumentMap()
	m.SetScale(0.5)
	if got := m.MapRow(0); got != 0 {
		t.Fatalf("line 0 must map to row 0, got %d", got)
	}
	if got := m.MapRow(5); got != 2 {
		t.Fatalf("line 5 at 0.5 scale must map to row 2, got %d", got)
	}
}
