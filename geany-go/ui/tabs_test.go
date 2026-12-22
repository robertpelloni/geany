package ui

import "testing"

func TestTabManager(t *testing.T) {
	mgr := NewDefaultTabManager()

	mgr.SetOrientation(Vertical)
	if mgr.GetOrientation() != Vertical {
		t.Errorf("Expected Vertical orientation, got %v", mgr.GetOrientation())
	}

	mgr.SetMultiLine(true)
	if !mgr.IsMultiLine() {
		t.Errorf("Expected multi-line tabs to read back as enabled")
	}
	mgr.SetMultiLine(false)
	if mgr.IsMultiLine() {
		t.Errorf("Expected multi-line tabs to read back as disabled")
	}

	idx := mgr.AddTab("My Tab")
	if idx != 0 {
		t.Errorf("Expected tab index 0, got %d", idx)
	}

	if err := mgr.RemoveTab(idx); err != nil {
		t.Errorf("Failed to remove tab: %v", err)
	}
}
