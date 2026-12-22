package plugins

import (
	"errors"
	"strings"
	"testing"
)

func TestManagerLoadGuards(t *testing.T) {
	mgr := NewManager()
	called := false
	fake := func(path, symbol string) (Plugin, error) {
		called = true
		return &MockPlugin{}, nil
	}
	if err := mgr.Load("", "Plugin", fake); err == nil {
		t.Fatal("empty path must error")
	}
	if err := mgr.Load("   ", "Plugin", fake); err == nil {
		t.Fatal("blank path must error")
	}
	if called {
		t.Fatal("empty path must fail before opening anything")
	}
	if active := mgr.GetActive(); len(active) != 0 {
		t.Fatalf("failed loads must register nothing, got %+v", active)
	}
}

func TestManagerLoadDefaultSymbol(t *testing.T) {
	mgr := NewManager()
	var gotSymbol string
	fake := func(path, symbol string) (Plugin, error) {
		gotSymbol = symbol
		return &MockPlugin{}, nil
	}
	if err := mgr.Load("mock.so", "", fake); err != nil {
		t.Fatalf("load with default symbol must run: %v", err)
	}
	if gotSymbol != DefaultPluginSymbol {
		t.Fatalf("empty symbol must resolve to %q, got %q", DefaultPluginSymbol, gotSymbol)
	}
	if err := mgr.Enable("Mock"); err != nil {
		t.Fatalf("loaded plugin must enable: %v", err)
	}
}

func TestManagerLoadFailures(t *testing.T) {
	mgr := NewManager()
	boom := errors.New("disk gone")
	if err := mgr.Load("x.so", "Plugin", func(path, symbol string) (Plugin, error) {
		return nil, boom
	}); err == nil || !strings.Contains(err.Error(), "x.so") {
		t.Fatalf("opener failure must wrap the path: %v", err)
	}
	if err := mgr.Load("x.so", "Plugin", func(path, symbol string) (Plugin, error) {
		return nil, nil
	}); err == nil {
		t.Fatal("nil plugin must error")
	}
	// A duplicate load surfaces the Register rejection.
	dup := NewManager()
	ok := func(path, symbol string) (Plugin, error) { return &MockPlugin{}, nil }
	if err := dup.Load("a.so", "Plugin", ok); err != nil {
		t.Fatalf("first load must run: %v", err)
	}
	if err := dup.Load("b.so", "Plugin", ok); err == nil {
		t.Fatal("duplicate load must report the Register rejection")
	}
}

func TestManagerLoadDefaultOpener(t *testing.T) {
	mgr := NewManager()
	// Portable on every GOOS: with no such file the platform default
	// must fail (real plugin.Open on linux/darwin, explicit stub
	// elsewhere) and register nothing.
	if err := mgr.Load("definitely-not-a-plugin-12345.so", "Plugin", nil); err == nil {
		t.Fatal("default opener on a missing file must error")
	}
}
