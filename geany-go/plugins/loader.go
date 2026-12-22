package plugins

import (
	"fmt"
	"strings"
)

// DefaultPluginSymbol is the exported symbol Load looks up when no
// symbol name is given: a built plugin (`go build -buildmode=plugin`)
// exposes it as `var Plugin MyPlugin`.
const DefaultPluginSymbol = "Plugin"

// SymbolOpener opens a built plugin file and resolves one exported
// symbol to a Plugin. It abstracts the platform's plugin facility so
// Load stays testable without compiling .so files: production passes
// nil for the platform default, tests inject a fake.
type SymbolOpener func(path, symbol string) (Plugin, error)

// Load dynamically loads one built plugin file and registers it,
// closing TODO Phase-3's remaining orchestrator gap (dynamic `.so`
// loading). An empty path is an error before touching disk; an empty
// symbol resolves to DefaultPluginSymbol; a nil opener selects the
// platform default (real `plugin.Open` on linux/darwin/freebsd, an
// explicit not-implemented error elsewhere). Open failures, nil
// results, and Register rejections (duplicates, empty names) all
// report errors with nothing registered. The file opens outside the
// registry lock, so a slow filesystem never blocks Enable/Disable.
func (m *Manager) Load(path, symbol string, open SymbolOpener) error {
	if strings.TrimSpace(path) == "" {
		return fmt.Errorf("plugin path cannot be empty")
	}
	if symbol == "" {
		symbol = DefaultPluginSymbol
	}
	if open == nil {
		open = defaultOpener
	}
	p, err := open(path, symbol)
	if err != nil {
		return fmt.Errorf("failed to load plugin %s: %w", path, err)
	}
	if p == nil {
		return fmt.Errorf("plugin %s exported nil symbol %s", path, symbol)
	}
	return m.Register(p)
}
