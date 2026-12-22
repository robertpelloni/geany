package ui

import (
	"testing"

	"github.com/geany/geany-go/search"
)

func TestFindDialogSubmitHistory(t *testing.T) {
	d := &FindDialog{}
	if got := d.History(); len(got) != 0 {
		t.Fatalf("fresh dialog must have no history: %v", got)
	}
	d.SubmitPattern("ab")
	d.SubmitPattern("cd")
	d.SubmitPattern("ab") // re-submit moves to head, no duplicate
	if got, want := d.History(), []string{"ab", "cd"}; len(got) != 2 || got[0] != want[0] || got[1] != want[1] {
		t.Fatalf("history must dedup with most-recent first: %v", got)
	}
	if d.Pattern != "ab" {
		t.Fatalf("current pattern must track submits: %q", d.Pattern)
	}
	// Empty submits update the field but enter no history.
	d.SubmitPattern("")
	if d.Pattern != "" {
		t.Fatalf("empty submit must clear the field: %q", d.Pattern)
	}
	if got := d.History(); len(got) != 2 {
		t.Fatalf("empty submit must not enter history: %v", got)
	}
	// History caps at MaxFindHistory and callers cannot mutate through it.
	for i := 0; i < MaxFindHistory+5; i++ {
		d.SubmitPattern(string(rune('a' + i%26)) + string(rune('0'+i/26)))
	}
	if got := d.History(); len(got) != MaxFindHistory {
		t.Fatalf("history must cap at %d: %d", MaxFindHistory, len(got))
	}
	got := d.History()
	got[0] = "mutated"
	if again := d.History(); again[0] == "mutated" {
		t.Fatal("history copies must isolate dialog state")
	}
	// Clear empties history but keeps the current pattern.
	d.ClearHistory()
	if got := d.History(); len(got) != 0 {
		t.Fatalf("clear must empty history: %v", got)
	}
	// Nil receivers stay safe.
	var nilDlg *FindDialog
	nilDlg.SubmitPattern("x") // must not panic
	nilDlg.ClearHistory()     // must not panic
	if nilDlg.History() != nil {
		t.Fatal("nil history must read nil")
	}
	// Flags ride along untouched by pattern traffic.
	d.Flags = search.SearchFlags{MatchCase: true, Regex: true}
	d.SubmitPattern("re.*")
	if d.Flags != (search.SearchFlags{MatchCase: true, Regex: true}) {
		t.Fatalf("submits must not touch flags: %+v", d.Flags)
	}
	if d.Pattern != "re.*" || d.History()[0] != "re.*" {
		t.Fatalf("pattern and history must track: %q %v", d.Pattern, d.History())
	}
	// Directory and extension filter ride along as plain dialog state.
	if d.Directory != "" || d.Extensions != nil {
		t.Fatalf("fresh dialog must have no directory or filter: %q %v", d.Directory, d.Extensions)
	}
	d.Directory = "/root"
	d.Extensions = []string{".go", ".md"}
	d.SubmitPattern("x")
	if d.Directory != "/root" || len(d.Extensions) != 2 {
		t.Fatalf("submits must not touch directory or filter: %q %v", d.Directory, d.Extensions)
	}
}
