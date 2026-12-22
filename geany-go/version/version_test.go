package version

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestAppVersionMatchesVersionFile fails the build the moment AppVersion
// drifts from the canonical VERSION.md at the repository root.
func TestAppVersionMatchesVersionFile(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join("..", "..", "VERSION.md"))
	if err != nil {
		t.Fatalf("cannot read canonical VERSION.md: %v", err)
	}
	want := strings.TrimSpace(string(raw))
	if AppVersion != want {
		t.Fatalf("AppVersion %q does not match VERSION.md %q", AppVersion, want)
	}
	if AppVersion == "" {
		t.Fatalf("AppVersion must not be empty")
	}
}
