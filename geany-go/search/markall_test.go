package search

import "testing"

func TestFindAllPlain(t *testing.T) {
	engine := NewEngine()
	// Trace offsets in "foo bar foo baz foo": foo at 0-3, 8-11, 16-19.
	matches, err := engine.FindAll("foo bar foo baz foo", "foo", SearchFlags{MatchCase: true})
	if err != nil {
		t.Fatalf("FindAll failed: %v", err)
	}
	if len(matches) != 3 {
		t.Fatalf("expected 3 matches, got %+v", matches)
	}
	for i, want := range []int{0, 8, 16} {
		if matches[i].Start != want || matches[i].End != want+3 || matches[i].Text != "foo" {
			t.Fatalf("match %d wrong, got %+v", i, matches[i])
		}
	}
}

func TestFindAllWholeWord(t *testing.T) {
	engine := NewEngine()
	matches, err := engine.FindAll("afoo foo foobar", "foo", SearchFlags{MatchCase: true, WholeWord: true})
	if err != nil {
		t.Fatalf("FindAll failed: %v", err)
	}
	if len(matches) != 1 || matches[0].Start != 5 {
		t.Fatalf("expected single whole-word match at 5, got %+v", matches)
	}
}

func TestFindAllRegex(t *testing.T) {
	engine := NewEngine()
	matches, err := engine.FindAll("ab12cd34", `\d+`, SearchFlags{Regex: true})
	if err != nil {
		t.Fatalf("FindAll failed: %v", err)
	}
	if len(matches) != 2 || matches[0].Text != "12" || matches[1].Text != "34" {
		t.Fatalf("expected [12 34], got %+v", matches)
	}
	if matches[0].Start != 2 || matches[1].Start != 6 {
		t.Fatalf("wrong offsets, got %+v", matches)
	}
}

func TestFindAllEmptyPattern(t *testing.T) {
	engine := NewEngine()
	matches, err := engine.FindAll("some text", "", SearchFlags{})
	if err != nil || len(matches) != 0 {
		t.Fatalf("empty pattern must yield no matches without error, got %+v, %v", matches, err)
	}
}

func TestFindAllBadRegex(t *testing.T) {
	engine := NewEngine()
	if _, err := engine.FindAll("some text", "[", SearchFlags{Regex: true}); err == nil {
		t.Fatalf("expected regex compile error")
	}
}

func TestFindAllZeroLengthTerminates(t *testing.T) {
	engine := NewEngine()
	// Trace on "ab": empty match at 0 -> step to 1, empty match at 1 ->
	// step to 2, FindNext(2) is out of bounds -> stop. Two matches, no hang.
	matches, err := engine.FindAll("ab", "x*", SearchFlags{Regex: true})
	if err != nil {
		t.Fatalf("FindAll failed: %v", err)
	}
	if len(matches) != 2 {
		t.Fatalf("expected 2 zero-length matches, got %+v", matches)
	}
}

func TestFindMarkedLines(t *testing.T) {
	engine := NewEngine()
	lines := []string{"foo one", "nothing here", "two foo foo"}
	// Trace: line 1 matches, line 2 does not, line 3 matches -> [1 3].
	marked, err := engine.FindMarkedLines(lines, "foo", SearchFlags{MatchCase: true})
	if err != nil {
		t.Fatalf("FindMarkedLines failed: %v", err)
	}
	if len(marked) != 2 || marked[0] != 1 || marked[1] != 3 {
		t.Fatalf("expected [1 3], got %v", marked)
	}
	marked, err = engine.FindMarkedLines(lines, "FOO", SearchFlags{MatchCase: false})
	if err != nil || len(marked) != 2 {
		t.Fatalf("case-insensitive marked lines failed, got %v, %v", marked, err)
	}
	marked, err = engine.FindMarkedLines(lines, "absent", SearchFlags{})
	if err != nil || len(marked) != 0 {
		t.Fatalf("expected no marked lines, got %v, %v", marked, err)
	}
	if _, err := engine.FindMarkedLines(lines, "[", SearchFlags{Regex: true}); err == nil {
		t.Fatalf("expected regex compile error")
	}
}

func TestBookmarkMarkedLines(t *testing.T) {
	engine := NewEngine()
	lines := []string{"foo one", "nothing here", "two foo foo"}
	// Trace: marked [1 3]; each toggle flips that fake-bookmark entry on.
	bookmarks := map[int]bool{}
	toggle := func(line int) bool {
		bookmarks[line] = !bookmarks[line]
		return bookmarks[line]
	}
	marked, err := engine.BookmarkMarkedLines(lines, "foo", SearchFlags{MatchCase: true}, toggle)
	if err != nil {
		t.Fatalf("BookmarkMarkedLines failed: %v", err)
	}
	if len(marked) != 2 || marked[0] != 1 || marked[1] != 3 {
		t.Fatalf("expected [1 3], got %v", marked)
	}
	if !bookmarks[1] || !bookmarks[3] || bookmarks[2] {
		t.Fatalf("toggle ran on wrong lines: %v", bookmarks)
	}
	// Marking again unmarks: ToggleBookmark semantics flow straight through.
	if _, err := engine.BookmarkMarkedLines(lines, "foo", SearchFlags{MatchCase: true}, toggle); err != nil {
		t.Fatalf("second mark failed: %v", err)
	}
	if bookmarks[1] || bookmarks[3] {
		t.Fatalf("second mark must unmark, got %v", bookmarks)
	}
}

func TestBookmarkMarkedLinesNilToggle(t *testing.T) {
	engine := NewEngine()
	lines := []string{"foo one", "nothing here"}
	// Trace: resolves [1] with no toggle to run; must not panic.
	marked, err := engine.BookmarkMarkedLines(lines, "foo", SearchFlags{MatchCase: true}, nil)
	if err != nil || len(marked) != 1 || marked[0] != 1 {
		t.Fatalf("nil toggle must still resolve [1], got %v, %v", marked, err)
	}
}

func TestBookmarkMarkedLinesErrorsFirst(t *testing.T) {
	engine := NewEngine()
	lines := []string{"foo one"}
	ran := false
	toggle := func(line int) bool {
		ran = true
		return true
	}
	if _, err := engine.BookmarkMarkedLines(lines, "[", SearchFlags{Regex: true}, toggle); err == nil {
		t.Fatalf("expected regex compile error")
	}
	if ran {
		t.Fatalf("failed mark must not toggle anything")
	}
	if _, err := engine.BookmarkMarkedLines(lines, "", SearchFlags{}, toggle); err != nil {
		t.Fatalf("empty pattern must not error, got %v", err)
	}
	if ran {
		t.Fatalf("empty pattern must not toggle anything")
	}
}
