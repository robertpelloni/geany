package plugins

import (
	"errors"
	"reflect"
	"strings"
	"testing"
)

// DepPlugin records init order across a shared log so tests can assert
// enable sequencing. Fail makes Init return an error.
type DepPlugin struct {
	name string
	deps []string
	log  *[]string
	fail bool
}

func (d *DepPlugin) Metadata() Info {
	return Info{Name: d.name, Dependencies: d.deps}
}
func (d *DepPlugin) Init() error {
	if d.fail {
		return errors.New("simulated init failure")
	}
	*d.log = append(*d.log, d.name)
	return nil
}
func (d *DepPlugin) Cleanup() {}

func registerChain(t *testing.T, mgr *Manager, log *[]string, defs map[string][]string, fail map[string]bool) {
	t.Helper()
	// Register in reverse-alphabetical order to prove resolution does
	// not depend on insertion sequence.
	names := make([]string, 0, len(defs))
	for n := range defs {
		names = append(names, n)
	}
	for i, j := 0, len(names)-1; i < j; i, j = i+1, j-1 {
		names[i], names[j] = names[j], names[i]
	}
	for _, n := range names {
		if err := mgr.Register(&DepPlugin{name: n, deps: defs[n], log: log, fail: fail[n]}); err != nil {
			t.Fatalf("Failed to register %s: %v", n, err)
		}
	}
}

func indexOf(order []string, name string) int {
	for i, n := range order {
		if n == name {
			return i
		}
	}
	return -1
}

func TestResolveOrderChain(t *testing.T) {
	mgr := NewManager()
	var log []string
	registerChain(t, mgr, &log, map[string][]string{
		"c": {"b"},
		"b": {"a"},
		"a": nil,
	}, nil)

	order, err := mgr.ResolveOrder()
	if err != nil {
		t.Fatalf("ResolveOrder failed: %v", err)
	}
	if !reflect.DeepEqual(order, []string{"a", "b", "c"}) {
		t.Fatalf("Expected [a b c], got %v", order)
	}

	if err := mgr.EnableAll(); err != nil {
		t.Fatalf("EnableAll failed: %v", err)
	}
	if !reflect.DeepEqual(log, []string{"a", "b", "c"}) {
		t.Fatalf("Init ran out of order: %v", log)
	}
}

func TestResolveOrderDiamond(t *testing.T) {
	mgr := NewManager()
	var log []string
	registerChain(t, mgr, &log, map[string][]string{
		"d": {"b", "c"},
		"c": {"a"},
		"b": {"a"},
		"a": nil,
	}, nil)

	order, err := mgr.ResolveOrder()
	if err != nil {
		t.Fatalf("ResolveOrder failed: %v", err)
	}
	if len(order) != 4 || order[0] != "a" || order[3] != "d" {
		t.Fatalf("Diamond order wrong, got %v", order)
	}
	if indexOf(order, "b") < 0 || indexOf(order, "c") < 0 {
		t.Fatalf("Diamond dropped a branch, got %v", order)
	}
}

func TestResolveOrderUnknownDep(t *testing.T) {
	mgr := NewManager()
	var log []string
	registerChain(t, mgr, &log, map[string][]string{
		"a": {"ghost"},
	}, nil)

	if _, err := mgr.ResolveOrder(); err == nil || !strings.Contains(err.Error(), "ghost") {
		t.Fatalf("Expected unknown-dependency error naming ghost, got %v", err)
	}
	if err := mgr.EnableAll(); err == nil {
		t.Fatal("Expected EnableAll to fail on unknown dependency")
	}
}

func TestResolveOrderCycle(t *testing.T) {
	mgr := NewManager()
	var log []string
	registerChain(t, mgr, &log, map[string][]string{
		"a": {"b"},
		"b": {"a"},
	}, nil)

	if _, err := mgr.ResolveOrder(); err == nil || !strings.Contains(err.Error(), "cycle") {
		t.Fatalf("Expected cycle error, got %v", err)
	}
}

func TestResolveOrderSelfDep(t *testing.T) {
	mgr := NewManager()
	var log []string
	registerChain(t, mgr, &log, map[string][]string{
		"a": {"a"},
	}, nil)

	if _, err := mgr.ResolveOrder(); err == nil {
		t.Fatal("Expected error for self-dependency")
	}
}

func TestEnableAllFailFast(t *testing.T) {
	mgr := NewManager()
	var log []string
	registerChain(t, mgr, &log, map[string][]string{
		"c": {"b"},
		"b": {"a"},
		"a": nil,
	}, map[string]bool{"b": true})

	err := mgr.EnableAll()
	if err == nil || !strings.Contains(err.Error(), "plugin b") {
		t.Fatalf("Expected failure naming plugin b, got %v", err)
	}
	if !mgr.IsActive("a") {
		t.Error("Plugin enabled before the failure should stay active")
	}
	if mgr.IsActive("c") {
		t.Error("Plugin after the failure should not be attempted")
	}
	if len(log) != 1 || log[0] != "a" {
		t.Fatalf("Only a should have initialized, log: %v", log)
	}
}

func TestEnableAllSkipsActive(t *testing.T) {
	mgr := NewManager()
	var log []string
	registerChain(t, mgr, &log, map[string][]string{
		"b": {"a"},
		"a": nil,
	}, nil)

	if err := mgr.Enable("a"); err != nil {
		t.Fatalf("Failed to pre-enable a: %v", err)
	}
	log = nil
	if err := mgr.EnableAll(); err != nil {
		t.Fatalf("EnableAll failed: %v", err)
	}
	if !reflect.DeepEqual(log, []string{"b"}) {
		t.Fatalf("Expected only b to initialize, log: %v", log)
	}
}
