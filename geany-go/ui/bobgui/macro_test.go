package bobgui

import (
	"testing"

	"github.com/geany/geany-go/editor"
	"github.com/geany/geany-go/macros"
)

func TestMacroRecordingAndPlayback(t *testing.T) {
	// Nil window probes idle and runs nothing.
	var nilWindow *Window
	if nilWindow.IsRecordingMacro() {
		t.Fatal("nil window must probe idle")
	}
	if nilWindow.StartMacroRecording() || nilWindow.StopMacroRecording() || nilWindow.PlayMacro() {
		t.Fatal("nil window must run no macro op")
	}
	if nilWindow.AddMacroMenu(&MenuBar{}) != nil {
		t.Fatal("nil window must build no macro menu")
	}
	// Fresh windows probe idle; stop and playback miss with no
	// recording, and playback misses with no document.
	w := NewWindow()
	if w.macroEngine == nil {
		t.Fatal("NewWindow must install a macro engine")
	}
	if w.IsRecordingMacro() {
		t.Fatal("fresh window must probe idle")
	}
	if w.StopMacroRecording() {
		t.Fatal("stop without a recording must miss")
	}
	if w.PlayMacro() {
		t.Fatal("playback without a recording must miss")
	}
	if !w.StartMacroRecording() || !w.IsRecordingMacro() {
		t.Fatal("fresh window must start recording and probe recording")
	}
	if w.StartMacroRecording() {
		t.Fatal("double start must miss")
	}
	w.RecordMacroText("XY")
	if !w.StopMacroRecording() || w.IsRecordingMacro() {
		t.Fatal("stop must halt and probe idle")
	}
	if w.PlayMacro() {
		t.Fatal("playback without a document must miss")
	}
	// Live buffer replays the recorded insert at the caret.
	backend := &textBackend{text: "ab", cursor: 2}
	w.AddDocument(editor.NewDocument(1, "t.txt", backend))
	if !w.PlayMacro() {
		t.Fatal("playback into a live buffer must run")
	}
	if got := backend.GetText(); got != "abXY" {
		t.Fatalf("replayed text = %q, want %q", got, "abXY")
	}
	if got := backend.GetCursorPos(); got != 4 {
		t.Fatalf("replay caret = %d, want 4", got)
	}
	// Backend-less documents fail playback closed and keep nothing.
	w2 := NewWindow()
	if !w2.StartMacroRecording() {
		t.Fatal("second window must start recording")
	}
	w2.RecordMacroText("Q")
	if !w2.StopMacroRecording() {
		t.Fatal("second window must stop recording")
	}
	w2.AddDocument(editor.NewDocument(1, "bare.txt", nil))
	if w2.PlayMacro() {
		t.Fatal("backend-less playback must miss")
	}
	// Non-text actions fail closed and leave the buffer untouched.
	w3 := NewWindow()
	if !w3.StartMacroRecording() {
		t.Fatal("third window must start recording")
	}
	w3.macroEngine.RecordAction(macros.ActionTypeKeyPress, "x")
	if !w3.StopMacroRecording() {
		t.Fatal("third window must stop recording")
	}
	backend3 := &textBackend{text: "ab", cursor: 2}
	w3.AddDocument(editor.NewDocument(1, "t.txt", backend3))
	if w3.PlayMacro() {
		t.Fatal("non-text playback must miss")
	}
	if got := backend3.GetText(); got != "ab" {
		t.Fatalf("failed playback must keep the buffer: %q", got)
	}
}

func TestMacroMenuChain(t *testing.T) {
	// Menu-driven recording runs through the same ops on a fresh
	// window, and the items carry the shipped shortcuts.
	w := NewWindow()
	menu := w.AddMacroMenu(&MenuBar{})
	if menu == nil {
		t.Fatal("menu must be created")
	}
	if got := len(menu.Items()); got != 3 {
		t.Fatalf("macro menu items = %d, want 3", got)
	}
	var startShortcut, playShortcut string
	for _, it := range menu.Items() {
		switch it.Title {
		case "Start Recording":
			startShortcut = it.Shortcut
		case "Playback":
			playShortcut = it.Shortcut
		}
	}
	if startShortcut != "CTRL+SHIFT+R" {
		t.Fatalf("start shortcut = %q, want CTRL+SHIFT+R", startShortcut)
	}
	if playShortcut != "CTRL+SHIFT+P" {
		t.Fatalf("playback shortcut = %q, want CTRL+SHIFT+P", playShortcut)
	}
	if !menu.Invoke("Start Recording") || !w.IsRecordingMacro() {
		t.Fatal("menu start must run and probe recording")
	}
	w.RecordMacroText("Q")
	if !menu.Invoke("Stop Recording") || w.IsRecordingMacro() {
		t.Fatal("menu stop must run and probe idle")
	}
	// Playback with no document misses through the op directly; the
	// menu invoke only reports the item ran.
	if w.PlayMacro() {
		t.Fatal("playback without a document must miss")
	}
	backend := &textBackend{text: "", cursor: 0}
	w.AddDocument(editor.NewDocument(1, "t.txt", backend))
	if !menu.Invoke("Playback") {
		t.Fatal("menu playback must run its action")
	}
	if got := backend.GetText(); got != "Q" {
		t.Fatalf("menu replayed text = %q, want %q", got, "Q")
	}
}
