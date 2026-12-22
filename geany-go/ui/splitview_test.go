package ui

import "testing"

func TestSyncedScrollMirrorsWhenEnabled(t *testing.T) {
	g := NewSyncedScrollGroup()
	g.SetEnabled(true)
	if !g.IsEnabled() {
		t.Fatalf("sync flag must read back as enabled")
	}
	g.ScrollPrimary(42)
	p, s := g.Offsets()
	if p != 42 || s != 42 {
		t.Fatalf("expected mirrored offsets (42,42), got (%d,%d)", p, s)
	}
	g.ScrollSecondary(7)
	p, s = g.Offsets()
	if p != 7 || s != 7 {
		t.Fatalf("expected mirrored offsets (7,7), got (%d,%d)", p, s)
	}
}

func TestSyncedScrollIndependentWhenDisabled(t *testing.T) {
	g := NewSyncedScrollGroup()
	g.ScrollPrimary(10)
	g.ScrollSecondary(20)
	p, s := g.Offsets()
	if p != 10 || s != 20 {
		t.Fatalf("expected independent offsets (10,20), got (%d,%d)", p, s)
	}
	g.SetEnabled(true)
	g.ScrollPrimary(3)
	p, s = g.Offsets()
	if p != 3 || s != 3 {
		t.Fatalf("enabling sync must mirror the next scroll, got (%d,%d)", p, s)
	}
}

func TestSyncedScrollClampsNegative(t *testing.T) {
	g := NewSyncedScrollGroup()
	g.SetEnabled(true)
	g.ScrollPrimary(-5)
	p, s := g.Offsets()
	if p != 0 || s != 0 {
		t.Fatalf("expected clamped offsets (0,0), got (%d,%d)", p, s)
	}
}
