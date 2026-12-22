package search

import (
	"regexp"
	"strings"
)

// SearchFlags define the options for a search operation.
// These map closely to Scintilla/Geany search flags.
type SearchFlags struct {
	MatchCase bool
	WholeWord bool
	Regex     bool
	// Backwards bool (handled by method selection usually, but kept for completeness)
}

// SearchResult represents a match found in the text.
type SearchResult struct {
	Start int
	End   int
	Text  string
}

// Engine provides robust text searching capabilities.
// This is the Go port of the core logic found in src/search.c
type Engine struct{}

// NewEngine initializes a new Search Engine.
func NewEngine() *Engine {
	return &Engine{}
}

// FindNext searches for 'pattern' within 'text' starting at 'startIndex'.
// It applies the rules specified in 'flags'.
func (e *Engine) FindNext(text string, pattern string, startIndex int, flags SearchFlags) (*SearchResult, error) {
	if startIndex < 0 || startIndex >= len(text) {
		return nil, nil // Out of bounds, no match
	}
	if pattern == "" {
		return nil, nil // Empty pattern, no match
	}

	searchContext := text[startIndex:]

	if flags.Regex {
		return e.regexSearch(searchContext, pattern, startIndex, flags)
	}

	return e.plainSearch(text, pattern, startIndex, flags)
}

func (e *Engine) plainSearch(fullText string, pattern string, offset int, flags SearchFlags) (*SearchResult, error) {
	pat := pattern
	lowered := fullText
	if !flags.MatchCase {
		lowered = strings.ToLower(fullText)
		pat = strings.ToLower(pattern)
	}

	searchPos := offset
	for searchPos <= len(fullText)-len(pattern) {
		rel := strings.Index(lowered[searchPos:], pat)
		if rel == -1 {
			return nil, nil // Not found
		}
		absoluteStart := searchPos + rel
		absoluteEnd := absoluteStart + len(pattern)

		// Whole word check against the full text so the
		// previous-character guard can actually fire.
		if flags.WholeWord && !isWholeWordMatch(fullText, absoluteStart, absoluteEnd) {
			searchPos = absoluteStart + 1
			continue
		}

		return &SearchResult{
			Start: absoluteStart,
			End:   absoluteEnd,
			Text:  fullText[absoluteStart:absoluteEnd],
		}, nil
	}

	return nil, nil // Not found
}

func (e *Engine) regexSearch(context string, pattern string, offset int, flags SearchFlags) (*SearchResult, error) {
	// Prepend case-insensitive flag if needed
	prefix := ""
	if !flags.MatchCase {
		prefix = "(?i)"
	}

	// Whole word boundaries for regex; the non-capturing group keeps
	// alternations and anchors scoped inside the boundaries so that
	// `cat|dog` becomes `\b(?:cat|dog)\b` instead of `\bcat|dog\b`.
	if flags.WholeWord {
		pattern = `\b(?:` + pattern + `)\b`
	}

	re, err := regexp.Compile(prefix + pattern)
	if err != nil {
		return nil, err // Invalid regex
	}

	loc := re.FindStringIndex(context)
	if loc == nil {
		return nil, nil // Not found
	}

	return &SearchResult{
		Start: offset + loc[0],
		End:   offset + loc[1],
		Text:  context[loc[0]:loc[1]],
	}, nil
}

// isWholeWordMatch performs a basic check to ensure characters surrounding a match are not alphanumeric.
// 'text' is the full original text; 'start' and 'end' are absolute indices into it.
func isWholeWordMatch(text string, start, end int) bool {
	if start > 0 {
		if isAlphanumeric(text[start-1]) {
			return false
		}
	}

	if end < len(text) {
		if isAlphanumeric(text[end]) {
			return false
		}
	}

	return true
}

func isAlphanumeric(c byte) bool {
	return (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9') || c == '_'
}
