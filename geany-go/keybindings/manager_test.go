package keybindings

import "testing"

func TestNormalizeShortcut(t *testing.T) {
	for _, tc := range []struct{ in, want string }{
		{"Ctrl+Shift+F", "CTRL+SHIFT+F"},
		{"shift+ctrl+f", "CTRL+SHIFT+F"},
		{"  ctrl +  F  ", "CTRL+F"},
		{"F3", "F3"},
		{"f3", "F3"},
		{"Alt+Shift+Ctrl+X", "CTRL+ALT+SHIFT+X"},
		{"", ""},
		{"   ", ""},
	} {
		if got := NormalizeShortcut(tc.in); got != tc.want {
			t.Fatalf("NormalizeShortcut(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

func TestManagerDefaultsConflictFree(t *testing.T) {
	m := NewManager()
	if got := len(m.List()); got != len(DefaultBindings()) {
		t.Fatalf("bindings = %d, want %d", got, len(DefaultBindings()))
	}
	if conflicts := m.Conflicts(); len(conflicts) != 0 {
		t.Fatalf("shipped defaults must not conflict: %v", conflicts)
	}
	if got, ok := m.Shortcut("find-in-files"); !ok || got != "CTRL+SHIFT+F" {
		t.Fatalf("find-in-files shortcut = %q, %v", got, ok)
	}
	if _, ok := m.Shortcut("no-such-action"); ok {
		t.Fatal("unknown action must miss")
	}
}

func TestManagerConflictAndReset(t *testing.T) {
	m := NewManager()
	// Steal Save's shortcut with another spelling of the same keys.
	if err := m.SetShortcut("save-copy-as", "ctrl+s"); err != nil {
		t.Fatal(err)
	}
	conflicts := m.Conflicts()
	owners, ok := conflicts["CTRL+S"]
	if !ok || len(owners) != 2 || owners[0] != "save" || owners[1] != "save-copy-as" {
		t.Fatalf("conflict wrong: %v", conflicts)
	}
	// Resetting one side clears the conflict.
	if err := m.ResetAction("save-copy-as"); err != nil {
		t.Fatal(err)
	}
	if conflicts := m.Conflicts(); len(conflicts) != 0 {
		t.Fatalf("reset must clear conflicts: %v", conflicts)
	}
	// Unknown actions fail on every write path.
	if err := m.SetShortcut("bogus", "Ctrl+Q"); err == nil {
		t.Fatal("unknown SetShortcut must error")
	}
	if err := m.ResetAction("bogus"); err == nil {
		t.Fatal("unknown ResetAction must error")
	}
	// Unbinding never conflicts, and ResetAll restores everything.
	if err := m.SetShortcut("save", ""); err != nil {
		t.Fatal(err)
	}
	if err := m.SetShortcut("save-copy-as", "Ctrl+S"); err != nil {
		t.Fatal(err)
	}
	if conflicts := m.Conflicts(); len(conflicts) != 0 {
		t.Fatalf("unbound + lone shortcut must not conflict: %v", conflicts)
	}
	m.ResetAll()
	if conflicts := m.Conflicts(); len(conflicts) != 0 {
		t.Fatalf("ResetAll must clear conflicts: %v", conflicts)
	}
	if got, _ := m.Shortcut("save-copy-as"); got != "ALT+S" {
		t.Fatalf("ResetAll must restore defaults: %q", got)
	}
}

func TestManagerNewActionDefaults(t *testing.T) {
	m := NewManager()
	// File/Search actions added for the window model surface N++-style
	// defaults where one ships, and stay unbound otherwise.
	for _, tc := range []struct{ action, want string }{
		{"save-all", "CTRL+SHIFT+S"},
		{"save-as", "CTRL+ALT+S"},
		{"close", "CTRL+W"},
		{"reload", ""},
		{"replace-all", ""},
		{"close-all", ""},
		{"close-others", ""},
		{"close-left", ""},
		{"close-right", ""},
		{"clear-recent-files", ""},
		{"goto-matching-brace", "CTRL+B"},
		{"find-next-selected", "CTRL+F3"},
		{"find-prev-selected", "CTRL+SHIFT+F3"},
		{"toggle-bookmark", "CTRL+F2"},
		{"next-bookmark", "F2"},
		{"prev-bookmark", "SHIFT+F2"},
		{"clear-bookmarks", ""},
		{"remove-bookmarked-lines", ""},
		{"copy-bookmarked-lines", ""},
		{"cut-bookmarked-lines", ""},
		{"paste-bookmarked-lines", ""},
		{"hide-lines", ""},
		{"show-all-lines", ""},
		{"toggle-document-map", ""},
		{"show-whitespace", ""},
		{"show-end-of-line", ""},
		{"show-indent-guide", ""},
		{"show-line-numbers", ""},
		{"toggle-word-wrap", ""},
		{"zoom-in", ""},
		{"zoom-out", ""},
		{"restore-zoom", ""},
		{"toggle-full-screen", "F11"},
		{"always-on-top", ""},
		{"start-macro-recording", "CTRL+SHIFT+R"},
		{"stop-macro-recording", ""},
		{"play-macro", "CTRL+SHIFT+P"},
		{"inverse-bookmark", ""},
		{"compare-next-change", ""},
		{"compare-prev-change", ""},
		{"clear-compare", ""},
		{"synchronize-scrolling", ""},
		{"next-tab", "CTRL+TAB"},
		{"previous-tab", "CTRL+SHIFT+TAB"},
		{"hex-view", ""},
	} {
		if got, ok := m.Shortcut(tc.action); !ok || got != tc.want {
			t.Fatalf("Shortcut(%q) = %q, %v; want %q", tc.action, got, ok, tc.want)
		}
	}
	// Unbound actions never conflict, remap through the same paths, and
	// ResetAll restores their empty default.
	if conflicts := m.Conflicts(); len(conflicts) != 0 {
		t.Fatalf("new defaults must stay conflict-free: %v", conflicts)
	}
	if err := m.SetShortcut("reload", "Ctrl+R"); err != nil {
		t.Fatal(err)
	}
	if got, _ := m.Shortcut("reload"); got != "CTRL+R" {
		t.Fatalf("remapped reload = %q, want CTRL+R", got)
	}
	if err := m.ResetAction("reload"); err != nil {
		t.Fatal(err)
	}
	if got, _ := m.Shortcut("reload"); got != "" {
		t.Fatalf("reset reload must unbind: %q", got)
	}
	m.ResetAll()
	for _, action := range []string{"save-all", "save-as", "close"} {
		def := ""
		for _, b := range DefaultBindings() {
			if b.Action == action {
				def = b.Default
			}
		}
		if got, _ := m.Shortcut(action); got != NormalizeShortcut(def) {
			t.Fatalf("ResetAll must restore %q: %q", action, got)
		}
	}
}

func TestManagerListIsolation(t *testing.T) {
	m := NewManager()
	list := m.List()
	if len(list) == 0 || list[0].Action != "find-next" {
		t.Fatalf("list must follow shipped order: %+v", list)
	}
	list[0].Shortcut = "MUTATED"
	if got, _ := m.Shortcut("find-next"); got == "MUTATED" {
		t.Fatal("List must return copies")
	}
}
