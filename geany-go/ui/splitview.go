package ui

import "sync"

// SyncedScrollGroup coordinates scrolling across split-view panes so dual
// views (e.g. side-by-side diffing) stay aligned. This mirrors the Notepad++
// synchronized-scrolling toggle: when enabled, scrolling either pane applies
// the same line offset to the other.
type SyncedScrollGroup struct {
	mu      sync.RWMutex
	enabled bool
	primary int
	second  int
}

func NewSyncedScrollGroup() *SyncedScrollGroup {
	return &SyncedScrollGroup{}
}

func (g *SyncedScrollGroup) SetEnabled(enable bool) {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.enabled = enable
}

func (g *SyncedScrollGroup) IsEnabled() bool {
	g.mu.RLock()
	defer g.mu.RUnlock()
	return g.enabled
}

// ScrollPrimary records a scroll of the primary pane to firstLine and, when
// sync is enabled, mirrors it onto the secondary pane.
func (g *SyncedScrollGroup) ScrollPrimary(firstLine int) {
	if firstLine < 0 {
		firstLine = 0
	}
	g.mu.Lock()
	defer g.mu.Unlock()
	g.primary = firstLine
	if g.enabled {
		g.second = firstLine
	}
}

// ScrollSecondary records a scroll of the secondary pane and mirrors it onto
// the primary pane when sync is enabled.
func (g *SyncedScrollGroup) ScrollSecondary(firstLine int) {
	if firstLine < 0 {
		firstLine = 0
	}
	g.mu.Lock()
	defer g.mu.Unlock()
	g.second = firstLine
	if g.enabled {
		g.primary = firstLine
	}
}

// Offsets returns the current (primary, secondary) first-visible lines.
func (g *SyncedScrollGroup) Offsets() (int, int) {
	g.mu.RLock()
	defer g.mu.RUnlock()
	return g.primary, g.second
}
