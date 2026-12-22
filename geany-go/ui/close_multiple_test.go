package ui

import "testing"

func newFourTabManager() *DefaultTabManager {
	mgr := NewDefaultTabManager()
	mgr.AddTab("A")
	mgr.AddTab("B")
	mgr.AddTab("C")
	mgr.AddTab("D")
	return mgr
}

func equalTitles(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func TestCloseToLeft(t *testing.T) {
	mgr := newFourTabManager()
	// Trace: tabs [A B C D], index 2 -> closed [A B], kept [C D].
	closed, err := mgr.CloseToLeft(2)
	if err != nil {
		t.Fatalf("CloseToLeft failed: %v", err)
	}
	if !equalTitles(closed, []string{"A", "B"}) {
		t.Fatalf("closed = %v, want [A B]", closed)
	}
	if !equalTitles(mgr.TabTitles(), []string{"C", "D"}) {
		t.Fatalf("kept = %v, want [C D]", mgr.TabTitles())
	}
}

func TestCloseToRight(t *testing.T) {
	mgr := newFourTabManager()
	// Trace: tabs [A B C D], index 1 -> closed [C D], kept [A B].
	closed, err := mgr.CloseToRight(1)
	if err != nil {
		t.Fatalf("CloseToRight failed: %v", err)
	}
	if !equalTitles(closed, []string{"C", "D"}) {
		t.Fatalf("closed = %v, want [C D]", closed)
	}
	if !equalTitles(mgr.TabTitles(), []string{"A", "B"}) {
		t.Fatalf("kept = %v, want [A B]", mgr.TabTitles())
	}
}

func TestCloseOthers(t *testing.T) {
	mgr := newFourTabManager()
	// Trace: tabs [A B C D], index 1 -> closed [A C D], kept [B].
	closed, err := mgr.CloseOthers(1)
	if err != nil {
		t.Fatalf("CloseOthers failed: %v", err)
	}
	if !equalTitles(closed, []string{"A", "C", "D"}) {
		t.Fatalf("closed = %v, want [A C D]", closed)
	}
	if !equalTitles(mgr.TabTitles(), []string{"B"}) {
		t.Fatalf("kept = %v, want [B]", mgr.TabTitles())
	}
}

func TestCloseAll(t *testing.T) {
	mgr := newFourTabManager()
	closed := mgr.CloseAll()
	if !equalTitles(closed, []string{"A", "B", "C", "D"}) {
		t.Fatalf("closed = %v, want [A B C D]", closed)
	}
	if len(mgr.TabTitles()) != 0 {
		t.Fatalf("expected no tabs left, got %v", mgr.TabTitles())
	}
}

func TestCloseMultipleBadIndex(t *testing.T) {
	mgr := newFourTabManager()
	for _, fn := range []func(int) ([]string, error){
		mgr.CloseOthers, mgr.CloseToLeft, mgr.CloseToRight,
	} {
		if _, err := fn(-1); err == nil {
			t.Fatalf("expected error for index -1")
		}
		if _, err := fn(4); err == nil {
			t.Fatalf("expected error for index 4")
		}
	}
	// Failed closes must not mutate anything.
	if !equalTitles(mgr.TabTitles(), []string{"A", "B", "C", "D"}) {
		t.Fatalf("bad-index close mutated tabs: %v", mgr.TabTitles())
	}
}

func TestTabTitlesCopy(t *testing.T) {
	mgr := newFourTabManager()
	titles := mgr.TabTitles()
	titles[0] = "mutated"
	if mgr.TabTitles()[0] != "A" {
		t.Fatalf("TabTitles leaked internal storage")
	}
}
