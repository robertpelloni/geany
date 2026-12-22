package search

import (
	"unicode/utf8"
)

// FindAll locates every non-overlapping occurrence of pattern in text,
// mirroring the Notepad++ "Mark All" tab that lists all hits at once. It
// reuses FindNext so MatchCase/WholeWord/Regex semantics stay identical to
// single-step search. An empty pattern yields no matches; an invalid regex
// aborts with the compile error. Zero-length regex matches (e.g. "x*") are
// collected once per position and the scan advances one rune past them, so
// the loop always terminates.
func (e *Engine) FindAll(text string, pattern string, flags SearchFlags) ([]SearchResult, error) {
	if pattern == "" {
		return nil, nil
	}
	var out []SearchResult
	start := 0
	for start <= len(text) {
		res, err := e.FindNext(text, pattern, start, flags)
		if err != nil {
			return nil, err
		}
		if res == nil {
			break
		}
		out = append(out, *res)
		if res.End > start {
			start = res.End
			continue
		}
		// Zero-length match: step one rune forward so progress is
		// guaranteed even when the pattern matches the empty string.
		if start >= len(text) {
			break
		}
		_, w := utf8.DecodeRuneInString(text[start:])
		if w < 1 {
			w = 1
		}
		start += w
	}
	return out, nil
}

// FindMarkedLines returns the 1-based numbers of lines containing at least
// one match, in ascending order. This is the backend for the Notepad++
// "Bookmark line" checkbox in the Mark tab: callers toggle a bookmark on
// each returned line. Matching runs per line, so ^/$ regex anchors bind to
// line boundaries rather than whole-buffer boundaries; callers needing
// buffer-wide anchor semantics should use FindAll and map offsets to lines
// themselves.
func (e *Engine) FindMarkedLines(lines []string, pattern string, flags SearchFlags) ([]int, error) {
	if pattern == "" {
		return nil, nil
	}
	var marked []int
	for i, line := range lines {
		res, err := e.FindNext(line, pattern, 0, flags)
		if err != nil {
			return nil, err
		}
		if res != nil {
			marked = append(marked, i+1)
		}
	}
	return marked, nil
}

// BookmarkMarkedLines wires the Mark tab to the bookmark store: it resolves
// the marked lines and flips each one through toggle, then returns the
// marked lines. The toggle signature matches
// (*editor.Document).ToggleBookmark exactly, so callers wire it with one
// method value and no adapter. A nil toggle only resolves without marking,
// which lets previews reuse the same path. Errors from bad patterns return
// before any toggle runs, so a failed mark never half-marks the document.
func (e *Engine) BookmarkMarkedLines(lines []string, pattern string, flags SearchFlags, toggle func(int) bool) ([]int, error) {
	marked, err := e.FindMarkedLines(lines, pattern, flags)
	if err != nil {
		return nil, err
	}
	if toggle != nil {
		for _, line := range marked {
			toggle(line)
		}
	}
	return marked, nil
}
