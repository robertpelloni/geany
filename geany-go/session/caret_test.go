package session

import (
	"testing"

	"github.com/geany/geany-go/editor"
)

// caretBackend is a Backend double holding text and a cursor offset.
// Only GetText, GetCursorPos, and SetCursorPos are exercised on the
// capture/restore paths, so the embedded interface stays nil.
type caretBackend struct {
	editor.Backend
	text   string
	cursor int
	setPos int
	set    bool
}

func (b *caretBackend) GetText() string   { return b.text }
func (b *caretBackend) GetCursorPos() int { return b.cursor }
func (b *caretBackend) SetCursorPos(pos int) {
	b.cursor = pos
	b.setPos = pos
	b.set = true
}

func TestCaretLineColTable(t *testing.T) {
	for _, tc := range []struct {
		text   string
		offset int
		line   int
		col    int
	}{
		{"hello", 0, 1, 1},
		{"hello", 5, 1, 6},
		{"a\nb\nc", 4, 3, 1},
		{"a\nb", 3, 2, 2},
		{"a\r\nb", 3, 2, 1},
		{"héllo\nwörld", 7, 2, 1},
		{"héllo\nwörld", 9, 2, 3},
		// Stale offsets clamp into the buffer.
		{"hi", 100, 1, 3},
		{"hi", -5, 1, 1},
		{"", 0, 1, 1},
	} {
		doc := editor.NewDocument(1, "t.txt", &caretBackend{text: tc.text, cursor: tc.offset})
		if line, col := CaretLineCol(doc); line != tc.line || col != tc.col {
			t.Fatalf("CaretLineCol(%q, %d) = (%d, %d), want (%d, %d)", tc.text, tc.offset, line, col, tc.line, tc.col)
		}
	}
	// Nil document and nil backend report the origin.
	if line, col := CaretLineCol(nil); line != 1 || col != 1 {
		t.Fatalf("nil doc must report origin: (%d, %d)", line, col)
	}
	bare := &editor.Document{}
	if line, col := CaretLineCol(bare); line != 1 || col != 1 {
		t.Fatalf("nil backend must report origin: (%d, %d)", line, col)
	}
	if got := DocStateFromDocument(nil); got != (DocState{}) {
		t.Fatalf("nil doc must yield zero state: %+v", got)
	}
}

func TestCaptureEditorLiveCarets(t *testing.T) {
	ed := editor.NewEditor()
	if _, err := ed.OpenDocument("/tmp/b.go"); err != nil {
		t.Fatal(err)
	}
	if _, err := ed.OpenDocument("/tmp/a.go"); err != nil {
		t.Fatal(err)
	}
	snap := CaptureEditor(ed, "Dark", "bobgui", 0)
	if err := snap.Validate(); err != nil {
		t.Fatalf("live capture must validate: %v", err)
	}
	// Paths sort; nil-backend docs record the origin with defaults.
	if len(snap.Docs) != 2 || snap.Docs[0].Path != "/tmp/a.go" || snap.Docs[1].Path != "/tmp/b.go" {
		t.Fatalf("capture must sort live docs: %+v", snap.Docs)
	}
	for _, d := range snap.Docs {
		if d.CaretLine != 1 || d.CaretCol != 1 || d.Encoding != "UTF-8" || d.ReadOnly {
			t.Fatalf("backend-less doc must record origin + defaults: %+v", d)
		}
	}
	if snap.Theme != "Dark" || snap.ActiveFrontend != "bobgui" {
		t.Fatalf("capture must carry theme/frontend: %+v", snap)
	}
	// A nil editor captures an empty, valid session.
	empty := CaptureEditor(nil, "", "", 0)
	if len(empty.Docs) != 0 {
		t.Fatalf("nil editor must capture nothing: %+v", empty.Docs)
	}
	if err := empty.Validate(); err != nil {
		t.Fatalf("empty capture must validate: %v", err)
	}
}

func TestCaptureEditorSkipsUntitled(t *testing.T) {
	ed := editor.NewEditor()
	if _, err := ed.OpenDocument("/tmp/a.go"); err != nil {
		t.Fatal(err)
	}
	if _, err := ed.OpenDocument(""); err != nil {
		t.Fatal(err)
	}
	snap := CaptureEditor(ed, "", "", 0)
	if err := snap.Validate(); err != nil {
		t.Fatalf("skipped-untitled capture must validate: %v", err)
	}
	if len(snap.Docs) != 1 || snap.Docs[0].Path != "/tmp/a.go" {
		t.Fatalf("untitled buffers must not capture: %+v", snap.Docs)
	}
}

func TestCaretOffsetTable(t *testing.T) {
	for _, tc := range []struct {
		text string
		line int
		col  int
		want int
	}{
		{"ab\ncde", 2, 3, 5},
		{"ab\ncde", 1, 1, 0},
		{"ab\ncde", 9, 1, 6},
		{"ab\ncde", 2, 99, 6},
		{"ab\ncde", 0, 0, 0},
		{"", 1, 1, 0},
		{"", 5, 5, 0},
	} {
		if got := caretOffset(tc.text, tc.line, tc.col); got != tc.want {
			t.Fatalf("caretOffset(%q, %d, %d) = %d, want %d", tc.text, tc.line, tc.col, got, tc.want)
		}
	}
}

func TestSnapshotApplyCarets(t *testing.T) {
	snap := Capture([]DocState{
		{Path: "/tmp/keep.go", CaretLine: 2, CaretCol: 3},
		{Path: "", CaretLine: 1, CaretCol: 1},
	}, "Dark", "bobgui", 0)
	keep := &caretBackend{text: "ab\ncde"}
	keepDoc := editor.NewDocument(1, "/tmp/keep.go", keep)
	other := editor.NewDocument(2, "/tmp/other.go", &caretBackend{text: "xy"})
	bare := editor.NewDocument(3, "/tmp/bare.go", nil)
	if got := snap.ApplyCarets([]*editor.Document{keepDoc, other, bare, nil}); got != 1 {
		t.Fatalf("ApplyCarets applied %d, want 1", got)
	}
	if !keep.set || keep.setPos != 5 {
		t.Fatalf("keep caret wrong: set=%v pos=%d", keep.set, keep.setPos)
	}
	// Round-trip: the restored caret captures back to the same state.
	if restored := DocStateFromDocument(keepDoc); restored.CaretLine != 2 || restored.CaretCol != 3 {
		t.Fatalf("restored caret must round-trip: %+v", restored)
	}
}

func TestDocStateFromDocumentRoundTrip(t *testing.T) {
	doc := editor.NewDocument(4, "/tmp/c.go", &caretBackend{text: "ab\ncde", cursor: 5})
	doc.ReadOnly = true
	state := DocStateFromDocument(doc)
	// Offset 5 is "e": line 2, third rune.
	if state.Path != "/tmp/c.go" || state.CaretLine != 2 || state.CaretCol != 3 || !state.ReadOnly {
		t.Fatalf("state wrong: %+v", state)
	}
	if state.Encoding != "UTF-8" {
		t.Fatalf("encoding must default to UTF-8: %+v", state)
	}
}
