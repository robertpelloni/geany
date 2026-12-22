package plugins

import (
	"fmt"
	"sort"
	"strings"
	"sync"
)

// Info holds metadata about a loaded Go-based Geany plugin.
// This is an idiomatic port mirroring the C PluginInfo struct.
type Info struct {
	Name        string
	Description string
	Version     string
	Author      string
	// Dependencies names plugins that must be enabled before this one.
	// Empty means the plugin stands alone; the zero value keeps every
	// existing Metadata constructor valid.
	Dependencies []string
}

// Plugin is the primary interface that any Go extension must implement.
type Plugin interface {
	// Metadata returns the identifying information for the plugin.
	Metadata() Info
	// Init is called when the plugin is enabled.
	Init() error
	// Cleanup is called when the plugin is disabled or the IDE shuts down.
	Cleanup()
}

// Manager serves as the central registry for dynamically loaded Go plugins.
type Manager struct {
	mu      sync.RWMutex
	plugins map[string]Plugin
	active  map[string]bool
}

// NewManager initializes a thread-safe Go plugin registry.
func NewManager() *Manager {
	return &Manager{
		plugins: make(map[string]Plugin),
		active:  make(map[string]bool),
	}
}

// Register statically registers a plugin structure into the manager.
// In a real port using Go plugins (build -buildmode=plugin), this would be wrapped by a dynamic loader.
func (m *Manager) Register(p Plugin) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	info := p.Metadata()
	if info.Name == "" {
		return fmt.Errorf("plugin name cannot be empty")
	}

	if _, exists := m.plugins[info.Name]; exists {
		return fmt.Errorf("plugin %s already registered", info.Name)
	}

	m.plugins[info.Name] = p
	m.active[info.Name] = false
	return nil
}

// Enable activates a registered plugin, triggering its Init() hook.
func (m *Manager) Enable(name string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	p, exists := m.plugins[name]
	if !exists {
		return fmt.Errorf("plugin %s not found", name)
	}

	if m.active[name] {
		return nil // Already active
	}

	if err := p.Init(); err != nil {
		return fmt.Errorf("failed to init plugin %s: %w", name, err)
	}

	m.active[name] = true
	return nil
}

// Disable deactivates a plugin, triggering its Cleanup() hook.
func (m *Manager) Disable(name string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	p, exists := m.plugins[name]
	if !exists {
		return fmt.Errorf("plugin %s not found", name)
	}

	if !m.active[name] {
		return nil // Already inactive
	}

	p.Cleanup()
	m.active[name] = false
	return nil
}

// IsActive reports whether the named plugin is currently enabled.
// Unknown names report false.
func (m *Manager) IsActive(name string) bool {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.active[name]
}

// Unregister removes a plugin entirely, running Cleanup first when the
// plugin is active so uninstall and update flows never leak resources.
// Unknown names report an error.
func (m *Manager) Unregister(name string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	p, exists := m.plugins[name]
	if !exists {
		return fmt.Errorf("plugin %s not found", name)
	}

	if m.active[name] {
		p.Cleanup()
		m.active[name] = false
	}

	delete(m.plugins, name)
	delete(m.active, name)
	return nil
}

// GetActive returns a list of all currently enabled plugin metadata.
func (m *Manager) GetActive() []Info {
	m.mu.RLock()
	defer m.mu.RUnlock()

	var active []Info
	for name, p := range m.plugins {
		if m.active[name] {
			active = append(active, p.Metadata())
		}
	}
	return active
}

// DisableAll safely tears down all running plugins.
func (m *Manager) DisableAll() {
	m.mu.Lock()
	defer m.mu.Unlock()

	for name, p := range m.plugins {
		if m.active[name] {
			p.Cleanup()
			m.active[name] = false
		}
	}
}

// ResolveOrder returns registered plugin names in dependency order:
// every plugin appears after all of its Dependencies. Ties break
// alphabetically so repeated runs compare equal. Unknown dependencies
// and dependency cycles (including self-dependencies) are errors.
// Registration order never matters because resolution reads the full
// registry, not insertion sequence.
func (m *Manager) ResolveOrder() ([]string, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	deps := make(map[string][]string, len(m.plugins))
	for name, p := range m.plugins {
		var ds []string
		for _, d := range p.Metadata().Dependencies {
			if _, ok := m.plugins[d]; !ok {
				return nil, fmt.Errorf("plugin %s depends on unknown plugin %s", name, d)
			}
			ds = append(ds, d)
		}
		deps[name] = ds
	}

	var order []string
	emitted := make(map[string]bool, len(deps))
	for len(order) < len(deps) {
		var next string
		for name, ds := range deps {
			if emitted[name] {
				continue
			}
			ready := true
			for _, d := range ds {
				if !emitted[d] {
					ready = false
					break
				}
			}
			if ready && (next == "" || name < next) {
				next = name
			}
		}
		if next == "" {
			var stuck []string
			for name := range deps {
				if !emitted[name] {
					stuck = append(stuck, name)
				}
			}
			sort.Strings(stuck)
			return nil, fmt.Errorf("plugin dependency cycle involving: %s", strings.Join(stuck, ", "))
		}
		order = append(order, next)
		emitted[next] = true
	}
	return order, nil
}

// EnableAll enables every registered plugin in dependency order,
// skipping ones already active. The first Init failure aborts the pass
// with a wrapped error; plugins enabled before the failure stay active
// so the caller can inspect or tear down a known state.
func (m *Manager) EnableAll() error {
	order, err := m.ResolveOrder()
	if err != nil {
		return err
	}
	for _, name := range order {
		if err := m.Enable(name); err != nil {
			return fmt.Errorf("failed to enable plugin %s: %w", name, err)
		}
	}
	return nil
}
