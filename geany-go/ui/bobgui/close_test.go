package bobgui

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/geany/geany-go/editor"
)

func TestCloseActiveDocument(t *testing.T) {
	// Nil and empty windows close nothing.
	var nilWindow *Window
	if nilWindow.CloseActiveDocument() {
		t.Fatal("nil window must close nothing")
	}
	w := NewWindow()
	if w.CloseActiveDocument() {
		t.Fatal("empty window must close nothing")
	}
	// Untitled closes still run but record no history entry.
	w.AddDocument(editor.NewDocument(1, "", &textBackend{text: "u"}))
	if !w.CloseActiveDocument() {
		t.Fatal("close must report a close")
	}
	if w.GetActiveDocument() != nil {
		t.Fatal("window must be empty after closing its only doc")
	}
	if _, ok := w.RecentFiles().MostRecent(); ok {
		t.Fatal("untitled close must not enter history")
	}
	// Two files: closing drops the active (first) doc, tracks its path,
	// and the next doc becomes active.
	root := t.TempDir()
	a := filepath.Join(root, "a.txt")
	b := filepath.Join(root, "b.txt")
	os.WriteFile(a, []byte("A"), 0o644)
	os.WriteFile(b, []byte("B"), 0o644)
	v := NewWindow()
	if _, err := v.OpenDecodedFile(1, a, &textBackend{}); err != nil {
		t.Fatal(err)
	}
	if _, err := v.OpenDecodedFile(2, b, &textBackend{}); err != nil {
		t.Fatal(err)
	}
	if !v.CloseActiveDocument() {
		t.Fatal("close must report a close")
	}
	if got, ok := v.RecentFiles().MostRecent(); !ok || got != a {
		t.Fatalf("history head must be the closed path: %q, %v", got, ok)
	}
	if got := v.GetActiveDocument(); got == nil || got.FileName != b {
		t.Fatalf("next doc must become active: %+v", got)
	}
}

func TestReopenLastClosed(t *testing.T) {
	// Nil window and empty history fail with nothing registered.
	var nilWindow *Window
	if _, err := nilWindow.ReopenLastClosed(1, &textBackend{}); err == nil {
		t.Fatal("nil window must fail")
	}
	w := NewWindow()
	if _, err := w.ReopenLastClosed(1, &textBackend{}); err == nil {
		t.Fatal("empty history must fail")
	}
	if w.GetActiveDocument() != nil {
		t.Fatal("failed reopen must register nothing")
	}
	// Close then reopen: path and content return, history pops.
	root := t.TempDir()
	p := filepath.Join(root, "note.txt")
	os.WriteFile(p, []byte("v1"), 0o644)
	if _, err := w.OpenDecodedFile(1, p, &textBackend{}); err != nil {
		t.Fatal(err)
	}
	if !w.CloseActiveDocument() {
		t.Fatal("close must report a close")
	}
	backend := &textBackend{}
	doc, err := w.ReopenLastClosed(7, backend)
	if err != nil {
		t.Fatal(err)
	}
	if doc.FileName != p || backend.GetText() != "v1" {
		t.Fatalf("reopen must restore path and content: %+v %q", doc, backend.GetText())
	}
	if _, ok := w.RecentFiles().MostRecent(); ok {
		t.Fatal("reopen must pop the history entry")
	}
}

func TestCloseAllDocuments(t *testing.T) {
	// Nil and empty windows report nothing closed.
	var nilWindow *Window
	if got := nilWindow.CloseAllDocuments(); len(got) != 0 {
		t.Fatalf("nil window must close nothing: %v", got)
	}
	w := NewWindow()
	if got := w.CloseAllDocuments(); len(got) != 0 {
		t.Fatalf("empty window must close nothing: %v", got)
	}
	// Mixed window: real paths tracked in doc order with the last doc
	// as history head, untitled skipped, window emptied, summary zeroed.
	root := t.TempDir()
	a := filepath.Join(root, "a.txt")
	b := filepath.Join(root, "b.txt")
	os.WriteFile(a, []byte("A"), 0o644)
	os.WriteFile(b, []byte("B"), 0o644)
	v := NewWindow()
	v.AddDocument(editor.NewDocument(1, a, &textBackend{text: "A"}))
	v.AddDocument(editor.NewDocument(2, "", &textBackend{text: "u"}))
	v.AddDocument(editor.NewDocument(3, b, &textBackend{text: "B"}))
	got := v.CloseAllDocuments()
	if len(got) != 2 || got[0] != a || got[1] != b {
		t.Fatalf("close-all must report tracked paths in order: %v", got)
	}
	if v.GetActiveDocument() != nil {
		t.Fatal("window must be empty after close-all")
	}
	if head, ok := v.RecentFiles().MostRecent(); !ok || head != b {
		t.Fatalf("history head must be the last closed path: %q, %v", head, ok)
	}
	if text := v.statusBar.SummaryText(); text != "Words 0, Chars 0" {
		t.Fatalf("close-all must zero the summary: %q", text)
	}
	// History pops back in reverse close order.
	if p, ok := v.RecentFiles().RestoreLast(); !ok || p != b {
		t.Fatalf("first restore must pop b: %q, %v", p, ok)
	}
	if p, ok := v.RecentFiles().RestoreLast(); !ok || p != a {
		t.Fatalf("second restore must pop a: %q, %v", p, ok)
	}
}

func TestOpenAllRecentFiles(t *testing.T) {
	// Nil window and nil factory fail with nothing opened.
	var nilWindow *Window
	if _, err := nilWindow.OpenAllRecentFiles(1, func(string) editor.Backend { return &textBackend{} }); err == nil {
		t.Fatal("nil window must fail")
	}
	w := NewWindow()
	if _, err := w.OpenAllRecentFiles(1, nil); err == nil {
		t.Fatal("nil factory must fail")
	}
	// Empty history opens nothing but still refreshes the bar.
	if res, err := w.OpenAllRecentFiles(1, func(string) editor.Backend { return &textBackend{} }); err != nil || len(res.Opened) != 0 || len(res.Failed) != 0 {
		t.Fatalf("empty history must open nothing: %+v, %v", res, err)
	}
	if got := w.statusBar.SelectionText(); got != "Sel 0 words, 0 chars" {
		t.Fatalf("empty open-all must keep zeros: %q", got)
	}
	// Close two files, then reopen both through the factory.
	root := t.TempDir()
	a := filepath.Join(root, "a.txt")
	b := filepath.Join(root, "b.txt")
	os.WriteFile(a, []byte("alpha"), 0o644)
	os.WriteFile(b, []byte("beta"), 0o644)
	v := NewWindow()
	if _, err := v.OpenDecodedFile(1, a, &textBackend{}); err != nil {
		t.Fatal(err)
	}
	if _, err := v.OpenDecodedFile(2, b, &textBackend{}); err != nil {
		t.Fatal(err)
	}
	v.CloseAllDocuments() // history head is now b
	factory := func(string) editor.Backend {
		be := &textBackend{}
		be.SetSelection(0, 2)
		return be
	}
	res, err := v.OpenAllRecentFiles(10, factory)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Opened) != 2 || res.Opened[0] != b || res.Opened[1] != a {
		t.Fatalf("open-all must reopen head-first: %+v", res)
	}
	if len(res.Failed) != 0 {
		t.Fatalf("open-all must fail nothing: %+v", res.Failed)
	}
	if got := len(v.docs); got != 2 {
		t.Fatalf("open-all must register two docs: %d", got)
	}
	if got := v.docs[0].ID; got != 10 {
		t.Fatalf("ids must start at startID: %d", got)
	}
	if got := v.docs[1].ID; got != 11 {
		t.Fatalf("ids must increment per success: %d", got)
	}
	// The active buffer is the first reopened file with its span live.
	if got := v.GetActiveDocument().FileName; got != b {
		t.Fatalf("first reopened file must be active: %q", got)
	}
	if got := v.statusBar.SelectionText(); got != "Sel 1 words, 2 chars" {
		t.Fatalf("open-all must refresh the bar: %q", got)
	}
	// History survives the reopen-all, and a factory miss fails alone.
	if _, ok := v.RecentFiles().MostRecent(); !ok {
		t.Fatal("open-all must not pop the history")
	}
	miss := func(p string) editor.Backend {
		if p == a {
			return nil
		}
		return &textBackend{}
	}
	res, err = v.OpenAllRecentFiles(20, miss)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Opened) != 1 || res.Opened[0] != b {
		t.Fatalf("failed open must not abort the rest: %+v", res)
	}
	if _, ok := res.Failed[a]; !ok {
		t.Fatalf("failed path must be recorded: %+v", res.Failed)
	}
}

func TestCloseOtherDocuments(t *testing.T) {
	// Nil, empty, and single-document windows close nothing.
	var nilWindow *Window
	if got := nilWindow.CloseOtherDocuments(); len(got) != 0 {
		t.Fatalf("nil window must close nothing: %v", got)
	}
	w := NewWindow()
	if got := w.CloseOtherDocuments(); len(got) != 0 {
		t.Fatalf("empty window must close nothing: %v", got)
	}
	w.AddDocument(editor.NewDocument(1, "solo.txt", &textBackend{text: "S"}))
	if got := w.CloseOtherDocuments(); len(got) != 0 {
		t.Fatalf("single-doc window must close nothing: %v", got)
	}
	if got := w.GetActiveDocument(); got == nil || got.FileName != "solo.txt" {
		t.Fatalf("single doc must stay open: %+v", got)
	}
	// Three docs: the active one stays with both readouts intact while
	// only the closed path enters history.
	v := NewWindow()
	keep := &textBackend{text: "A"}
	keep.SetSelection(0, 1)
	v.AddDocument(editor.NewDocument(2, "a.txt", keep))
	v.AddDocument(editor.NewDocument(3, "", &textBackend{text: "u"}))
	v.AddDocument(editor.NewDocument(4, "b.txt", &textBackend{text: "B"}))
	got := v.CloseOtherDocuments()
	if len(got) != 1 || got[0] != "b.txt" {
		t.Fatalf("close-others must report the tracked path: %v", got)
	}
	if active := v.GetActiveDocument(); active == nil || active.FileName != "a.txt" {
		t.Fatalf("active doc must stay open: %+v", active)
	}
	if len(v.docs) != 1 {
		t.Fatalf("only the active doc must remain: %d docs", len(v.docs))
	}
	if text := v.statusBar.SummaryText(); text != "Words 1, Chars 1" {
		t.Fatalf("summary must follow the survivor: %q", text)
	}
	if text := v.statusBar.SelectionText(); text != "Sel 1 words, 1 chars" {
		t.Fatalf("selection must follow the survivor: %q", text)
	}
	// Only the closed path enters history; the survivor was never closed.
	if head, ok := v.RecentFiles().MostRecent(); !ok || head != "b.txt" {
		t.Fatalf("history head must be the closed path: %q, %v", head, ok)
	}
	if p, ok := v.RecentFiles().RestoreLast(); !ok || p != "b.txt" {
		t.Fatalf("restore must pop b: %q, %v", p, ok)
	}
	if _, ok := v.RecentFiles().RestoreLast(); ok {
		t.Fatal("history must hold only the closed path")
	}
}

func TestActiveDocumentSelection(t *testing.T) {
	// Nil and empty windows select nothing and probe -1.
	var nilWindow *Window
	if nilWindow.SetActiveDocument(0) {
		t.Fatal("nil window must select nothing")
	}
	if nilWindow.ActiveDocumentIndex() != -1 {
		t.Fatal("nil window must probe -1")
	}
	if nilWindow.GetActiveDocument() != nil {
		t.Fatal("nil window must probe no document")
	}
	w := NewWindow()
	if w.SetActiveDocument(0) {
		t.Fatal("empty window must select nothing")
	}
	if w.ActiveDocumentIndex() != -1 {
		t.Fatal("empty window must probe -1")
	}
	// Two docs: fresh windows probe the first tab; out-of-range
	// switches miss and hold the index; switching follows with the
	// newly active buffer's summary.
	w.AddDocument(editor.NewDocument(1, "a.txt", &textBackend{text: "aaa"}))
	w.AddDocument(editor.NewDocument(2, "b.txt", &textBackend{text: "b b"}))
	if w.ActiveDocumentIndex() != 0 {
		t.Fatal("fresh window must probe the first tab")
	}
	if got := w.GetActiveDocument(); got == nil || got.FileName != "a.txt" {
		t.Fatalf("fresh window must probe the first doc: %+v", got)
	}
	if w.SetActiveDocument(2) || w.SetActiveDocument(-1) {
		t.Fatal("out-of-range switches must miss")
	}
	if w.ActiveDocumentIndex() != 0 {
		t.Fatal("missed switches must hold the index")
	}
	if !w.SetActiveDocument(1) {
		t.Fatal("switch must report a switch")
	}
	if w.ActiveDocumentIndex() != 1 {
		t.Fatal("switched window must probe the second tab")
	}
	if got := w.GetActiveDocument(); got == nil || got.FileName != "b.txt" {
		t.Fatalf("switched window must probe the second doc: %+v", got)
	}
	if text := w.statusBar.SummaryText(); text != "Words 2, Chars 3" {
		t.Fatalf("switch must follow with the new summary: %q", text)
	}
	if !w.SetActiveDocument(0) {
		t.Fatal("switch back must report a switch")
	}
	if text := w.statusBar.SummaryText(); text != "Words 1, Chars 3" {
		t.Fatalf("switch back must restore the summary: %q", text)
	}
}

func TestCloseMultipleWithActiveTab(t *testing.T) {
	// Nil, empty, and single-doc windows close nothing on either side.
	var nilWindow *Window
	if got := nilWindow.CloseLeftDocuments(); len(got) != 0 {
		t.Fatalf("nil window must close nothing left: %v", got)
	}
	if got := nilWindow.CloseRightDocuments(); len(got) != 0 {
		t.Fatalf("nil window must close nothing right: %v", got)
	}
	w := NewWindow()
	if got := w.CloseLeftDocuments(); len(got) != 0 {
		t.Fatalf("empty window must close nothing left: %v", got)
	}
	if got := w.CloseRightDocuments(); len(got) != 0 {
		t.Fatalf("empty window must close nothing right: %v", got)
	}
	w.AddDocument(editor.NewDocument(1, "solo.txt", &textBackend{text: "S"}))
	if got := w.CloseLeftDocuments(); len(got) != 0 {
		t.Fatalf("single-doc window must close nothing left: %v", got)
	}
	if got := w.CloseRightDocuments(); len(got) != 0 {
		t.Fatalf("single-doc window must close nothing right: %v", got)
	}
	// Three docs with the middle tab active: left closes a and
	// re-bases the survivor to 0; right then closes c.
	v := NewWindow()
	v.AddDocument(editor.NewDocument(1, "a.txt", &textBackend{text: "A"}))
	v.AddDocument(editor.NewDocument(2, "b.txt", &textBackend{text: "B"}))
	v.AddDocument(editor.NewDocument(3, "c.txt", &textBackend{text: "C"}))
	if !v.SetActiveDocument(1) {
		t.Fatal("setup switch must report a switch")
	}
	if got := v.CloseLeftDocuments(); len(got) != 1 || got[0] != "a.txt" {
		t.Fatalf("close-left must report the left path: %v", got)
	}
	if v.ActiveDocumentIndex() != 0 {
		t.Fatal("close-left must re-base the survivor to 0")
	}
	if got := v.GetActiveDocument(); got == nil || got.FileName != "b.txt" {
		t.Fatalf("close-left survivor must be b: %+v", got)
	}
	if len(v.docs) != 2 {
		t.Fatalf("close-left must keep two docs: %d", len(v.docs))
	}
	if got := v.CloseLeftDocuments(); len(got) != 0 {
		t.Fatalf("active first tab must close nothing left: %v", got)
	}
	if got := v.CloseRightDocuments(); len(got) != 1 || got[0] != "c.txt" {
		t.Fatalf("close-right must report the right path: %v", got)
	}
	if got := v.GetActiveDocument(); got == nil || got.FileName != "b.txt" {
		t.Fatalf("close-right survivor must be b: %+v", got)
	}
	if len(v.docs) != 1 || v.ActiveDocumentIndex() != 0 {
		t.Fatalf("close-right must keep one doc at 0: %d docs", len(v.docs))
	}
	if got := v.CloseRightDocuments(); len(got) != 0 {
		t.Fatalf("active last tab must close nothing right: %v", got)
	}
	// History head is the last closed path, then the earlier one.
	if head, ok := v.RecentFiles().MostRecent(); !ok || head != "c.txt" {
		t.Fatalf("history head must be the last closed path: %q, %v", head, ok)
	}
	if p, ok := v.RecentFiles().RestoreLast(); !ok || p != "c.txt" {
		t.Fatalf("first restore must pop c: %q, %v", p, ok)
	}
	if p, ok := v.RecentFiles().RestoreLast(); !ok || p != "a.txt" {
		t.Fatalf("second restore must pop a: %q, %v", p, ok)
	}
	// Closing the active (non-first) tab tracks it and activates the
	// slider: b closes, a stays at index 0.
	u := NewWindow()
	u.AddDocument(editor.NewDocument(1, "a.txt", &textBackend{text: "A"}))
	u.AddDocument(editor.NewDocument(2, "b.txt", &textBackend{text: "B"}))
	if !u.SetActiveDocument(1) {
		t.Fatal("setup switch must report a switch")
	}
	if !u.CloseActiveDocument() {
		t.Fatal("active close must report a close")
	}
	if head, ok := u.RecentFiles().MostRecent(); !ok || head != "b.txt" {
		t.Fatalf("history head must be the closed path: %q, %v", head, ok)
	}
	if got := u.GetActiveDocument(); got == nil || got.FileName != "a.txt" {
		t.Fatalf("close must activate the slider: %+v", got)
	}
	if u.ActiveDocumentIndex() != 0 || len(u.docs) != 1 {
		t.Fatal("close must clamp the index onto the survivor")
	}
	// Close Others with a non-first active tab keeps that tab: the
	// untitled buffer and a close silently, b stays with its summary.
	x := NewWindow()
	x.AddDocument(editor.NewDocument(1, "a.txt", &textBackend{text: "A"}))
	x.AddDocument(editor.NewDocument(2, "", &textBackend{text: "u"}))
	x.AddDocument(editor.NewDocument(3, "b.txt", &textBackend{text: "B"}))
	if !x.SetActiveDocument(2) {
		t.Fatal("setup switch must report a switch")
	}
	if got := x.CloseOtherDocuments(); len(got) != 1 || got[0] != "a.txt" {
		t.Fatalf("close-others must report only the tracked path: %v", got)
	}
	if got := x.GetActiveDocument(); got == nil || got.FileName != "b.txt" {
		t.Fatalf("close-others must keep the active tab: %+v", got)
	}
	if len(x.docs) != 1 || x.ActiveDocumentIndex() != 0 {
		t.Fatal("close-others must keep one doc at 0")
	}
	if text := x.statusBar.SummaryText(); text != "Words 1, Chars 1" {
		t.Fatalf("summary must follow the survivor: %q", text)
	}
	if head, ok := x.RecentFiles().MostRecent(); !ok || head != "a.txt" {
		t.Fatalf("history head must be the closed path: %q, %v", head, ok)
	}
}
