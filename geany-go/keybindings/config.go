package keybindings

// ConfigGetter abstracts the Go config backend for shortcut
// persistence. It matches config.Manager.GetString so callers pass the
// manager with no adapter; test fakes implement the same one-method
// shape.
type ConfigGetter interface {
	GetString(section, key, fallback string) string
}

// ConfigSetter abstracts the write side of the Go config backend,
// matching config.Manager.SetString.
type ConfigSetter interface {
	SetString(section, key, value string)
}

// ShortcutsSection is the config section holding one key per action ID.
const ShortcutsSection = "shortcuts"

// SaveToConfig writes every binding to cfg under ShortcutsSection,
// keyed by action ID. A nil cfg is a no-op so save paths need no guards
// before a config exists.
func (m *Manager) SaveToConfig(cfg ConfigSetter) {
	if m == nil || cfg == nil {
		return
	}
	m.mu.RLock()
	defer m.mu.RUnlock()
	for _, action := range m.order {
		cfg.SetString(ShortcutsSection, action, m.bindings[action].Shortcut)
	}
}

// LoadFromConfig reads every known action from cfg, leaving actions
// with no stored key on their current shortcut so partial files never
// wipe the table. Unknown stored keys are ignored because the mapper
// only manages known commands. A nil cfg is a no-op.
func (m *Manager) LoadFromConfig(cfg ConfigGetter) {
	if m == nil || cfg == nil {
		return
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	for action, b := range m.bindings {
		b.Shortcut = NormalizeShortcut(cfg.GetString(ShortcutsSection, action, b.Shortcut))
	}
}
