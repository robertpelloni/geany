package search

import (
	"testing"
)

func TestPlainSearch(t *testing.T) {
	engine := NewEngine()
	text := "The quick brown fox jumps over the lazy dog."

	// Basic found
	res, err := engine.FindNext(text, "quick", 0, SearchFlags{MatchCase: true})
	if err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}
	if res == nil || res.Start != 4 || res.End != 9 {
		t.Errorf("Expected match at 4-9, got %v", res)
	}

	// Basic not found
	res, err = engine.FindNext(text, "cat", 0, SearchFlags{MatchCase: true})
	if err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}
	if res != nil {
		t.Errorf("Expected no match, got %v", res)
	}

	// Case insensitive
	res, err = engine.FindNext(text, "THE", 0, SearchFlags{MatchCase: false})
	if err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}
	if res == nil || res.Start != 0 || res.End != 3 {
		t.Errorf("Expected match at 0-3, got %v", res)
	}
}

func TestWholeWordSearch(t *testing.T) {
	engine := NewEngine()
	flags := SearchFlags{MatchCase: true, WholeWord: true}

	// Prev-char guard: "foo" inside "afoo" must be skipped, standalone "foo" found at 5.
	res, err := engine.FindNext("afoo foo", "foo", 0, flags)
	if err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}
	if res == nil || res.Start != 5 || res.End != 8 {
		t.Errorf("Expected whole-word match at 5-8, got %v", res)
	}

	// Next-char guard: "foo" inside "foobar" must be skipped.
	res, err = engine.FindNext("foobar foo", "foo", 0, flags)
	if err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}
	if res == nil || res.Start != 7 || res.End != 10 {
		t.Errorf("Expected whole-word match at 7-10, got %v", res)
	}

	// No standalone occurrence: nil.
	res, err = engine.FindNext("afoofoobar", "foo", 0, flags)
	if err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}
	if res != nil {
		t.Errorf("Expected no whole-word match, got %v", res)
	}
}

func TestRegexWholeWordAlternation(t *testing.T) {
	engine := NewEngine()
	text := "cat dog concatenate dogma cat"
	flags := SearchFlags{Regex: true, WholeWord: true}
	res, err := engine.FindNext(text, `cat|dog`, 0, flags)
	if err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}
	if res == nil || res.Text != "cat" || res.Start != 0 {
		t.Fatalf("first whole-word alternation match wrong, got %v", res)
	}
	all, err := engine.FindAll(text, `cat|dog`, flags)
	if err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}
	if len(all) != 3 || all[0].Text != "cat" || all[1].Text != "dog" || all[2].Text != "cat" {
		t.Fatalf("whole-word alternation should skip concatenate/dogma, got %v", all)
	}
}

func TestRegexSearch(t *testing.T) {
	engine := NewEngine()
	text := "The year is 2026 and AI is booming."

	res, err := engine.FindNext(text, `\d{4}`, 0, SearchFlags{Regex: true})
	if err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}
	if res == nil || res.Text != "2026" {
		t.Errorf("Expected match '2026', got %v", res)
	}
}
