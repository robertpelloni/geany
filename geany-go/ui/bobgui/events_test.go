package bobgui

import (
	"testing"

	"github.com/geany/geany-go/editor"
	"github.com/geany/geany-go/ui"
)

func TestSubscribeEventsGuards(t *testing.T) {
	d := ui.NewEventDispatcher()
	var nilWindow *Window
	if nilWindow.SubscribeEvents(d) {
		t.Fatal("nil window must subscribe nothing")
	}
	if NewWindow().SubscribeEvents(nil) {
		t.Fatal("nil dispatcher must subscribe nothing")
	}
	for _, et := range []ui.EventType{ui.EventTabChanged, ui.EventCursorMoved, ui.EventThemeChanged} {
		if d.ListenerCount(et) != 0 {
			t.Fatalf("missed subscribes must leave no listeners, got %d for %v", d.ListenerCount(et), et)
		}
	}
}

func TestSubscribeEventsRouting(t *testing.T) {
	w := NewWindow()
	w.AddDocument(editor.NewDocument(1, "a.txt", &textBackend{text: "hello"}))
	w.AddDocument(editor.NewDocument(2, "b.txt", &textBackend{text: "go"}))
	w.AddDocument(editor.NewDocument(3, "c.txt", &textBackend{text: "c"}))
	d := ui.NewEventDispatcher()
	if !w.SubscribeEvents(d) {
		t.Fatal("live subscribe must run")
	}
	for _, et := range []ui.EventType{ui.EventTabChanged, ui.EventCursorMoved, ui.EventThemeChanged} {
		if d.ListenerCount(et) != 1 {
			t.Fatalf("one listener must attach for %v, got %d", et, d.ListenerCount(et))
		}
	}
	d.Dispatch(ui.UIEvent{Type: ui.EventTabChanged, Payload: "2"})
	if w.ActiveDocumentIndex() != 2 || w.GetTabWidget().ActiveTab() != 2 {
		t.Fatal("tab event must park model and strip on tab 2")
	}
	d.Dispatch(ui.UIEvent{Type: ui.EventTabChanged, Payload: "oops"})
	d.Dispatch(ui.UIEvent{Type: ui.EventTabChanged, Payload: "9"})
	if w.ActiveDocumentIndex() != 2 {
		t.Fatal("malformed and out-of-range tab events must preserve the tab")
	}
	d.Dispatch(ui.UIEvent{Type: ui.EventCursorMoved, Payload: "1"})
	if got := w.GetActiveDocument().Backend.GetCursorPos(); got != 1 {
		t.Fatalf("cursor event must park at 1, got %d", got)
	}
	d.Dispatch(ui.UIEvent{Type: ui.EventCursorMoved, Payload: "-3"})
	if got := w.GetActiveDocument().Backend.GetCursorPos(); got != 0 {
		t.Fatalf("negative cursor event must clamp to 0, got %d", got)
	}
	// Active doc is still c.txt ("c", length 1)... switch to b.txt first.
	d.Dispatch(ui.UIEvent{Type: ui.EventTabChanged, Payload: "1"})
	d.Dispatch(ui.UIEvent{Type: ui.EventCursorMoved, Payload: "99"})
	if got := w.GetActiveDocument().Backend.GetCursorPos(); got != 2 {
		t.Fatalf("past-end cursor event must clamp to 2, got %d", got)
	}
	d.Dispatch(ui.UIEvent{Type: ui.EventCursorMoved, Payload: "bad"})
	if got := w.GetActiveDocument().Backend.GetCursorPos(); got != 2 {
		t.Fatal("malformed cursor event must preserve the cursor")
	}
	d.Dispatch(ui.UIEvent{Type: ui.EventThemeChanged, Payload: "Monokai"})
	if got := w.ThemeManager().ThemeName(); got != "Monokai" {
		t.Fatalf("theme event must rename, got %q", got)
	}
	d.Dispatch(ui.UIEvent{Type: ui.EventThemeChanged, Payload: "   "})
	if got := w.ThemeManager().ThemeName(); got != "Monokai" {
		t.Fatal("blank theme event must preserve the name")
	}
}

func TestSubscribeEventsEmptySafe(t *testing.T) {
	d := ui.NewEventDispatcher()
	empty := NewWindow()
	if !empty.SubscribeEvents(d) {
		t.Fatal("empty subscribe must run")
	}
	// No document and no backend: dispatches must land silently.
	d.Dispatch(ui.UIEvent{Type: ui.EventCursorMoved, Payload: "3"})
	d.Dispatch(ui.UIEvent{Type: ui.EventTabChanged, Payload: "0"})
	ghost := NewWindow()
	ghost.AddDocument(editor.NewDocument(1, "ghost.txt", nil))
	ghost.SubscribeEvents(d)
	d.Dispatch(ui.UIEvent{Type: ui.EventCursorMoved, Payload: "3"})
}
