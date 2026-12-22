package editor

import (
	"sort"
	"sync"
)

// Style describes one configurable editor style row for the Style
// Configurator parity surface (Notepad++ Style Configurator analogue):
// foreground/background colors as "#rrggbb", bold/italic flags, and an
// explicit font size in points (<=0 means "inherit theme default").
type Style struct {
	Fore     string
	Back     string
	Bold     bool
	Italic   bool
	FontSize int
}

// ThemeManager holds the base style table plus optional per-filetype
// overrides, so the configurator UI can show one surface that edits the
// base table and narrows to a language without duplicating data.
// All methods are safe for concurrent use from UI event handlers.
type ThemeManager struct {
	mu        sync.RWMutex
	name      string
	base      map[string]Style
	overrides map[string]map[string]Style
}

// NewThemeManager returns a manager named name ("Default" when empty).
func NewThemeManager(name string) *ThemeManager {
	if name == "" {
		name = "Default"
	}
	return &ThemeManager{
		name:      name,
		base:      make(map[string]Style),
		overrides: make(map[string]map[string]Style),
	}
}

// ThemeName reports the active theme name.
func (m *ThemeManager) ThemeName() string {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.name
}

// Rename changes the theme name; empty names are ignored.
func (m *ThemeManager) Rename(name string) {
	if name == "" {
		return
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	m.name = name
}

// SetStyle writes one base style row. Empty keys are ignored because the
// configurator list has no row to render them on.
func (m *ThemeManager) SetStyle(key string, style Style) {
	if key == "" {
		return
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	m.base[key] = style
}

// SetFiletypeStyle writes one per-filetype override. Empty filetype or key
// values are ignored for the same render reason as SetStyle.
func (m *ThemeManager) SetFiletypeStyle(filetype, key string, style Style) {
	if filetype == "" || key == "" {
		return
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	slot, ok := m.overrides[filetype]
	if !ok || slot == nil {
		slot = make(map[string]Style)
		m.overrides[filetype] = slot
	}
	slot[key] = style
}

// GetStyle resolves the effective style: the filetype override wins when
// present, otherwise the base row applies. It reports false when neither
// table holds the key.
func (m *ThemeManager) GetStyle(filetype, key string) (Style, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	if filetype != "" {
		if slot, ok := m.overrides[filetype]; ok {
			if st, hit := slot[key]; hit {
				return st, true
			}
		}
	}
	st, ok := m.base[key]
	return st, ok
}

// IsFiletypeOverride reports whether filetype carries an explicit override
// for key. Configurator surfaces use it to badge overridden rows.
func (m *ThemeManager) IsFiletypeOverride(filetype, key string) bool {
	if filetype == "" || key == "" {
		return false
	}
	m.mu.RLock()
	defer m.mu.RUnlock()
	slot, ok := m.overrides[filetype]
	if !ok {
		return false
	}
	_, hit := slot[key]
	return hit
}

// ResetFiletype drops every override for one filetype, revealing the base
// table again. It is a no-op for empty or unknown filetypes.
func (m *ThemeManager) ResetFiletype(filetype string) {
	if filetype == "" {
		return
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	delete(m.overrides, filetype)
}

// ResetAll clears the base table and all overrides but keeps the theme
// name, matching a configurator "reset contents, keep theme" action.
func (m *ThemeManager) ResetAll() {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.base = make(map[string]Style)
	m.overrides = make(map[string]map[string]Style)
}

// ListStyles returns base style keys in ascending order for stable UI rows.
func (m *ThemeManager) ListStyles() []string {
	m.mu.RLock()
	defer m.mu.RUnlock()
	out := make([]string, 0, len(m.base))
	for k := range m.base {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

// ListEffectiveStyles returns the merged key set visible for one filetype
// (base keys plus that filetype's override keys) in ascending order, so
// the configurator renders exactly the rows the preview will resolve.
func (m *ThemeManager) ListEffectiveStyles(filetype string) []string {
	m.mu.RLock()
	defer m.mu.RUnlock()
	seen := make(map[string]struct{}, len(m.base))
	for k := range m.base {
		seen[k] = struct{}{}
	}
	if filetype != "" {
		if slot, ok := m.overrides[filetype]; ok {
			for k := range slot {
				seen[k] = struct{}{}
			}
		}
	}
	out := make([]string, 0, len(seen))
	for k := range seen {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}
