package ui

import (
	"testing"

	"github.com/geany/geany-go/editor"
)

func sameScript() []editor.DiffLine {
	return editor.DiffLines([]string{"a", "b"}, []string{"a", "b"})
}

func diffScript() []editor.DiffLine {
	return editor.DiffLines([]string{"a", "b"}, []string{"a", "x"})
}

func TestCompareViewNilSafe(t *testing.T) {
	var v *CompareView
	if v.Rows() != nil || v.Changed() != nil {
		t.Fatal("nil view must report no rows")
	}
	if v.IsVisible() {
		t.Fatal("nil view must probe hidden")
	}
	if !v.IsClean() {
		t.Fatal("nil view must probe clean")
	}
	if _, ok := v.Current(); ok {
		t.Fatal("nil view must report no current row")
	}
	if v.Next() || v.Previous() {
		t.Fatal("nil view must not navigate")
	}
	v.Show(diffScript()) // must not panic
	v.Hide()             // must not panic
}

func TestCompareViewShowHide(t *testing.T) {
	v := NewCompareView()
	if v.IsVisible() {
		t.Fatal("fresh view must start hidden")
	}
	if _, ok := v.Current(); ok {
		t.Fatal("fresh view must hold no cursor")
	}
	v.Show(nil)
	if !v.IsVisible() || !v.IsClean() || v.Rows() != nil {
		t.Fatalf("nil Show must open an empty clean view: %v %v %v", v.IsVisible(), v.IsClean(), v.Rows())
	}
	if _, ok := v.Current(); ok {
		t.Fatal("empty view must hold no current row")
	}
	if v.Next() || v.Previous() {
		t.Fatal("empty view must not navigate")
	}
	v.Hide()
	if v.IsVisible() || v.Rows() != nil {
		t.Fatal("Hide must close and drop the script")
	}
}

func TestCompareViewRoundtrip(t *testing.T) {
	v := NewCompareView()
	script := diffScript()
	v.Show(script)
	if !v.IsVisible() || v.IsClean() {
		t.Fatal("differing Show must open a dirty view")
	}
	// The stored script is verbatim: Same a, Del b, Add x.
	rows := v.Rows()
	if len(rows) != 3 || rows[0].Op != editor.DiffSame || rows[1].Op != editor.DiffDel || rows[1].Text != "b" || rows[2].Op != editor.DiffAdd || rows[2].Text != "x" {
		t.Fatalf("stored script wrong: %+v", rows)
	}
	// The input alias and the returned copy are both isolated.
	script[1].Text = "mutated"
	rows[2].Text = "mutated"
	if again := v.Rows(); again[1].Text != "b" || again[2].Text != "x" {
		t.Fatalf("stored script must survive caller mutation: %+v", again)
	}
	if changed := v.Changed(); len(changed) != 2 {
		t.Fatalf("changed subset wrong: %+v", changed)
	}
	// Cursor parks on the first change and walks fail-closed at both ends.
	cur, ok := v.Current()
	if !ok || cur.Op != editor.DiffDel || cur.Text != "b" {
		t.Fatalf("cursor must park on Del b: %+v, %v", cur, ok)
	}
	if !v.Next() {
		t.Fatal("Next must step to the second change")
	}
	if cur, _ := v.Current(); cur.Op != editor.DiffAdd || cur.Text != "x" {
		t.Fatalf("cursor must land on Add x: %+v", cur)
	}
	if v.Next() {
		t.Fatal("Next at the last change must miss with the cursor parked")
	}
	if cur, _ := v.Current(); cur.Text != "x" {
		t.Fatalf("failed Next must park the cursor: %+v", cur)
	}
	if !v.Previous() {
		t.Fatal("Previous must step back to the first change")
	}
	if cur, _ := v.Current(); cur.Text != "b" {
		t.Fatalf("cursor must return to Del b: %+v", cur)
	}
	if v.Previous() {
		t.Fatal("Previous at the first change must miss with the cursor parked")
	}
	// A fresh Show replaces the script and re-parks the cursor.
	v.Show(sameScript())
	if !v.IsClean() || len(v.Rows()) != 2 {
		t.Fatalf("identical Show must reset to a clean script: %+v", v.Rows())
	}
	if _, ok := v.Current(); ok {
		t.Fatal("identical script must hold no cursor")
	}
	v.Hide()
	if v.IsVisible() || v.Rows() != nil {
		t.Fatal("Hide must close and drop the script")
	}
	if _, ok := v.Current(); ok {
		t.Fatal("hidden view must hold no cursor")
	}
}
