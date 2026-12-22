//go:build linux || darwin || freebsd

package plugins

import (
	"fmt"
	"plugin"
)

// defaultOpener resolves a symbol from a built Go plugin file. The
// concrete type behind the symbol only needs a matching method set;
// the type assertion enforces the Plugin contract at load time.
func defaultOpener(path, symbol string) (Plugin, error) {
	p, err := plugin.Open(path)
	if err != nil {
		return nil, err
	}
	sym, err := p.Lookup(symbol)
	if err != nil {
		return nil, err
	}
	plug, ok := sym.(Plugin)
	if !ok {
		return nil, fmt.Errorf("plugin %s symbol %s does not implement plugins.Plugin", path, symbol)
	}
	return plug, nil
}
