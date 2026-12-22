//go:build !linux && !darwin && !freebsd

package plugins

import (
	"fmt"
)

// defaultOpener fails closed where Go offers no dynamic plugin
// facility, so Load reports a clear error instead of silently
// registering nothing.
func defaultOpener(path, symbol string) (Plugin, error) {
	return nil, fmt.Errorf("plugins: dynamic .so loading is not implemented on this platform")
}
