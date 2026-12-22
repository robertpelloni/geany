package btk

import (
	"strconv"
	"strings"

	"github.com/geany/geany-go/ui"
)

// SubscribeEvents binds natively-originated dispatcher events onto the
// window model (TODO Phase-2 robust Qt4 adapter): the CopperSpice layer
// already reaches Go through GeanyGo_UI_DispatchEvent, and this routes
// the windowing events onto tested ops. EventTabChanged carries a
// decimal tab index, EventCursorMoved a decimal byte offset (clamped
// into the buffer), EventThemeChanged a theme name. Malformed and
// empty payloads are no-ops so a corrupt native string can never
// desync the model. A nil window or a nil dispatcher subscribes
// nothing and reports false; otherwise it reports true.
func (w *Window) SubscribeEvents(d *ui.EventDispatcher) bool {
	if w == nil || d == nil {
		return false
	}
	d.Subscribe(ui.EventTabChanged, func(ev ui.UIEvent) {
		idx, err := strconv.Atoi(strings.TrimSpace(ev.Payload))
		if err != nil {
			return
		}
		w.SetActiveDocument(idx)
	})
	d.Subscribe(ui.EventCursorMoved, func(ev ui.UIEvent) {
		off, err := strconv.Atoi(strings.TrimSpace(ev.Payload))
		if err != nil {
			return
		}
		doc := w.GetActiveDocument()
		if doc == nil || doc.Backend == nil {
			return
		}
		if off < 0 {
			off = 0
		}
		if n := len(doc.Backend.GetText()); off > n {
			off = n
		}
		doc.Backend.SetCursorPos(off)
		w.RefreshPosition()
	})
	d.Subscribe(ui.EventThemeChanged, func(ev ui.UIEvent) {
		name := strings.TrimSpace(ev.Payload)
		if name == "" {
			return
		}
		w.ThemeManager().Rename(name)
	})
	return true
}
