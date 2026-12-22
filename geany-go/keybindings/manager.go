// Package keybindings is the Go backend for the Notepad++ Shortcut
// Mapper: every command action owns one shortcut, reassigning a shortcut
// already taken by another action surfaces a conflict instead of silently
// shadowing it, and ResetAll restores the shipped defaults.
package keybindings

import (
	"fmt"
	"sort"
	"strings"
	"sync"
)

// Binding names one mappable command: Action is the stable command ID
// (e.g. "find-in-files"), Label is the human-readable menu text,
// Shortcut is the current key combination, and Default is the shipped
// combination Reset restores.
type Binding struct {
	Action   string
	Label    string
	Shortcut string
	Default  string
}

// Manager holds the shortcut table. All methods are safe for concurrent
// use from UI event handlers. The zero value is not usable; use
// NewManager, which preloads the shipped defaults.
type Manager struct {
	mu       sync.RWMutex
	bindings map[string]*Binding
	order    []string
}

// DefaultBindings lists the shipped shortcuts, inspired by Notepad++
// defaults for the same commands.
func DefaultBindings() []Binding {
	return []Binding{
		{Action: "find-next", Label: "Find Next", Shortcut: "F3", Default: "F3"},
		{Action: "find-prev", Label: "Find Previous", Shortcut: "Shift+F3", Default: "Shift+F3"},
		{Action: "find-dialog", Label: "Find...", Shortcut: "Ctrl+F", Default: "Ctrl+F"},
		{Action: "replace-dialog", Label: "Replace...", Shortcut: "Ctrl+H", Default: "Ctrl+H"},
		{Action: "find-in-files", Label: "Find in Files", Shortcut: "Ctrl+Shift+F", Default: "Ctrl+Shift+F"},
		{Action: "mark-all", Label: "Mark All Matches", Shortcut: "Ctrl+M", Default: "Ctrl+M"},
		{Action: "find-next-selected", Label: "Select and Find Next", Shortcut: "Ctrl+F3", Default: "Ctrl+F3"},
		{Action: "find-prev-selected", Label: "Select and Find Previous", Shortcut: "Ctrl+Shift+F3", Default: "Ctrl+Shift+F3"},
		{Action: "goto-line", Label: "Go to Line", Shortcut: "Ctrl+G", Default: "Ctrl+G"},
		{Action: "goto-matching-brace", Label: "Go to Matching Brace", Shortcut: "Ctrl+B", Default: "Ctrl+B"},
		{Action: "save", Label: "Save", Shortcut: "Ctrl+S", Default: "Ctrl+S"},
		{Action: "save-copy-as", Label: "Save a Copy As", Shortcut: "Alt+S", Default: "Alt+S"},
		{Action: "compare-documents", Label: "Compare Documents", Shortcut: "Alt+D", Default: "Alt+D"},
		{Action: "compare-next-change", Label: "Next Difference", Shortcut: "", Default: ""},
		{Action: "compare-prev-change", Label: "Previous Difference", Shortcut: "", Default: ""},
		{Action: "clear-compare", Label: "Clear Active Compare", Shortcut: "", Default: ""},
		{Action: "toggle-bookmark", Label: "Toggle Bookmark", Shortcut: "Ctrl+F2", Default: "Ctrl+F2"},
		{Action: "next-bookmark", Label: "Next Bookmark", Shortcut: "F2", Default: "F2"},
		{Action: "prev-bookmark", Label: "Previous Bookmark", Shortcut: "Shift+F2", Default: "Shift+F2"},
		{Action: "clear-bookmarks", Label: "Clear All Bookmarks", Shortcut: "", Default: ""},
		{Action: "remove-bookmarked-lines", Label: "Remove Bookmarked Lines", Shortcut: "", Default: ""},
		{Action: "copy-bookmarked-lines", Label: "Copy Bookmarked Lines", Shortcut: "", Default: ""},
		{Action: "cut-bookmarked-lines", Label: "Cut Bookmarked Lines", Shortcut: "", Default: ""},
		{Action: "paste-bookmarked-lines", Label: "Paste Bookmarked Lines", Shortcut: "", Default: ""},
		{Action: "hide-lines", Label: "Hide Selected Lines", Shortcut: "", Default: ""},
		{Action: "show-all-lines", Label: "Show All Lines", Shortcut: "", Default: ""},
		{Action: "toggle-document-map", Label: "Document Map", Shortcut: "", Default: ""},
		{Action: "show-whitespace", Label: "Show Whitespace", Shortcut: "", Default: ""},
		{Action: "show-end-of-line", Label: "Show End of Line", Shortcut: "", Default: ""},
		{Action: "show-indent-guide", Label: "Show Indent Guide", Shortcut: "", Default: ""},
		{Action: "show-line-numbers", Label: "Show Line Numbers", Shortcut: "", Default: ""},
		{Action: "toggle-word-wrap", Label: "Word Wrap", Shortcut: "", Default: ""},
		{Action: "zoom-in", Label: "Zoom In", Shortcut: "", Default: ""},
		{Action: "zoom-out", Label: "Zoom Out", Shortcut: "", Default: ""},
		{Action: "restore-zoom", Label: "Restore Default Zoom", Shortcut: "", Default: ""},
		{Action: "toggle-full-screen", Label: "Toggle Full Screen", Shortcut: "F11", Default: "F11"},
		{Action: "always-on-top", Label: "Always on Top", Shortcut: "", Default: ""},
		{Action: "save-all", Label: "Save All", Shortcut: "Ctrl+Shift+S", Default: "Ctrl+Shift+S"},
		{Action: "save-as", Label: "Save As", Shortcut: "Ctrl+Alt+S", Default: "Ctrl+Alt+S"},
		{Action: "close", Label: "Close", Shortcut: "Ctrl+W", Default: "Ctrl+W"},
		{Action: "reload", Label: "Reload from Disk", Shortcut: "", Default: ""},
		{Action: "replace-all", Label: "Replace All", Shortcut: "", Default: ""},
		{Action: "close-all", Label: "Close All", Shortcut: "", Default: ""},
		{Action: "close-others", Label: "Close Others", Shortcut: "", Default: ""},
		{Action: "close-left", Label: "Close to the Left", Shortcut: "", Default: ""},
		{Action: "close-right", Label: "Close to the Right", Shortcut: "", Default: ""},
		{Action: "clear-recent-files", Label: "Empty Recent Files List", Shortcut: "", Default: ""},
		{Action: "inverse-bookmark", Label: "Inverse Bookmark", Shortcut: "", Default: ""},
		{Action: "synchronize-scrolling", Label: "Synchronize Scrolling", Shortcut: "", Default: ""},
		{Action: "next-tab", Label: "Next Tab", Shortcut: "Ctrl+Tab", Default: "Ctrl+Tab"},
		{Action: "previous-tab", Label: "Previous Tab", Shortcut: "Ctrl+Shift+Tab", Default: "Ctrl+Shift+Tab"},
		{Action: "start-macro-recording", Label: "Start Recording", Shortcut: "Ctrl+Shift+R", Default: "Ctrl+Shift+R"},
		{Action: "stop-macro-recording", Label: "Stop Recording", Shortcut: "", Default: ""},
		{Action: "play-macro", Label: "Playback", Shortcut: "Ctrl+Shift+P", Default: "Ctrl+Shift+P"},
		{Action: "hex-view", Label: "Open Hex View", Shortcut: "", Default: ""},
	}
}

// NewManager returns a Manager preloaded with the shipped defaults.
func NewManager() *Manager {
	m := &Manager{bindings: make(map[string]*Binding)}
	for _, b := range DefaultBindings() {
		b := b
		b.Shortcut = NormalizeShortcut(b.Shortcut)
		b.Default = NormalizeShortcut(b.Default)
		m.bindings[b.Action] = &b
		m.order = append(m.order, b.Action)
	}
	return m
}

// NormalizeShortcut canonicalizes a combination so equivalent spellings
// compare equal: surrounding space is trimmed, tokens split on "+",
// modifiers sort into Ctrl+Alt+Shift+Meta order ahead of the key, and
// everything uppercases. "shift+ctrl+f" and "Ctrl+Shift+F" are the same
// shortcut. An empty input normalizes to "" (unbound).
func NormalizeShortcut(shortcut string) string {
	shortcut = strings.TrimSpace(shortcut)
	if shortcut == "" {
		return ""
	}
	rank := map[string]int{"CTRL": 0, "ALT": 1, "SHIFT": 2, "META": 3, "WIN": 3}
	var mods []string
	key := ""
	for _, tok := range strings.Split(shortcut, "+") {
		tok = strings.ToUpper(strings.TrimSpace(tok))
		if tok == "" {
			continue
		}
		if _, ok := rank[tok]; ok {
			mods = append(mods, tok)
			continue
		}
		key = tok
	}
	sort.SliceStable(mods, func(i, j int) bool { return rank[mods[i]] < rank[mods[j]] })
	if key == "" {
		return strings.Join(mods, "+")
	}
	if len(mods) == 0 {
		return key
	}
	return strings.Join(mods, "+") + "+" + key
}

// Shortcut reports the current combination for action.
func (m *Manager) Shortcut(action string) (string, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	b, ok := m.bindings[action]
	if !ok {
		return "", false
	}
	return b.Shortcut, true
}

// SetShortcut reassigns action's combination, normalizing the spelling
// first. Unknown actions are an error; conflicts are allowed but remain
// visible through Conflicts so the mapper can warn instead of shadowing.
func (m *Manager) SetShortcut(action, shortcut string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	b, ok := m.bindings[action]
	if !ok {
		return fmt.Errorf("keybindings: unknown action %q", action)
	}
	b.Shortcut = NormalizeShortcut(shortcut)
	return nil
}

// ResetAction restores one action's shipped combination.
func (m *Manager) ResetAction(action string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	b, ok := m.bindings[action]
	if !ok {
		return fmt.Errorf("keybindings: unknown action %q", action)
	}
	b.Shortcut = b.Default
	return nil
}

// ResetAll restores every shipped combination.
func (m *Manager) ResetAll() {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, b := range m.bindings {
		b.Shortcut = b.Default
	}
}

// List returns every binding in shipped order; mutating the result never
// disturbs the manager.
func (m *Manager) List() []Binding {
	m.mu.RLock()
	defer m.mu.RUnlock()
	out := make([]Binding, 0, len(m.order))
	for _, action := range m.order {
		out = append(out, *m.bindings[action])
	}
	return out
}

// Conflicts maps each combination claimed by more than one action to
// those action IDs in sorted order, so the mapper can warn before the
// user loses a binding. Unbound actions ("") never conflict.
func (m *Manager) Conflicts() map[string][]string {
	m.mu.RLock()
	defer m.mu.RUnlock()
	byShortcut := make(map[string][]string)
	for action, b := range m.bindings {
		if b.Shortcut == "" {
			continue
		}
		byShortcut[b.Shortcut] = append(byShortcut[b.Shortcut], action)
	}
	conflicts := make(map[string][]string)
	for shortcut, actions := range byShortcut {
		if len(actions) > 1 {
			sort.Strings(actions)
			conflicts[shortcut] = actions
		}
	}
	return conflicts
}
