package utils

import (
	"testing"
)

func TestIsEmpty(t *testing.T) {
	if !IsEmpty("") {
		t.Error("Expected true for empty string")
	}
	if !IsEmpty("   \t\n") {
		t.Error("Expected true for whitespace string")
	}
	if IsEmpty("text") {
		t.Error("Expected false for non-empty string")
	}
}

func TestStrReplace(t *testing.T) {
	res := StrReplace("hello world", "world", "geany")
	if res != "hello geany" {
		t.Errorf("Expected 'hello geany', got '%s'", res)
	}
}

func TestCapitalize(t *testing.T) {
	if res := Capitalize("gEaNy"); res != "Geany" {
		t.Errorf("Expected 'Geany', got '%s'", res)
	}
}

func TestInitials(t *testing.T) {
	for _, tc := range []struct{ in, want string }{
		{"Jean-Luc Picard", "JP"},
		{"Ada Lovelace", "AL"},
		{"  Grace   Hopper  ", "GH"},
		{"Plato", "P"},
		{"", ""},
		{"   ", ""},
		{"Émilie du Châtelet", "ÉdC"},
		{"\xff\xfe", ""},
	} {
		if got := Initials(tc.in); got != tc.want {
			t.Errorf("Initials(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

func TestCommonPrefix(t *testing.T) {
	for _, tc := range []struct {
		in   []string
		want string
	}{
		{nil, ""},
		{[]string{}, ""},
		{[]string{"alone"}, "alone"},
		{[]string{"flower", "flow", "flight"}, "fl"},
		{[]string{"dog", "car"}, ""},
		{[]string{"", "abc"}, ""},
		{[]string{"abc", "abc"}, "abc"},
		{[]string{"interspecies", "interstellar", "interstate"}, "inters"},
		{[]string{"prefix", "preface", "prevent"}, "pre"},
	} {
		if got := CommonPrefix(tc.in); got != tc.want {
			t.Errorf("CommonPrefix(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

func TestMiddleTruncate(t *testing.T) {
	for _, tc := range []struct{ in string; length int; want string }{
		{"abcdefghij", 5, "ab…ij"},
		{"abcdefghij", 4, "a…ij"},
		{"abcdefghij", 6, "ab…hij"},
		{"abcdefghij", 10, "abcdefghij"},
		{"abc", 5, "abc"},
		{"", 5, ""},
		{"abcdefghij", 2, "abcdefghij"},
		{"abcdefghij", 0, "abcdefghij"},
		{"abcdefghij", -1, "abcdefghij"},
		{"héllo wörld", 5, "hé…ld"},
		{"\xff\xfe", 5, "\xff\xfe"},
	} {
		if got := MiddleTruncate(tc.in, tc.length); got != tc.want {
			t.Errorf("MiddleTruncate(%q, %d) = %q, want %q", tc.in, tc.length, got, tc.want)
		}
	}
}
