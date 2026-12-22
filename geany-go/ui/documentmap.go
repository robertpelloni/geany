package ui

import "sync"

// DocumentMap is the Go-side state backend for the minimap/overview pane
// (Notepad++ Document Map parity). Frontends render from this state: whether
// the map is visible, how wide it is in pixels, and the scale factor mapping
// document lines onto map rows.
type DocumentMap struct {
	mu      sync.RWMutex
	visible bool
	width   int
	scale   float64
}

const (
	DefaultDocumentMapWidth = 120
	DefaultDocumentMapScale = 0.25
)

func NewDocumentMap() *DocumentMap {
	return &DocumentMap{
		width: DefaultDocumentMapWidth,
		scale: DefaultDocumentMapScale,
	}
}

func (m *DocumentMap) SetVisible(visible bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.visible = visible
}

func (m *DocumentMap) IsVisible() bool {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.visible
}

// SetWidth clamps to a usable pixel range so a misconfigured tenant theme
// cannot collapse or blow up the layout.
func (m *DocumentMap) SetWidth(width int) {
	if width < 40 {
		width = 40
	}
	if width > 480 {
		width = 480
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	m.width = width
}

func (m *DocumentMap) Width() int {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.width
}

// SetScale clamps to a sane minimap range; values outside would render either
// a 1:1 copy or an unreadable sliver.
func (m *DocumentMap) SetScale(scale float64) {
	if scale < 0.05 {
		scale = 0.05
	}
	if scale > 1.0 {
		scale = 1.0
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	m.scale = scale
}

func (m *DocumentMap) Scale() float64 {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.scale
}

// MapRow converts a 1-based document line to its minimap row for scroll
// tracking. Lines <= 0 map to row 0.
func (m *DocumentMap) MapRow(line int) int {
	if line <= 0 {
		return 0
	}
	m.mu.RLock()
	defer m.mu.RUnlock()
	return int(float64(line-1) * m.scale)
}
