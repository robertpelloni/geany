package ui

import "fmt"

// Close-multiple operations on DefaultTabManager (Notepad++ File > Close
// Multiple parity: Close All BUT This, Close All to the Left, Close All to
// the Right, Close All). Every method returns the closed titles in tab order
// so callers can append them to recent-files history; the kept tabs preserve
// their relative order. Like the rest of DefaultTabManager, these methods
// assume single-goroutine UI-thread use and carry no locking.
func (m *DefaultTabManager) checkTabIndex(index int) error {
	if index < 0 || index >= len(m.tabs) {
		return fmt.Errorf("invalid tab index: %d", index)
	}
	return nil
}

// TabTitles returns a copy of all tab titles in order.
func (m *DefaultTabManager) TabTitles() []string {
	out := make([]string, len(m.tabs))
	copy(out, m.tabs)
	return out
}

// CloseAll closes every tab and returns the closed titles in tab order.
func (m *DefaultTabManager) CloseAll() []string {
	closed := append([]string(nil), m.tabs...)
	m.tabs = nil
	return closed
}

// CloseOthers keeps only index ("Close All BUT This").
func (m *DefaultTabManager) CloseOthers(index int) ([]string, error) {
	if err := m.checkTabIndex(index); err != nil {
		return nil, err
	}
	closed := append([]string(nil), m.tabs[:index]...)
	closed = append(closed, m.tabs[index+1:]...)
	m.tabs = []string{m.tabs[index]}
	return closed, nil
}

// CloseToLeft closes every tab left of index ("Close All to the Left").
func (m *DefaultTabManager) CloseToLeft(index int) ([]string, error) {
	if err := m.checkTabIndex(index); err != nil {
		return nil, err
	}
	closed := append([]string(nil), m.tabs[:index]...)
	m.tabs = append([]string(nil), m.tabs[index:]...)
	return closed, nil
}

// CloseToRight closes every tab right of index ("Close All to the Right").
func (m *DefaultTabManager) CloseToRight(index int) ([]string, error) {
	if err := m.checkTabIndex(index); err != nil {
		return nil, err
	}
	closed := append([]string(nil), m.tabs[index+1:]...)
	m.tabs = append([]string(nil), m.tabs[:index+1]...)
	return closed, nil
}
