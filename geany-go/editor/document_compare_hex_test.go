package editor

import (
	"strings"
	"testing"
)

func TestDiffLinesIdentical(t *testing.T) {
	rows := DiffLines([]string{"a", "b"}, []string{"a", "b"})
	if len(rows) != 2 || !DiffClean(rows) {
		t.Fatalf("identical inputs must diff clean, got %+v", rows)
	}
	for i, r := range rows {
		if r.Op != DiffSame || r.AIndex != i || r.BIndex != i {
			t.Fatalf("row %d must carry both indexes, got %+v", i, r)
		}
	}
}

func TestDiffLinesAddDeleteChange(t *testing.T) {
	a := []string{"keep", "old", "tail"}
	b := []string{"keep", "new", "tail", "extra"}
	rows := DiffLines(a, b)
	if DiffClean(rows) {
		t.Fatalf("changed inputs must not diff clean")
	}
	changed := DiffChanged(rows)
	if len(changed) != 3 {
		t.Fatalf("expected 3 changed rows (del old, add new, add extra), got %+v", changed)
	}
	if changed[0].Op != DiffDel || changed[0].Text != "old" || changed[0].AIndex != 1 {
		t.Fatalf("first change must delete a[1], got %+v", changed[0])
	}
	if changed[1].Op != DiffAdd || changed[1].Text != "new" || changed[1].BIndex != 1 {
		t.Fatalf("second change must add b[1], got %+v", changed[1])
	}
	if changed[2].Op != DiffAdd || changed[2].Text != "extra" || changed[2].BIndex != 3 {
		t.Fatalf("third change must add b[3], got %+v", changed[2])
	}
}

func TestDiffLinesEmpty(t *testing.T) {
	if rows := DiffLines(nil, nil); len(rows) != 0 {
		t.Fatalf("two empty inputs must yield no rows, got %+v", rows)
	}
	rows := DiffLines(nil, []string{"x"})
	if len(rows) != 1 || rows[0].Op != DiffAdd {
		t.Fatalf("expected single addition, got %+v", rows)
	}
}

func TestDocumentDiffLinesDelegation(t *testing.T) {
	doc := NewDocument(1, "/tmp/cmp.txt", nil)
	rows := doc.DiffLines([]string{"a"}, []string{"a", "b"})
	if len(rows) != 2 || rows[1].Op != DiffAdd {
		t.Fatalf("document entry point must return the backend script, got %+v", rows)
	}
}

func TestHexViewRoundtrip(t *testing.T) {
	raw := []byte("Hi!")
	view := NewHexView(raw)
	raw[0] = 'X'
	if got, _ := view.ByteAt(0); got != 'H' {
		t.Fatalf("view must snapshot input, got %q", got)
	}
	if err := view.SetByte(1, 'o'); err != nil {
		t.Fatalf("SetByte failed: %v", err)
	}
	if got, _ := view.ByteAt(1); got != 'o' {
		t.Fatalf("byte write must read back, got %q", got)
	}
	if _, err := view.ByteAt(99); err == nil {
		t.Fatalf("out-of-range read must fail")
	}
	if err := view.SetByte(-1, 0); err == nil {
		t.Fatalf("out-of-range write must fail")
	}
	dump := view.Dump(16)
	if !strings.HasPrefix(dump, "00000000") || !strings.Contains(dump, "Ho!") {
		t.Fatalf("dump must carry offset and ASCII gutter, got:\n%s", dump)
	}
	if NewHexView(nil).Dump(16) != "" {
		t.Fatalf("empty view must dump empty string")
	}
}

func TestDocumentHexLifecycle(t *testing.T) {
	doc := NewDocument(2, "/tmp/hex.bin", nil)
	if _, ok := doc.HexViewHandle(); ok {
		t.Fatalf("new document must have no hex view")
	}
	raw := []byte{0x00, 0x41, 0xff}
	view := doc.OpenHexView(raw)
	raw[1] = 0x00
	if got, _ := view.ByteAt(1); got != 0x41 {
		t.Fatalf("opened view must snapshot document bytes, got %#x", got)
	}
	if _, ok := doc.HexViewHandle(); !ok {
		t.Fatalf("opened view must read back through the document")
	}
	doc.CloseHexView()
	if _, ok := doc.HexViewHandle(); ok {
		t.Fatalf("closed view must read back as absent")
	}
}
