package btk

import (
	"testing"

	"github.com/geany/geany-go/editor"
)

func TestDispatchSignalGuards(t *testing.T) {
	var nilWindow *Window
	for _, s := range []Signal{
		{Kind: SignalTabChanged, Index: 0},
		{Kind: SignalTextChanged},
		{Kind: SignalCursorMoved, Index: 2},
		{Kind: 0},
		{Kind: SignalKind(99)},
	} {
		if nilWindow.DispatchSignal(s) {
			t.Fatalf("nil window must miss %+v", s)
		}
	}
	live := NewWindow()
	live.AddDocument(editor.NewDocument(1, "a.txt", &textBackend{text: "abc"}))
	if live.DispatchSignal(Signal{}) {
		t.Fatal("zero kind must miss")
	}
	if live.DispatchSignal(Signal{Kind: SignalKind(99), Index: 1}) {
		t.Fatal("unknown kind must miss")
	}
	if live.DispatchSignal(Signal{Kind: SignalTabChanged, Index: 5}) {
		t.Fatal("out-of-range tab signal must miss")
	}
	if live.DispatchSignal(Signal{Kind: SignalTabChanged, Index: -1}) {
		t.Fatal("negative tab signal must miss")
	}
	if live.ActiveDocumentIndex() != 0 {
		t.Fatal("missed tab signals must preserve the active tab")
	}
	empty := NewWindow()
	if empty.DispatchSignal(Signal{Kind: SignalTextChanged}) {
		t.Fatal("text signal with no document must miss")
	}
	if empty.DispatchSignal(Signal{Kind: SignalCursorMoved, Index: 0}) {
		t.Fatal("cursor signal with no document must miss")
	}
	backendless := NewWindow()
	backendless.AddDocument(editor.NewDocument(1, "ghost.txt", nil))
	if backendless.DispatchSignal(Signal{Kind: SignalTextChanged}) {
		t.Fatal("text signal on backend-less doc must miss")
	}
	if backendless.DispatchSignal(Signal{Kind: SignalCursorMoved, Index: 1}) {
		t.Fatal("cursor signal on backend-less doc must miss")
	}
}

func TestDispatchSignalTabChanged(t *testing.T) {
	w := NewWindow()
	w.AddDocument(editor.NewDocument(1, "a.txt", &textBackend{text: "a"}))
	w.AddDocument(editor.NewDocument(2, "b.txt", &textBackend{text: "b"}))
	w.AddDocument(editor.NewDocument(3, "c.txt", &textBackend{text: "c"}))
	if !w.DispatchSignal(Signal{Kind: SignalTabChanged, Index: 2}) {
		t.Fatal("tab signal must run")
	}
	if w.ActiveDocumentIndex() != 2 {
		t.Fatalf("model cursor must read 2, got %d", w.ActiveDocumentIndex())
	}
	if w.GetTabWidget().ActiveTab() != 2 {
		t.Fatalf("strip cursor must read 2, got %d", w.GetTabWidget().ActiveTab())
	}
}

func TestDispatchSignalTextChanged(t *testing.T) {
	w := NewWindow()
	w.AddDocument(editor.NewDocument(1, "a.txt", &textBackend{text: "a"}))
	// A native-side edit lands in the backend first, like the
	// CopperSpice document does before contentsChanged reaches the bridge.
	w.GetActiveDocument().Backend.SetText("hi there")
	if !w.DispatchSignal(Signal{Kind: SignalTextChanged}) {
		t.Fatal("text signal must run")
	}
	if got := w.GetStatusBar().SummaryText(); got != "Words 2, Chars 8" {
		t.Fatalf("summary must follow the native edit, got %q", got)
	}
}

func TestDispatchSignalCursorMoved(t *testing.T) {
	w := NewWindow()
	w.AddDocument(editor.NewDocument(1, "a.txt", &textBackend{text: "hello"}))
	if !w.DispatchSignal(Signal{Kind: SignalCursorMoved, Index: 3}) {
		t.Fatal("cursor signal must run")
	}
	if got := w.GetActiveDocument().Backend.GetCursorPos(); got != 3 {
		t.Fatalf("cursor must park at 3, got %d", got)
	}
	if !w.DispatchSignal(Signal{Kind: SignalCursorMoved, Index: -4}) {
		t.Fatal("negative cursor must clamp, not miss")
	}
	if got := w.GetActiveDocument().Backend.GetCursorPos(); got != 0 {
		t.Fatalf("negative cursor must clamp to 0, got %d", got)
	}
	if !w.DispatchSignal(Signal{Kind: SignalCursorMoved, Index: 99}) {
		t.Fatal("past-end cursor must clamp, not miss")
	}
	if got := w.GetActiveDocument().Backend.GetCursorPos(); got != 5 {
		t.Fatalf("past-end cursor must clamp to 5, got %d", got)
	}
}
