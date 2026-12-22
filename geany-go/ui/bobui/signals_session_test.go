package bobui

import (
	"reflect"
	"testing"

	"github.com/geany/geany-go/editor"
)

// mockNativeWindow replays a scripted native session through the Qt6
// signal bridge (TODO Phase-2 bobui mock window): it stands in for the
// C++ GUI the shell cannot build here, emitting the same Signal stream
// a real Qt frontend would forward. Every expectation below is
// hand-traced; the C++ harness itself still needs a toolchain check.
type mockNativeWindow struct {
	w   *Window
	log []Signal
}

func newMockNativeWindow() *mockNativeWindow {
	return &mockNativeWindow{w: NewWindow()}
}

// openDoc models a native File > Open: the backend attaches first,
// exactly as OpenDecodedFile wires it before any signal can fire.
func (m *mockNativeWindow) openDoc(id int, name, text string) {
	m.w.AddDocument(editor.NewDocument(id, name, &textBackend{text: text}))
}

// emit logs one forwarded Qt signal and routes it, returning the
// bridge verdict.
func (m *mockNativeWindow) emit(s Signal) bool {
	m.log = append(m.log, s)
	return m.w.DispatchSignal(s)
}

func TestMockNativeSessionConvergence(t *testing.T) {
	m := newMockNativeWindow()
	m.openDoc(1, "a.txt", "hello\nworld")
	m.openDoc(2, "b.txt", "go\nrust")

	// The user clicks the second tab.
	if !m.emit(Signal{Kind: SignalTabChanged, Index: 1}) {
		t.Fatal("tab click must run")
	}
	// The user types "!!!" at the buffer end: the native buffer edits
	// first, then contentsChanged reaches the bridge.
	m.w.GetActiveDocument().Backend.SetText("go\nrust!!!")
	if !m.emit(Signal{Kind: SignalTextChanged}) {
		t.Fatal("text signal must run")
	}
	// The cursor parks at the end of the buffer.
	if !m.emit(Signal{Kind: SignalCursorMoved, Index: 10}) {
		t.Fatal("cursor signal must run")
	}

	// Convergence: model, readouts, strip, and log agree.
	if m.w.ActiveDocumentIndex() != 1 {
		t.Fatalf("model cursor must read 1, got %d", m.w.ActiveDocumentIndex())
	}
	if got := m.w.GetTabWidget().ActiveTab(); got != 1 {
		t.Fatalf("strip cursor must read 1, got %d", got)
	}
	if got := m.w.GetStatusBar().SummaryText(); got != "Words 2, Chars 10" {
		t.Fatalf("summary must follow the typed text, got %q", got)
	}
	if got := m.w.GetActiveDocument().Backend.GetCursorPos(); got != 10 {
		t.Fatalf("cursor must park at 10, got %d", got)
	}
	if titles := m.w.GetTabWidget().Titles(); !reflect.DeepEqual(titles, []string{"a.txt", "b.txt"}) {
		t.Fatalf("strip titles must track the session: %+v", titles)
	}
	if len(m.log) != 3 {
		t.Fatalf("session must forward exactly 3 signals, got %d", len(m.log))
	}

	// Clicking back to the first tab moves both cursors together.
	if !m.emit(Signal{Kind: SignalTabChanged, Index: 0}) {
		t.Fatal("return click must run")
	}
	if m.w.ActiveDocumentIndex() != 0 || m.w.GetTabWidget().ActiveTab() != 0 {
		t.Fatal("model and strip must return to tab 0 together")
	}
}
