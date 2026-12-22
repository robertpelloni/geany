package keybindings

import (
	"path/filepath"
	"testing"

	"github.com/geany/geany-go/config"
)

// configMap is a ConfigGetter/ConfigSetter fake backed by one section.
type configMap map[string]string

func (m configMap) GetString(section, key, fallback string) string {
	if section != ShortcutsSection {
		return fallback
	}
	if v, ok := m[key]; ok {
		return v
	}
	return fallback
}

func (m configMap) SetString(section, key, value string) {
	if section != ShortcutsSection {
		return
	}
	m[key] = value
}

func TestShortcutsConfigRoundTrip(t *testing.T) {
	m := NewManager()
	if err := m.SetShortcut("save-copy-as", "ctrl+s"); err != nil {
		t.Fatal(err)
	}
	store := configMap{}
	m.SaveToConfig(store)
	if store["save-copy-as"] != "CTRL+S" || store["save"] != "CTRL+S" {
		t.Fatalf("stored shortcuts wrong: %v", store)
	}
	fresh := NewManager()
	fresh.LoadFromConfig(store)
	if conflicts := fresh.Conflicts(); len(conflicts) != 1 {
		t.Fatalf("loaded conflict missing: %v", conflicts)
	}
	// Unknown stored keys are ignored; missing keys keep current.
	store["no-such-action"] = "Ctrl+Q"
	quiet := NewManager()
	quiet.LoadFromConfig(store)
	if _, ok := quiet.Shortcut("no-such-action"); ok {
		t.Fatal("unknown stored keys must not register actions")
	}
	if got, _ := quiet.Shortcut("find-next"); got != "F3" {
		t.Fatalf("unmentioned actions must keep shipped shortcuts: %q", got)
	}
	// Nil config stays safe on both paths.
	m.SaveToConfig(nil)
	m.LoadFromConfig(nil)
}

func TestShortcutsConfigFileRoundTrip(t *testing.T) {
	m := NewManager()
	if err := m.SetShortcut("goto-line", ""); err != nil {
		t.Fatal(err)
	}
	cfg := config.NewManager()
	m.SaveToConfig(cfg)
	path := filepath.Join(t.TempDir(), "geany.conf")
	if err := cfg.Save(path); err != nil {
		t.Fatal(err)
	}
	loaded := config.NewManager()
	if err := loaded.Load(path); err != nil {
		t.Fatal(err)
	}
	fresh := NewManager()
	fresh.LoadFromConfig(loaded)
	if got, _ := fresh.Shortcut("goto-line"); got != "" {
		t.Fatalf("unbound shortcut must survive the file: %q", got)
	}
	if got, _ := fresh.Shortcut("save"); got != "CTRL+S" {
		t.Fatalf("shipped shortcut must survive the file: %q", got)
	}
}
