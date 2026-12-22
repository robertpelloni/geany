package editor

import (
	"testing"
)

func TestThemeManagerBaseSetGet(t *testing.T) {
	m := NewThemeManager("")
	if m.ThemeName() != "Default" {
		t.Fatalf("empty name should default, got %q", m.ThemeName())
	}
	m.Rename("")
	if m.ThemeName() != "Default" {
		t.Fatalf("empty rename should be ignored, got %q", m.ThemeName())
	}
	m.Rename("Dark")
	if m.ThemeName() != "Dark" {
		t.Fatalf("rename failed, got %q", m.ThemeName())
	}
	m.SetStyle("", Style{Fore: "#fff"})
	if len(m.ListStyles()) != 0 {
		t.Fatalf("empty key should be ignored")
	}
	m.SetStyle("comment", Style{Fore: "#008800", FontSize: 10})
	got, ok := m.GetStyle("", "comment")
	if !ok || got.Fore != "#008800" || got.FontSize != 10 {
		t.Fatalf("base GetStyle failed, got %+v,%v", got, ok)
	}
	if _, ok := m.GetStyle("", "missing"); ok {
		t.Fatalf("missing key should report false")
	}
}

func TestThemeManagerFiletypeOverride(t *testing.T) {
	m := NewThemeManager("Light")
	m.SetStyle("keyword", Style{Fore: "#0000ff"})
	m.SetFiletypeStyle("", "keyword", Style{Fore: "#fff"})
	m.SetFiletypeStyle("go", "", Style{Fore: "#fff"})
	// Empty filetype/key writes are ignored: effective list stays base-only.
	if keys := m.ListEffectiveStyles("go"); len(keys) != 1 || keys[0] != "keyword" {
		t.Fatalf("ignored writes leaked, got %v", keys)
	}
	m.SetFiletypeStyle("go", "keyword", Style{Fore: "#ff0000", Bold: true})
	got, ok := m.GetStyle("go", "keyword")
	if !ok || got.Fore != "#ff0000" || !got.Bold {
		t.Fatalf("override should win, got %+v,%v", got, ok)
	}
	// Other filetypes still see the base row.
	got, ok = m.GetStyle("python", "keyword")
	if !ok || got.Fore != "#0000ff" {
		t.Fatalf("base fallback failed, got %+v,%v", got, ok)
	}
	// Override-only keys appear in the merged list, sorted.
	m.SetFiletypeStyle("go", "aaa-only", Style{Fore: "#111111"})
	keys := m.ListEffectiveStyles("go")
	if len(keys) != 2 || keys[0] != "aaa-only" || keys[1] != "keyword" {
		t.Fatalf("merged list wrong, got %v", keys)
	}
	m.ResetFiletype("go")
	if got, _ := m.GetStyle("go", "keyword"); got.Fore != "#0000ff" {
		t.Fatalf("ResetFiletype should reveal base, got %+v", got)
	}
	m.ResetFiletype("unknown") // no-op, must not panic
}

func TestThemeManagerIsFiletypeOverride(t *testing.T) {
	m := NewThemeManager("T")
	m.SetStyle("keyword", Style{Fore: "#0000ff"})
	if m.IsFiletypeOverride("go", "keyword") {
		t.Fatalf("base row is not an override")
	}
	if m.IsFiletypeOverride("", "keyword") || m.IsFiletypeOverride("go", "") {
		t.Fatalf("empty filetype/key should report false")
	}
	m.SetFiletypeStyle("go", "keyword", Style{Fore: "#ff0000"})
	if !m.IsFiletypeOverride("go", "keyword") {
		t.Fatalf("override should report true")
	}
	if m.IsFiletypeOverride("python", "keyword") {
		t.Fatalf("other filetypes should report false")
	}
	m.ResetFiletype("go")
	if m.IsFiletypeOverride("go", "keyword") {
		t.Fatalf("reset should clear the override badge")
	}
}

func TestThemeManagerResetAll(t *testing.T) {
	m := NewThemeManager("Keep")
	m.SetStyle("b", Style{Fore: "#2"})
	m.SetStyle("a", Style{Fore: "#1"})
	m.SetFiletypeStyle("go", "keyword", Style{Fore: "#3"})
	if keys := m.ListStyles(); len(keys) != 2 || keys[0] != "a" || keys[1] != "b" {
		t.Fatalf("sorted ListStyles wrong, got %v", keys)
	}
	m.ResetAll()
	if len(m.ListStyles()) != 0 {
		t.Fatalf("ResetAll should clear base")
	}
	if _, ok := m.GetStyle("go", "keyword"); ok {
		t.Fatalf("ResetAll should clear overrides")
	}
	if m.ThemeName() != "Keep" {
		t.Fatalf("ResetAll should keep name, got %q", m.ThemeName())
	}
}
