package utils

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

// IsEmpty checks if a string is empty or contains only whitespace.
// This is a common utility function in C/Geany that is safer and more robust in Go.
func IsEmpty(s string) bool {
	return strings.TrimSpace(s) == ""
}

// StrReplace replaces all occurrences of search in subject with replace.
// Go's strings.ReplaceAll handles this natively, but this wrapper maintains API similarity if needed.
func StrReplace(subject, search, replace string) string {
	return strings.ReplaceAll(subject, search, replace)
}

// Capitalize capitalizes the first letter of a string and lowercases the rest.
func Capitalize(s string) string {
	if s == "" {
		return ""
	}
	r := []rune(s)
	r[0] = unicode.ToUpper(r[0])
	for i := 1; i < len(r); i++ {
		r[i] = unicode.ToLower(r[i])
	}
	return string(r)
}

// ellipsis is the single-character delimiter MiddleTruncate splices
// into shortened strings (U+2026, like the C original).
const ellipsis = "…"

// Initials ports utils_get_initials: the first rune of each
// whitespace-separated word ("Jean-Luc Picard" → "JP"; hyphens do not
// split, leading/trailing/repeated whitespace is ignored). The C
// version NFC-normalizes first and returns NULL for invalid UTF-8;
// normalization needs x/text outside stdlib, and decomposed input
// keeps its base letter as the initial either way, so this port works
// directly on runes — with invalid input mapping to "" since Go has no
// NULL string.
func Initials(name string) string {
	if !utf8.ValidString(name) {
		return ""
	}
	var b strings.Builder
	for _, field := range strings.Fields(name) {
		r, _ := utf8.DecodeRuneInString(field)
		b.WriteRune(r)
	}
	return b.String()
}

// CommonPrefix ports utils_strv_find_common_prefix: the longest byte
// prefix shared by every string ("flower","flow","flight" → "fl").
// Like the C loop it compares byte-by-byte, so a multibyte rune can
// split mid-character exactly as g_strndup would; an empty list (C
// NULL) maps to "". A nil element behaves like an empty string and
// collapses the prefix.
func CommonPrefix(strs []string) string {
	if len(strs) == 0 {
		return ""
	}
	first := strs[0]
	for i := 0; i < len(first); i++ {
		for _, s := range strs[1:] {
			if i >= len(s) || s[i] != first[i] {
				return first[:i]
			}
		}
	}
	return first
}

// MiddleTruncate ports utils_str_middle_truncate (taken from Gedit):
// strings longer than length runes keep their head and tail around
// one ellipsis, so tab titles and paths stay recognizable at a fixed
// width. Counting is in runes, like the C g_utf8 path. Edge mapping:
// a target shorter than delimiter+2, an already-short string, and
// (unlike C, which returns NULL) invalid UTF-8 or empty input all
// yield the input unchanged, since Go has no NULL string.
func MiddleTruncate(s string, length int) string {
	const minLength = 2 + 1 // one kept rune per side plus the delimiter
	if length < minLength {
		return s
	}
	if !utf8.ValidString(s) {
		return s
	}
	r := []rune(s)
	if len(r) <= length {
		return s
	}
	left := (length - 1) / 2
	right := len(r) - length + left + 1
	return string(r[:left]) + ellipsis + string(r[right:])
}
