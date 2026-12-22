package search

import (
	"testing"
)

func TestReplaceAllPlain(t *testing.T) {
	e := NewEngine()
	out, n, err := e.ReplaceAll("cat cats cat", "cat", "dog", SearchFlags{})
	if err != nil || out != "dog dogs dog" || n != 3 {
		t.Fatalf("plain replace failed, got %q,%d,%v", out, n, err)
	}
	out, n, err = e.ReplaceAll("cat cats cat", "cat", "dog", SearchFlags{WholeWord: true})
	if err != nil || out != "dog cats dog" || n != 2 {
		t.Fatalf("whole-word replace failed, got %q,%d,%v", out, n, err)
	}
	out, n, err = e.ReplaceAll("Cat cat CAT", "cat", "dog", SearchFlags{MatchCase: true})
	if err != nil || out != "Cat dog CAT" || n != 1 {
		t.Fatalf("case-sensitive replace failed, got %q,%d,%v", out, n, err)
	}
	out, n, err = e.ReplaceAll("Cat cat CAT", "cat", "dog", SearchFlags{})
	if err != nil || out != "dog dog dog" || n != 3 {
		t.Fatalf("case-insensitive replace failed, got %q,%d,%v", out, n, err)
	}
	out, n, err = e.ReplaceAll("nothing here", "zzz", "dog", SearchFlags{})
	if err != nil || out != "nothing here" || n != 0 {
		t.Fatalf("no-match replace should be identity, got %q,%d,%v", out, n, err)
	}
	out, n, err = e.ReplaceAll("abc", "", "dog", SearchFlags{})
	if err != nil || out != "abc" || n != 0 {
		t.Fatalf("empty pattern should replace nothing, got %q,%d,%v", out, n, err)
	}
}

func TestReplaceAllRegex(t *testing.T) {
	e := NewEngine()
	out, n, err := e.ReplaceAll("a1b22c333", `[0-9]+`, "#", SearchFlags{Regex: true})
	if err != nil || out != "a#b#c#" || n != 3 {
		t.Fatalf("regex replace failed, got %q,%d,%v", out, n, err)
	}
	// Replacement stays literal: `$` is never expanded.
	out, n, err = e.ReplaceAll("aaa", "a", "$1", SearchFlags{Regex: true})
	if err != nil || out != "$1$1$1" || n != 3 {
		t.Fatalf("replacement should stay literal, got %q,%d,%v", out, n, err)
	}
	// Zero-length matches terminate with one insertion per position.
	out, n, err = e.ReplaceAll("ab", "x*", "-", SearchFlags{Regex: true})
	if err != nil || out != "-a-b-" || n != 3 {
		t.Fatalf("zero-length replace failed, got %q,%d,%v", out, n, err)
	}
	out, n, err = e.ReplaceAll("Cat CAT", "cat", "dog", SearchFlags{Regex: true})
	if err != nil || out != "dog dog" || n != 2 {
		t.Fatalf("case-insensitive regex failed, got %q,%d,%v", out, n, err)
	}
	if _, _, err = e.ReplaceAll("abc", "([", "dog", SearchFlags{Regex: true}); err == nil {
		t.Fatalf("invalid regex should fail")
	}
	out, n, err = e.ReplaceAll("cat dog concatenate dogma", `cat|dog`, "#", SearchFlags{Regex: true, WholeWord: true})
	if err != nil || out != "# # concatenate dogma" || n != 2 {
		t.Fatalf("whole-word alternation replace failed, got %q,%d,%v", out, n, err)
	}
}
