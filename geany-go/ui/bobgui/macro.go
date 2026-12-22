package bobgui

import (
	"fmt"

	"github.com/geany/geany-go/macros"
	"github.com/geany/geany-go/ui"
)

// applyMacroAction executes one recorded macro action against the
// active document (the playback executor installed on the window's
// macro engine). Text inserts splice at the clamped caret with the
// caret parking after the insert; key-press and command actions have
// no native dispatch yet and fail closed so playback stops loudly
// instead of silently skipping. A missing window, document, or
// backend is an error the Playback op reports as a miss.
func (w *Window) applyMacroAction(action macros.Action) error {
	if action.Type != macros.ActionTypeTextInsert {
		return fmt.Errorf("macro playback supports text inserts only, got %v", action.Type)
	}
	if w == nil {
		return fmt.Errorf("macro playback needs a window")
	}
	doc := w.GetActiveDocument()
	if doc == nil || doc.Backend == nil {
		return fmt.Errorf("macro playback needs an active buffer")
	}
	text := doc.Backend.GetText()
	pos := doc.Backend.GetCursorPos()
	if pos < 0 {
		pos = 0
	}
	if pos > len(text) {
		pos = len(text)
	}
	doc.Backend.SetText(text[:pos] + action.Payload + text[pos:])
	doc.Backend.SetCursorPos(pos + len(action.Payload))
	return nil
}

// StartMacroRecording arms the window's macro engine (Macro > Start
// Recording). It reports whether recording started: a nil window or
// an already-running recording reports false and changes nothing.
func (w *Window) StartMacroRecording() bool {
	if w == nil || w.macroEngine == nil {
		return false
	}
	if err := w.macroEngine.StartRecording(); err != nil {
		return false
	}
	return true
}

// RecordMacroText feeds typed text into the running recording (the
// programmatic stand-in for keystroke capture until the native key
// handler lands). It reports nothing: outside a recording the engine
// drops the input. A nil window or missing engine is a no-op.
func (w *Window) RecordMacroText(text string) {
	if w == nil || w.macroEngine == nil {
		return
	}
	w.macroEngine.RecordAction(macros.ActionTypeTextInsert, text)
}

// StopMacroRecording halts the window's macro engine (Macro > Stop
// Recording) and keeps the captured buffer for playback. It reports
// whether a recording stopped: a nil window or no running recording
// reports false and changes nothing.
func (w *Window) StopMacroRecording() bool {
	if w == nil || w.macroEngine == nil {
		return false
	}
	if _, err := w.macroEngine.StopRecording(); err != nil {
		return false
	}
	return true
}

// PlayMacro replays the recorded buffer into the active document
// (Macro > Playback) through the window's playback executor. It
// reports whether a playback ran: a nil window, no recording, or an
// executor failure reports false and leaves the buffer untouched. A
// successful playback refreshes all three readouts because text,
// selection anchors, and caret lines may shift.
func (w *Window) PlayMacro() bool {
	if w == nil || w.macroEngine == nil {
		return false
	}
	if err := w.macroEngine.PlayCurrent(); err != nil {
		return false
	}
	w.RefreshSummary()
	w.RefreshSelection()
	w.RefreshPosition()
	return true
}

// IsRecordingMacro probes whether the window's macro engine is
// recording. A nil window or missing engine probes false.
func (w *Window) IsRecordingMacro() bool {
	if w == nil || w.macroEngine == nil {
		return false
	}
	return w.macroEngine.IsRecording()
}

// AddMacroMenu surfaces the single unified Macro menu on the given
// menu bar: Start Recording, Stop Recording, and Playback bound
// straight to the window ops. Every item reads its label from the
// window's shared keybindings manager at build time, so remapping a
// shortcut updates what the menu shows. It returns the created menu,
// or nil when there is no window, no bar, or the bar yields an
// unexpected menu type.
func (w *Window) AddMacroMenu(bar ui.MenuBar) *Menu {
	if w == nil || bar == nil {
		return nil
	}
	menu, ok := bar.AddMenu("Macro").(*Menu)
	if !ok {
		return nil
	}
	start, _ := w.Keybindings().Shortcut("start-macro-recording")
	stop, _ := w.Keybindings().Shortcut("stop-macro-recording")
	play, _ := w.Keybindings().Shortcut("play-macro")
	menu.AddItem("Start Recording", start, func() { w.StartMacroRecording() })
	menu.AddItem("Stop Recording", stop, func() { w.StopMacroRecording() })
	menu.AddItem("Playback", play, func() { w.PlayMacro() })
	return menu
}
