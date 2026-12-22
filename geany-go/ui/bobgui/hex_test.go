package bobgui

import (
	"strings"
	"testing"

	"github.com/geany/geany-go/editor"
)

func TestHexViewActiveDocument(t *testing.T) {
	var nilWindow *Window
	if nilWindow.OpenHexViewActiveDocument() {
		t.Fatal("nil window must miss open")
	}
	if nilWindow.CloseHexViewActiveDocument() {
		t.Fatal("nil window must miss close")
	}
	if nilWindow.IsHexViewOpenActiveDocument() {
		t.Fatal("nil window must probe closed")
	}
	if _, ok := nilWindow.HexDumpActiveDocument(16); ok {
		t.Fatal("nil window must miss dump")
	}
	if nilWindow.SetHexByteActiveDocument(0, 'x') {
		t.Fatal("nil window must miss set")
	}
	if nilWindow.AddToolsMenu(&MenuBar{}) != nil {
		t.Fatal("nil window must miss menu")
	}
	empty := NewWindow()
	if empty.OpenHexViewActiveDocument() {
		t.Fatal("empty window must miss open")
	}
	if _, ok := empty.HexDumpActiveDocument(16); ok {
		t.Fatal("empty window must miss dump")
	}
	if empty.AddToolsMenu(nil) != nil {
		t.Fatal("nil bar must miss")
	}
	w := NewWindow()
	w.AddDocument(editor.NewDocument(1, "a.txt", &textBackend{text: "AB"}))
	if w.IsHexViewOpenActiveDocument() {
		t.Fatal("view must start closed")
	}
	if _, ok := w.HexDumpActiveDocument(16); ok {
		t.Fatal("dump before open must miss")
	}
	if w.SetHexByteActiveDocument(0, 'x') {
		t.Fatal("set before open must miss")
	}
	if !w.OpenHexViewActiveDocument() {
		t.Fatal("open must run")
	}
	if !w.IsHexViewOpenActiveDocument() {
		t.Fatal("view must probe open")
	}
	dump, ok := w.HexDumpActiveDocument(16)
	if !ok || !strings.Contains(dump, "41 42") {
		t.Fatalf("dump must carry hex bytes: %q, %v", dump, ok)
	}
	if !w.SetHexByteActiveDocument(0, 'C') {
		t.Fatal("in-range set must run")
	}
	view, _ := w.GetActiveDocument().HexViewHandle()
	if b, _ := view.ByteAt(0); b != 'C' {
		t.Fatalf("byte edit must land: %q", b)
	}
	if w.SetHexByteActiveDocument(99, 'x') {
		t.Fatal("out-of-range set must miss")
	}
	if w.GetActiveDocument().Backend.GetText() != "AB" {
		t.Fatalf("hex edits must leave backend text alone: %q", w.GetActiveDocument().Backend.GetText())
	}
	menu := w.AddToolsMenu(&MenuBar{})
	if menu == nil {
		t.Fatal("tools menu must build")
	}
	menu.Invoke("Open Hex View")
	menu.Invoke("Close Hex View")
	if w.IsHexViewOpenActiveDocument() {
		t.Fatal("menu-driven close must drop the view")
	}
	if !w.CloseHexViewActiveDocument() {
		t.Fatal("close on closed view still reports window present")
	}
	backendless := NewWindow()
	backendless.AddDocument(editor.NewDocument(1, "ghost.txt", nil))
	if backendless.OpenHexViewActiveDocument() {
		t.Fatal("backend-less open must miss")
	}
}
