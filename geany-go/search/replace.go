package search

import (
	"regexp"
	"strings"
)

// ReplaceAll substitutes every non-overlapping occurrence of pattern with
// the literal replacement and reports how many substitutions ran,
// mirroring Notepad++ "Replace All" with its replacement count. Flag
// handling (MatchCase/WholeWord/Regex) matches FindNext so replacing
// exactly what the user found. An empty pattern replaces nothing; an
// invalid regex aborts with the compile error. The replacement is always
// literal: `$` sequences are never expanded, in either mode.
func (e *Engine) ReplaceAll(text string, pattern string, replacement string, flags SearchFlags) (string, int, error) {
	if pattern == "" {
		return text, 0, nil
	}
	if flags.Regex {
		return regexReplaceAll(pattern, text, replacement, flags)
	}
	out, n := plainReplaceAll(text, pattern, replacement, flags)
	return out, n, nil
}

// plainReplaceAll walks non-overlapping plain matches, honoring MatchCase
// and WholeWord, and splices the literal replacement into the original
// text. A whole-word miss emits one byte and resumes right after it so
// overlapping candidates still get examined.
func plainReplaceAll(text, pattern, replacement string, flags SearchFlags) (string, int) {
	pat := pattern
	hay := text
	if !flags.MatchCase {
		hay = strings.ToLower(text)
		pat = strings.ToLower(pattern)
	}
	var sb strings.Builder
	count := 0
	pos := 0
	for pos <= len(text)-len(pattern) {
		rel := strings.Index(hay[pos:], pat)
		if rel == -1 {
			break
		}
		start := pos + rel
		end := start + len(pattern)
		if flags.WholeWord && !isWholeWordMatch(text, start, end) {
			sb.WriteString(text[pos : start+1])
			pos = start + 1
			continue
		}
		sb.WriteString(text[pos:start])
		sb.WriteString(replacement)
		count++
		pos = end
	}
	sb.WriteString(text[pos:])
	return sb.String(), count
}

// regexReplaceAll compiles with the same case/word handling as FindNext,
// substitutes literally (no `$` expansion), and counts every match the
// pattern reports, including zero-length ones.
func regexReplaceAll(pattern, text, replacement string, flags SearchFlags) (string, int, error) {
	prefix := ""
	if !flags.MatchCase {
		prefix = "(?i)"
	}
	// Non-capturing group keeps alternations scoped inside the word
	// boundaries (mirrors Engine.regexSearch).
	if flags.WholeWord {
		pattern = `\b(?:` + pattern + `)\b`
	}
	re, err := regexp.Compile(prefix + pattern)
	if err != nil {
		return text, 0, err
	}
	out := re.ReplaceAllLiteralString(text, replacement)
	return out, len(re.FindAllStringIndex(text, -1)), nil
}
