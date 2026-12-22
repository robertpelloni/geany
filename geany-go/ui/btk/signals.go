package btk

// SignalKind names one native CopperSpice signal the btk frontend
// forwards into the Go model, mirroring the bobui Qt6 bridge contract:
// the native layer owns the QObjects and emits; this package owns the
// routing, so each CopperSpice signal lands on exactly one tested
// Window op instead of reaching into document state from C++.
type SignalKind int

const (
	// SignalTabChanged fires from QTabWidget::currentChanged with the
	// new tab index in Signal.Index.
	SignalTabChanged SignalKind = iota + 1
	// SignalTextChanged fires from QTextDocument::contentsChanged
	// after a native-side edit; the Go model re-reads the backend.
	SignalTextChanged
	// SignalCursorMoved fires from QTextCursor::positionChanged with
	// the new byte offset in Signal.Index (clamped into the buffer).
	SignalCursorMoved
)

// Signal is one forwarded CopperSpice event. Only Index is read, and
// only by the kinds documented above; other fields must not be added
// without a routing case and a test.
type Signal struct {
	Kind  SignalKind
	Index int
}

// DispatchSignal routes one forwarded CopperSpice signal onto the
// matching Window op and reports whether it ran. Routing is total for
// the known kinds and fail-closed otherwise: a nil window, an unknown
// kind, a backend-less document, and an out-of-range tab index all
// report false with nothing changed. Cursor offsets clamp into the
// buffer instead of failing, matching caret-parking precedent.
func (w *Window) DispatchSignal(s Signal) bool {
	if w == nil {
		return false
	}
	switch s.Kind {
	case SignalTabChanged:
		return w.SetActiveDocument(s.Index)
	case SignalTextChanged:
		doc := w.GetActiveDocument()
		if doc == nil || doc.Backend == nil {
			return false
		}
		w.RefreshSummary()
		w.RefreshSelection()
		w.RefreshPosition()
		return true
	case SignalCursorMoved:
		doc := w.GetActiveDocument()
		if doc == nil || doc.Backend == nil {
			return false
		}
		offset := s.Index
		if offset < 0 {
			offset = 0
		}
		if n := len(doc.Backend.GetText()); offset > n {
			offset = n
		}
		doc.Backend.SetCursorPos(offset)
		w.RefreshPosition()
		return true
	default:
		return false
	}
}
