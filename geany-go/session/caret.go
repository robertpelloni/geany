package session

import (
	"strings"
	"unicode/utf8"

	"github.com/geany/geany-go/editor"
)

// caretOffset converts a 1-based line/column pair to the byte offset the
// backend cursor uses. It delegates to the editor's shared helper so
// capture and go-to-line never disagree on where a position lands.
func caretOffset(text string, line, col int) int {
	return editor.LineColOffset(text, line, col)
}

// ApplyCarets restores recorded caret positions onto already-open
// documents, completing the snapshot round-trip that CaptureEditor
// starts. Documents are matched by path; nil documents, backend-less
// documents, and paths with no recorded state are left untouched.
// Unmatched open documents keep their current caret. It reports how
// many documents received a caret.
func (s Snapshot) ApplyCarets(docs []*editor.Document) int {
	byPath := make(map[string]DocState, len(s.Docs))
	for _, d := range s.Docs {
		if d.Path == "" {
			continue
		}
		byPath[d.Path] = d
	}
	applied := 0
	for _, doc := range docs {
		if doc == nil || doc.Backend == nil {
			continue
		}
		st, ok := byPath[doc.FileName]
		if !ok {
			continue
		}
		doc.SetCursorPosition(caretOffset(doc.Backend.GetText(), st.CaretLine, st.CaretCol))
		applied++
	}
	return applied
}

// CaretLineCol maps a document's backend cursor offset to the 1-based
// line and rune-column numbers DocState records. Offsets clamp into the
// buffer so stale positions after edits land on real text; breaks count
// on "\n" against the raw backend bytes so columns stay aligned with the
// offsets the backend reports. A nil document or a nil backend reports
// (1, 1), the origin an empty buffer maps to.
func CaretLineCol(doc *editor.Document) (line, col int) {
	if doc == nil || doc.Backend == nil {
		return 1, 1
	}
	text := doc.Backend.GetText()
	offset := doc.GetCursorPosition()
	if offset < 0 {
		offset = 0
	}
	if offset > len(text) {
		offset = len(text)
	}
	head := text[:offset]
	line = 1 + strings.Count(head, "\n")
	lineStart := strings.LastIndex(head, "\n") + 1
	col = utf8.RuneCountInString(text[lineStart:offset]) + 1
	return line, col
}

// DocStateFromDocument snapshots one live document: path, real caret
// position, read-only flag, and detected encoding. A nil document yields
// the zero DocState, which Validate rejects as pathless rather than
// silently recording a phantom buffer.
func DocStateFromDocument(doc *editor.Document) DocState {
	if doc == nil {
		return DocState{}
	}
	line, col := CaretLineCol(doc)
	return DocState{
		Path:      doc.FileName,
		CaretLine: line,
		CaretCol:  col,
		ReadOnly:  doc.ReadOnly,
		Encoding:  doc.Encoding,
	}
}

// CaptureEditor captures the editor's live document registry into a
// Snapshot with real caret positions, replacing the zeroed-caret
// captures the FFI bridge produced before caret tracking landed. Nil and
// untitled documents are skipped because path-based reopen cannot bring
// them back; a nil editor captures an empty (valid) session.
func CaptureEditor(e *editor.Editor, theme, frontend string, nowUnix int64) Snapshot {
	var docs []DocState
	if e != nil {
		for _, doc := range e.Documents() {
			if doc == nil || doc.FileName == "" {
				continue
			}
			docs = append(docs, DocStateFromDocument(doc))
		}
	}
	return Capture(docs, theme, frontend, nowUnix)
}
