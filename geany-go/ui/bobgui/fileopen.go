package bobgui

import (
	"fmt"
	"path/filepath"
	"time"

	"github.com/geany/geany-go/editor"
	"github.com/geany/geany-go/engine"
	"github.com/geany/geany-go/filetypes"
	"github.com/geany/geany-go/textfx"
	"github.com/geany/geany-go/ui"
)

// AddFileMenu surfaces the File menu on the given menu bar with Save,
// Save All, Reload, Close, Close All, Close Others, Close to the
// Left, Close to the Right, and Empty Recent Files List items bound
// to SaveActiveDocument, SaveAllDocuments, ReloadActiveDocument,
// CloseActiveDocument, CloseAllDocuments, CloseOtherDocuments,
// CloseLeftDocuments, CloseRightDocuments, and ClearRecentHistory.
// Each item's shortcut label is read from the window's shared
// keybindings manager at build time, so remapping in the Shortcut
// Mapper updates what the menu shows; the close-multiple and history
// items ride unbound like the other tab-context actions. It returns
// the created menu, or nil when there is no window, no bar, or the
// bar yields an unexpected menu type.
func (w *Window) AddFileMenu(bar ui.MenuBar) *Menu {
	if w == nil || bar == nil {
		return nil
	}
	menu, ok := bar.AddMenu("File").(*Menu)
	if !ok {
		return nil
	}
	shortcut, _ := w.Keybindings().Shortcut("save")
	saveAll, _ := w.Keybindings().Shortcut("save-all")
	reload, _ := w.Keybindings().Shortcut("reload")
	closeDoc, _ := w.Keybindings().Shortcut("close")
	closeAll, _ := w.Keybindings().Shortcut("close-all")
	closeOthers, _ := w.Keybindings().Shortcut("close-others")
	closeLeft, _ := w.Keybindings().Shortcut("close-left")
	closeRight, _ := w.Keybindings().Shortcut("close-right")
	clearRecent, _ := w.Keybindings().Shortcut("clear-recent-files")
	menu.AddItem("Save", shortcut, func() { w.SaveActiveDocument() })
	menu.AddItem("Save All", saveAll, func() { w.SaveAllDocuments() })
	menu.AddItem("Reload", reload, func() { w.ReloadActiveDocument() })
	menu.AddItem("Close", closeDoc, func() { w.CloseActiveDocument() })
	menu.AddItem("Close All", closeAll, func() { w.CloseAllDocuments() })
	menu.AddItem("Close Others", closeOthers, func() { w.CloseOtherDocuments() })
	menu.AddItem("Close to the Left", closeLeft, func() { w.CloseLeftDocuments() })
	menu.AddItem("Close to the Right", closeRight, func() { w.CloseRightDocuments() })
	menu.AddItem("Empty Recent Files List", clearRecent, func() { w.ClearRecentHistory() })
	return menu
}

// SaveActiveDocument saves the active document's backend text back to
// its file, backing File > Save and the Ctrl+S shortcut. The text is
// re-encoded to the document's detected codec (unknown codecs write
// raw best-effort bytes) and the recorded BOM is re-applied by the
// save path, completing the open/save codec round-trip. It reports
// whether a save ran: with no window, no document, no backend, or no
// file path it reports false and changes nothing; read-only documents
// and encode failures fail closed.
func (w *Window) SaveActiveDocument() bool {
	if w == nil {
		return false
	}
	doc := w.GetActiveDocument()
	if doc == nil || doc.Backend == nil || doc.FileName == "" {
		return false
	}
	raw, ok := encodeBackendText(doc)
	if !ok {
		return false
	}
	if err := doc.Save(raw); err != nil {
		return false
	}
	return true
}

// encodeBackendText renders a document's backend text in its recorded
// codec: empty or unknown codecs pass bytes through best-effort, known
// codecs go through EncodeToBytes. It reports false when encoding
// fails, so save paths fail closed before touching disk. Callers must
// ensure doc and doc.Backend are non-nil.
func encodeBackendText(doc *editor.Document) ([]byte, bool) {
	text := doc.Backend.GetText()
	if doc.Encoding == "" || doc.Encoding == "Unknown" {
		return []byte(text), true
	}
	raw, err := engine.EncodeToBytes(text, doc.Encoding, false)
	if err != nil {
		return nil, false
	}
	return raw, true
}

// SaveActiveDocumentAs implements File > Save As at the model layer: the
// backend text is encoded exactly like SaveActiveDocument, then the
// document is re-pointed at path and saved there. Unlike SaveCopyAs the
// buffer keeps the new path afterwards, and unlike Save it also serves
// untitled buffers and clears a stale ReadOnly flag, since the new file
// is a fresh write rather than an edit of the protected original. It
// reports whether a save ran: with no window, no document, no backend,
// or an empty path it reports false and changes nothing; encode failures
// fail closed before the document is re-pointed. There is deliberately
// no menu item for it: the destination path can only come from the
// native save-chooser dialog, which still needs toolkit code.
func (w *Window) SaveActiveDocumentAs(path string) bool {
	if w == nil || path == "" {
		return false
	}
	doc := w.GetActiveDocument()
	if doc == nil || doc.Backend == nil {
		return false
	}
	raw, ok := encodeBackendText(doc)
	if !ok {
		return false
	}
	doc.FileName = path
	doc.ReadOnly = false
	if err := doc.Save(raw); err != nil {
		return false
	}
	return true
}

// RenameActiveDocument implements File > Rename at the model layer: the
// backend text is encoded exactly like SaveActiveDocument, then written
// to path through Document.RenameTo, which removes the original file
// and re-points the buffer at the new path. Unlike Save As it refuses
// untitled buffers (there is no original to remove) and read-only
// documents (like Save), and unlike Save a Copy As the buffer keeps
// the new path afterwards. It reports whether a rename ran: with no
// window, no document, no backend, an empty path, or an untitled buffer
// it reports false and changes nothing; encode failures and disk errors
// fail closed with the original intact. There is deliberately no menu
// item for it: the destination path can only come from the native
// rename dialog, which still needs toolkit code.
func (w *Window) RenameActiveDocument(path string) bool {
	if w == nil || path == "" {
		return false
	}
	doc := w.GetActiveDocument()
	if doc == nil || doc.Backend == nil || doc.FileName == "" {
		return false
	}
	raw, ok := encodeBackendText(doc)
	if !ok {
		return false
	}
	if err := doc.RenameTo(path, raw); err != nil {
		return false
	}
	w.RefreshSummary()
	w.RefreshSelection()
	w.RefreshPosition()
	return true
}

// SaveCopyAsActiveDocument implements File > "Save a Copy As" at the
// model layer: the backend text is encoded exactly like
// SaveActiveDocument, then written to destPath through
// Document.SaveCopyAs. Unlike Save As the buffer keeps pointing at the
// original file afterwards — path, dirty state, and read-only flag are
// untouched — and unlike Save it also serves read-only documents,
// because the destination is a fresh write rather than an edit of the
// protected original. It reports whether a copy ran: with no window, no
// document, no backend, or an empty path it reports false and changes
// nothing; encode failures and write errors fail closed. There is
// deliberately no menu item for it: the destination path can only come
// from the native save-chooser dialog, which still needs toolkit code.
func (w *Window) SaveCopyAsActiveDocument(destPath string) bool {
	if w == nil || destPath == "" {
		return false
	}
	doc := w.GetActiveDocument()
	if doc == nil || doc.Backend == nil {
		return false
	}
	raw, ok := encodeBackendText(doc)
	if !ok {
		return false
	}
	if err := doc.SaveCopyAs(destPath, raw); err != nil {
		return false
	}
	return true
}

// SaveAllDocuments saves every open document that has a backend, a file
// path, and write access (File > Save All), encoding each through its
// recorded codec exactly like SaveActiveDocument. Untitled,
// backend-less, read-only, and unencodable documents are skipped without
// aborting the rest. It reports how many documents were saved; a nil or
// empty window reports zero.
func (w *Window) SaveAllDocuments() int {
	if w == nil {
		return 0
	}
	saved := 0
	for _, doc := range w.docs {
		if doc == nil || doc.Backend == nil || doc.FileName == "" || doc.ReadOnly {
			continue
		}
		raw, ok := encodeBackendText(doc)
		if !ok {
			continue
		}
		if err := doc.Save(raw); err != nil {
			continue
		}
		saved++
	}
	return saved
}

// OpenDecodedFile binds File > Open at the model layer: path is decoded
// through the editor codec, the document is registered on this window,
// and both readouts refresh. The file path comes from the native
// file chooser and backend from the native layer; a nil window or a
// failed open returns an error with nothing registered.
func (w *Window) OpenDecodedFile(id int, path string, backend editor.Backend) (*editor.Document, error) {
	if w == nil {
		return nil, fmt.Errorf("bobgui: cannot open %q with a nil window", path)
	}
	doc, err := editor.OpenDecoded(id, path, backend)
	if err != nil {
		return nil, err
	}
	w.AddDocument(doc)
	w.RefreshSummary()
	w.RefreshSelection()
	w.RefreshPosition()
	return doc, nil
}

// NewUntitledDocument opens a blank untitled buffer (File > New),
// registering it on this window and refreshing all three readouts.
// The backend comes from the native layer like OpenDecodedFile; a nil
// backend still registers, since backend-less untitled docs are an
// established state (Save misses until Save As re-points). The id
// should be unique per window like OpenDecodedFile ids, and the new
// tab does not steal the active tab — the native layer activates
// through SetActiveDocument. A nil window reports nil. There is no
// menu item: the backend can only come from the native layer, so an
// item here would be a dead button until toolkit code supplies it.
func (w *Window) NewUntitledDocument(id int, backend editor.Backend) *editor.Document {
	if w == nil {
		return nil
	}
	doc := editor.NewDocument(id, "", backend)
	w.AddDocument(doc)
	w.RefreshSummary()
	w.RefreshSelection()
	w.RefreshPosition()
	return doc
}

// ReloadActiveDocument re-reads the active document's file from disk
// (File > Reload), discarding unsaved backend edits in favor of the
// on-disk content. It reuses Document.Open, so codec detection and the
// backend pipe behave exactly like the initial open, and refreshes both
// readouts because counts and the selection anchor may shift. It reports
// whether a reload
// ran: a nil window, no document, no backend, or no path reports false
// and changes nothing; a failed read fails closed with the backend
// text preserved.
func (w *Window) ReloadActiveDocument() bool {
	if w == nil {
		return false
	}
	doc := w.GetActiveDocument()
	if doc == nil || doc.Backend == nil || doc.FileName == "" {
		return false
	}
	if err := doc.Open(); err != nil {
		return false
	}
	w.RefreshSummary()
	w.RefreshSelection()
	w.RefreshPosition()
	w.refreshCompareView()
	return true
}

// ConvertActiveLineEndings binds Edit > EOL Conversion on the active
// document. It reports whether a conversion ran; with no document, no
// backend text, or an unknown style it reports false and changes
// nothing. A successful conversion refreshes both readouts
// because counts and selection offsets may shift.
func (w *Window) ConvertActiveLineEndings(style engine.LineEndingStyle) bool {
	if w == nil {
		return false
	}
	doc := w.GetActiveDocument()
	if doc == nil {
		return false
	}
	if !doc.ConvertLineEndings(style) {
		return false
	}
	w.RefreshSummary()
	w.RefreshSelection()
	w.RefreshPosition()
	return true
}

// SortLinesActiveDocument sorts every line of the active buffer
// (Edit > Sort Lines Ascending/Descending) through textfx.SortLines,
// case-insensitively, rewriting the backend text in place. It reports
// whether a sort ran: with no window, no document, or no backend it
// reports false and changes nothing. A successful sort refreshes all
// three readouts because text, selection anchors, and caret lines may
// shift. There is deliberately no shortcut: the direction rides on the
// menu item, matching the other Edit items.
func (w *Window) SortLinesActiveDocument(ascending bool) bool {
	if w == nil {
		return false
	}
	doc := w.GetActiveDocument()
	if doc == nil || doc.Backend == nil {
		return false
	}
	doc.Backend.SetText(textfx.SortLines(doc.Backend.GetText(), ascending, false))
	w.RefreshSummary()
	w.RefreshSelection()
	w.RefreshPosition()
	return true
}

// TrimTrailingWhitespaceActiveDocument strips trailing whitespace on
// every line of the active buffer (Edit > Trim Trailing Whitespace)
// through textfx, rewriting the backend text in place. It reports
// whether a trim ran: with no window, no document, or no backend it
// reports false and changes nothing. A successful trim refreshes all
// three readouts because text, selection anchors, and caret lines may
// shift. Like the sort ops there is no shortcut: the action rides on
// the menu item.
func (w *Window) TrimTrailingWhitespaceActiveDocument() bool {
	if w == nil {
		return false
	}
	doc := w.GetActiveDocument()
	if doc == nil || doc.Backend == nil {
		return false
	}
	doc.Backend.SetText(textfx.TrimTrailingWhitespace(doc.Backend.GetText()))
	w.RefreshSummary()
	w.RefreshSelection()
	w.RefreshPosition()
	return true
}

// RemoveBlankLinesActiveDocument deletes every blank line of the
// active buffer (Edit > Remove Blank Lines) through textfx, rewriting
// the backend text in place. It reports whether a removal ran: with no
// window, no document, or no backend it reports false and changes
// nothing. A successful removal refreshes all three readouts because
// text, selection anchors, and caret lines may shift. Like the sort
// ops there is no shortcut: the action rides on the menu item.
func (w *Window) RemoveBlankLinesActiveDocument() bool {
	if w == nil {
		return false
	}
	doc := w.GetActiveDocument()
	if doc == nil || doc.Backend == nil {
		return false
	}
	doc.Backend.SetText(textfx.RemoveBlankLines(doc.Backend.GetText()))
	w.RefreshSummary()
	w.RefreshSelection()
	w.RefreshPosition()
	return true
}

// ConvertCaseActiveDocument rewrites the active buffer in upper- or
// lowercase (Edit > Convert to UPPERCASE/lowercase) through textfx,
// rewriting the backend text in place. It reports whether a conversion
// ran: with no window, no document, or no backend it reports false and
// changes nothing. A successful conversion refreshes all three
// readouts because text, selection anchors, and caret lines may shift.
// Like the sort ops there is no shortcut: the direction rides on the
// menu item.
func (w *Window) ConvertCaseActiveDocument(upper bool) bool {
	if w == nil {
		return false
	}
	doc := w.GetActiveDocument()
	if doc == nil || doc.Backend == nil {
		return false
	}
	if upper {
		doc.Backend.SetText(textfx.ToUpperCase(doc.Backend.GetText()))
	} else {
		doc.Backend.SetText(textfx.ToLowerCase(doc.Backend.GetText()))
	}
	w.RefreshSummary()
	w.RefreshSelection()
	w.RefreshPosition()
	return true
}

// TrimLeadingWhitespaceActiveDocument strips leading whitespace on
// every line of the active buffer (Edit > Trim Leading Whitespace)
// through textfx, rewriting the backend text in place. It reports
// whether a trim ran: with no window, no document, or no backend it
// reports false and changes nothing. A successful trim refreshes all
// three readouts because text, selection anchors, and caret lines may
// shift. Like the sort ops there is no shortcut: the action rides on
// the menu item.
func (w *Window) TrimLeadingWhitespaceActiveDocument() bool {
	if w == nil {
		return false
	}
	doc := w.GetActiveDocument()
	if doc == nil || doc.Backend == nil {
		return false
	}
	doc.Backend.SetText(textfx.TrimLeadingWhitespace(doc.Backend.GetText()))
	w.RefreshSummary()
	w.RefreshSelection()
	w.RefreshPosition()
	return true
}

// RemoveDuplicateLinesActiveDocument deletes consecutive duplicate
// lines of the active buffer (Edit > Remove Duplicate Lines) through
// textfx, rewriting the backend text in place. It reports whether a
// removal ran: with no window, no document, or no backend it reports
// false and changes nothing. A successful removal refreshes all three
// readouts because text, selection anchors, and caret lines may shift.
// Like the sort ops there is no shortcut: the action rides on the
// menu item.
func (w *Window) RemoveDuplicateLinesActiveDocument() bool {
	if w == nil {
		return false
	}
	doc := w.GetActiveDocument()
	if doc == nil || doc.Backend == nil {
		return false
	}
	doc.Backend.SetText(textfx.RemoveDuplicateLines(doc.Backend.GetText()))
	w.RefreshSummary()
	w.RefreshSelection()
	w.RefreshPosition()
	return true
}

// ConvertCaseProperActiveDocument rewrites the active buffer in Proper
// Case (Edit > Convert to Proper Case) through textfx, rewriting the
// backend text in place. It reports whether a conversion ran: with no
// window, no document, or no backend it reports false and changes
// nothing. A successful conversion refreshes all three readouts because
// text, selection anchors, and caret lines may shift. Like the sort ops
// there is no shortcut: the case rides on the menu item.
func (w *Window) ConvertCaseProperActiveDocument() bool {
	if w == nil {
		return false
	}
	doc := w.GetActiveDocument()
	if doc == nil || doc.Backend == nil {
		return false
	}
	doc.Backend.SetText(textfx.ToProperCase(doc.Backend.GetText()))
	w.RefreshSummary()
	w.RefreshSelection()
	w.RefreshPosition()
	return true
}

// ConvertCaseSentenceActiveDocument rewrites the active buffer in
// Sentence case (Edit > Convert to Sentence case) through textfx,
// rewriting the backend text in place. It reports whether a conversion
// ran: with no window, no document, or no backend it reports false and
// changes nothing. A successful conversion refreshes all three readouts
// because text, selection anchors, and caret lines may shift. Like the
// sort ops there is no shortcut: the case rides on the menu item.
func (w *Window) ConvertCaseSentenceActiveDocument() bool {
	if w == nil {
		return false
	}
	doc := w.GetActiveDocument()
	if doc == nil || doc.Backend == nil {
		return false
	}
	doc.Backend.SetText(textfx.ToSentenceCase(doc.Backend.GetText()))
	w.RefreshSummary()
	w.RefreshSelection()
	w.RefreshPosition()
	return true
}

// ConvertCaseInvertActiveDocument rewrites the active buffer swapping
// letter case (Edit > Convert to iNVERT Case) through textfx, rewriting
// the backend text in place. It reports whether a conversion ran: with
// no window, no document, or no backend it reports false and changes
// nothing. A successful conversion refreshes all three readouts because
// text, selection anchors, and caret lines may shift. Like the sort ops
// there is no shortcut: the case rides on the menu item.
func (w *Window) ConvertCaseInvertActiveDocument() bool {
	if w == nil {
		return false
	}
	doc := w.GetActiveDocument()
	if doc == nil || doc.Backend == nil {
		return false
	}
	doc.Backend.SetText(textfx.ToInvertCase(doc.Backend.GetText()))
	w.RefreshSummary()
	w.RefreshSelection()
	w.RefreshPosition()
	return true
}

// ConvertCaseRandomActiveDocument rewrites the active buffer with
// randomized letter case (Edit > Convert to ranDoM Case) through textfx,
// seeding from the live clock so repeated menu hits vary. It reports
// whether a conversion ran: with no window, no document, or no backend
// it reports false and changes nothing. A successful conversion
// refreshes all three readouts because text, selection anchors, and
// caret lines may shift. Like the sort ops there is no shortcut: the
// case rides on the menu item.
func (w *Window) ConvertCaseRandomActiveDocument() bool {
	if w == nil {
		return false
	}
	doc := w.GetActiveDocument()
	if doc == nil || doc.Backend == nil {
		return false
	}
	doc.Backend.SetText(textfx.ToRandomCase(doc.Backend.GetText(), time.Now().UnixNano()))
	w.RefreshSummary()
	w.RefreshSelection()
	w.RefreshPosition()
	return true
}

// IndentActiveDocument indents every line of the active buffer by one
// level (Edit > Indent Lines) through textfx, rewriting the backend
// text in place. It reports whether an indent ran: with no window, no
// document, or no backend it reports false and changes nothing. A
// successful indent refreshes all three readouts because text,
// selection anchors, and caret lines may shift. Like the sort ops
// there is no shortcut: the action rides on the menu item.
func (w *Window) IndentActiveDocument() bool {
	if w == nil {
		return false
	}
	doc := w.GetActiveDocument()
	if doc == nil || doc.Backend == nil {
		return false
	}
	doc.Backend.SetText(textfx.IndentLines(doc.Backend.GetText()))
	w.RefreshSummary()
	w.RefreshSelection()
	w.RefreshPosition()
	return true
}

// OutdentActiveDocument removes one indent level from every line of the
// active buffer (Edit > Outdent Lines) through textfx, rewriting the
// backend text in place. It reports whether an outdent ran: with no
// window, no document, or no backend it reports false and changes
// nothing. A successful outdent refreshes all three readouts because
// text, selection anchors, and caret lines may shift. Like the sort ops
// there is no shortcut: the action rides on the menu item.
func (w *Window) OutdentActiveDocument() bool {
	if w == nil {
		return false
	}
	doc := w.GetActiveDocument()
	if doc == nil || doc.Backend == nil {
		return false
	}
	doc.Backend.SetText(textfx.OutdentLines(doc.Backend.GetText()))
	w.RefreshSummary()
	w.RefreshSelection()
	w.RefreshPosition()
	return true
}

// commentPrefix resolves the active document's line-comment prefix from
// the filetype registry ("//" for C/Go, "#" for Python/Make), or ""
// when nothing usable is open or the type defines no comment syntax —
// callers fail closed on "" so unknown filetypes never rewrite text.
func (w *Window) commentPrefix() string {
	if w == nil {
		return ""
	}
	doc := w.GetActiveDocument()
	if doc == nil || doc.FileName == "" {
		return ""
	}
	ft := filetypes.NewManager().DetectType(doc.FileName)
	if ft == nil {
		return ""
	}
	return ft.Comments
}

// CommentActiveDocument comments every non-blank line of the active
// buffer (Edit > Comment Lines) with the filetype prefix through
// textfx, rewriting the backend text in place. It reports whether a
// comment ran: with no window, no document, no backend, or no known
// comment syntax it reports false and changes nothing. A successful
// comment refreshes all three readouts because text, selection
// anchors, and caret lines may shift. Like the sort ops there is no
// shortcut: the action rides on the menu item.
func (w *Window) CommentActiveDocument() bool {
	if w == nil {
		return false
	}
	doc := w.GetActiveDocument()
	if doc == nil || doc.Backend == nil {
		return false
	}
	prefix := w.commentPrefix()
	if prefix == "" {
		return false
	}
	doc.Backend.SetText(textfx.CommentLines(doc.Backend.GetText(), prefix))
	w.RefreshSummary()
	w.RefreshSelection()
	w.RefreshPosition()
	return true
}

// UncommentActiveDocument strips one line-start comment prefix per
// line of the active buffer (Edit > Uncomment Lines) through textfx,
// rewriting the backend text in place. It reports whether an uncomment
// ran: with no window, no document, no backend, or no known comment
// syntax it reports false and changes nothing. A successful uncomment
// refreshes all three readouts because text, selection anchors, and
// caret lines may shift. Like the sort ops there is no shortcut: the
// action rides on the menu item.
func (w *Window) UncommentActiveDocument() bool {
	if w == nil {
		return false
	}
	doc := w.GetActiveDocument()
	if doc == nil || doc.Backend == nil {
		return false
	}
	prefix := w.commentPrefix()
	if prefix == "" {
		return false
	}
	doc.Backend.SetText(textfx.UncommentLines(doc.Backend.GetText(), prefix))
	w.RefreshSummary()
	w.RefreshSelection()
	w.RefreshPosition()
	return true
}

// ClipboardText returns the window's in-memory clipboard content and
// whether anything was ever copied (Edit > Copy to Clipboard probe).
// A nil window or an untouched clipboard reports ("", false).
func (w *Window) ClipboardText() (string, bool) {
	if w == nil || !w.hasClipboard {
		return "", false
	}
	return w.clipboard, true
}

// CopyFullPathActiveDocument copies the active document's full file
// path (Edit > Copy Full Path) into the window's in-memory clipboard.
// It reports whether a copy ran: with no window, no document, or an
// untitled buffer it reports false and leaves the clipboard untouched
// so a prior copy survives a miss. Path copies need no backend text,
// so backend-less documents with a path still copy. Nothing refreshes
// since no backend text changes.
func (w *Window) CopyFullPathActiveDocument() bool {
	if w == nil {
		return false
	}
	doc := w.GetActiveDocument()
	if doc == nil || doc.FileName == "" {
		return false
	}
	w.clipboard = doc.FileName
	w.hasClipboard = true
	return true
}

// CopyFilenameActiveDocument copies the active document's file name
// (Edit > Copy Filename) into the window's in-memory clipboard. Miss
// semantics match CopyFullPathActiveDocument: no window, no document,
// or an untitled buffer reports false with the clipboard untouched.
func (w *Window) CopyFilenameActiveDocument() bool {
	if w == nil {
		return false
	}
	doc := w.GetActiveDocument()
	if doc == nil || doc.FileName == "" {
		return false
	}
	w.clipboard = filepath.Base(doc.FileName)
	w.hasClipboard = true
	return true
}

// CopyDirectoryPathActiveDocument copies the active document's
// directory path (Edit > Copy Directory Path) into the window's
// in-memory clipboard. Miss semantics match CopyFullPathActiveDocument.
func (w *Window) CopyDirectoryPathActiveDocument() bool {
	if w == nil {
		return false
	}
	doc := w.GetActiveDocument()
	if doc == nil || doc.FileName == "" {
		return false
	}
	w.clipboard = filepath.Dir(doc.FileName)
	w.hasClipboard = true
	return true
}

// PasteSpecialActiveDocument pastes the window clipboard Base64-decoded
// at the caret (Edit > Paste Special (Base64)), splicing via
// Get/SetText on the established whole-buffer route since the Backend
// doubles expose no InsertText. The caret clamps into the buffer and
// parks after the inserted text. It reports whether a paste ran: with
// no window, no document, no backend, an empty clipboard, or clipboard
// content that is not valid Base64 it reports false and changes
// nothing — invalid content fails closed with the clipboard preserved.
// A successful paste refreshes all three readouts.
func (w *Window) PasteSpecialActiveDocument() bool {
	if w == nil {
		return false
	}
	doc := w.GetActiveDocument()
	if doc == nil || doc.Backend == nil || !w.hasClipboard {
		return false
	}
	decoded, err := textfx.DecodeBase64(w.clipboard)
	if err != nil {
		return false
	}
	text := doc.Backend.GetText()
	pos := doc.Backend.GetCursorPos()
	if pos < 0 {
		pos = 0
	}
	if pos > len(text) {
		pos = len(text)
	}
	doc.Backend.SetText(text[:pos] + decoded + text[pos:])
	doc.Backend.SetCursorPos(pos + len(decoded))
	w.RefreshSummary()
	w.RefreshSelection()
	w.RefreshPosition()
	return true
}

// CopySelectionToClipboard copies the active selection into the
// window's in-memory clipboard (Edit > Copy Selection), replacing any
// prior content. The selection normalizes reversed anchors, mirroring
// DeleteSelection. It reports whether a copy ran: with no window, no
// document, no backend, or an empty selection it reports false and
// leaves any prior clipboard untouched.
func (w *Window) CopySelectionToClipboard() bool {
	if w == nil {
		return false
	}
	doc := w.GetActiveDocument()
	if doc == nil || doc.Backend == nil {
		return false
	}
	start, end := doc.Backend.GetSelection()
	if start == end {
		return false
	}
	if start > end {
		start, end = end, start
	}
	w.clipboard = doc.Backend.GetTextRange(start, end)
	w.hasClipboard = true
	return true
}

// CutSelectionToClipboard copies the active selection into the
// window's in-memory clipboard and removes it (Edit > Cut Selection).
// Miss semantics match CopySelectionToClipboard; a successful cut
// refreshes all three readouts with the caret collapsed at the span
// start by Document.DeleteSelection.
func (w *Window) CutSelectionToClipboard() bool {
	if w == nil {
		return false
	}
	doc := w.GetActiveDocument()
	if doc == nil || doc.Backend == nil {
		return false
	}
	start, end := doc.Backend.GetSelection()
	if start == end {
		return false
	}
	if start > end {
		start, end = end, start
	}
	w.clipboard = doc.Backend.GetTextRange(start, end)
	w.hasClipboard = true
	doc.DeleteSelection()
	w.RefreshSummary()
	w.RefreshSelection()
	w.RefreshPosition()
	return true
}

// PasteFromClipboard splices the window clipboard verbatim at the
// caret (Edit > Paste from Clipboard), unlike Paste Special which
// Base64-decodes first. The splice follows the established
// whole-buffer Get/SetText route with caret clamping and parking. It
// reports whether a paste ran: with no window, no document, no
// backend, no clipboard, or an empty clipboard it reports false and
// changes nothing. A successful paste refreshes all three readouts.
func (w *Window) PasteFromClipboard() bool {
	if w == nil {
		return false
	}
	doc := w.GetActiveDocument()
	if doc == nil || doc.Backend == nil || !w.hasClipboard || w.clipboard == "" {
		return false
	}
	text := doc.Backend.GetText()
	pos := doc.Backend.GetCursorPos()
	if pos < 0 {
		pos = 0
	}
	if pos > len(text) {
		pos = len(text)
	}
	doc.Backend.SetText(text[:pos] + w.clipboard + text[pos:])
	doc.Backend.SetCursorPos(pos + len(w.clipboard))
	w.RefreshSummary()
	w.RefreshSelection()
	w.RefreshPosition()
	return true
}

// Base64EncodeActiveDocument rewrites the active buffer in Base64
// (Edit > Encode Base64) through textfx, rewriting the backend text in
// place. It reports whether an encode ran: with no window, no document,
// or no backend it reports false and changes nothing. A successful
// encode refreshes all three readouts because text, selection anchors,
// and caret lines may shift. Like the sort ops there is no shortcut:
// the action rides on the menu item.
func (w *Window) Base64EncodeActiveDocument() bool {
	if w == nil {
		return false
	}
	doc := w.GetActiveDocument()
	if doc == nil || doc.Backend == nil {
		return false
	}
	doc.Backend.SetText(textfx.EncodeBase64(doc.Backend.GetText()))
	w.RefreshSummary()
	w.RefreshSelection()
	w.RefreshPosition()
	return true
}

// Base64DecodeActiveDocument rewrites the active buffer from Base64
// (Edit > Decode Base64) through textfx, rewriting the backend text in
// place. Invalid input fails closed: it reports false and leaves the
// text untouched. With no window, no document, or no backend it likewise
// reports false and changes nothing. A successful decode refreshes all
// three readouts because text, selection anchors, and caret lines may
// shift. Like the sort ops there is no shortcut: the action rides on the
// menu item.
func (w *Window) Base64DecodeActiveDocument() bool {
	if w == nil {
		return false
	}
	doc := w.GetActiveDocument()
	if doc == nil || doc.Backend == nil {
		return false
	}
	decoded, err := textfx.DecodeBase64(doc.Backend.GetText())
	if err != nil {
		return false
	}
	doc.Backend.SetText(decoded)
	w.RefreshSummary()
	w.RefreshSelection()
	w.RefreshPosition()
	return true
}

// DuplicateLineActiveDocument duplicates the caret's line (Edit >
// Duplicate Line, Notepad++ Ctrl+D) through textfx, rewriting the
// backend text in place. It reports whether a duplication ran: with no
// window, no document, or no backend it reports false and changes
// nothing. A successful duplication refreshes all three readouts because
// text, selection anchors, and caret lines may shift. Like the sort ops
// there is no shortcut: the action rides on the menu item.
func (w *Window) DuplicateLineActiveDocument() bool {
	if w == nil {
		return false
	}
	doc := w.GetActiveDocument()
	if doc == nil || doc.Backend == nil {
		return false
	}
	text := doc.Backend.GetText()
	line := editor.OffsetLine(text, doc.Backend.GetCursorPos())
	doc.Backend.SetText(textfx.DuplicateLine(text, line))
	w.RefreshSummary()
	w.RefreshSelection()
	w.RefreshPosition()
	return true
}

// JoinLinesActiveDocument joins buffer lines (Edit > Join Lines,
// Notepad++ Ctrl+J) through textfx, rewriting the backend text in
// place. A non-empty selection joins the lines it spans; with an empty
// selection the caret's line joins with the next line. It reports
// whether lines were joined: with no window, no document, or no
// backend, or when fewer than two lines remain in range (such as the
// last line with no selection), it reports false and changes nothing. A
// successful join refreshes all three readouts because text, selection
// anchors, and caret lines may shift. Like the sort ops there is no
// shortcut: the action rides on the menu item.
func (w *Window) JoinLinesActiveDocument() bool {
	if w == nil {
		return false
	}
	doc := w.GetActiveDocument()
	if doc == nil || doc.Backend == nil {
		return false
	}
	text := doc.Backend.GetText()
	start, end := doc.Backend.GetSelection()
	var lineStart, lineEnd int
	if start == end {
		caretLine := editor.OffsetLine(text, doc.Backend.GetCursorPos())
		lineStart, lineEnd = caretLine, caretLine+1
	} else {
		lineStart = editor.OffsetLine(text, start)
		lineEnd = editor.OffsetLine(text, end)
		if lineStart == lineEnd {
			lineEnd = lineStart + 1
		}
	}
	joined, ok := textfx.JoinLines(text, lineStart, lineEnd)
	if !ok {
		return false
	}
	doc.Backend.SetText(joined)
	w.RefreshSummary()
	w.RefreshSelection()
	w.RefreshPosition()
	return true
}

// ReverseLineOrderActiveDocument flips the line order of the active
// buffer bottom to top (Edit > Reverse Line Order) through textfx,
// rewriting the backend text in place. It reports whether a reversal
// ran: with no window, no document, or no backend it reports false and
// changes nothing. A successful reversal refreshes all three readouts
// because text, selection anchors, and caret lines may shift. Like the
// sort ops there is no shortcut: the action rides on the menu item.
func (w *Window) ReverseLineOrderActiveDocument() bool {
	if w == nil {
		return false
	}
	doc := w.GetActiveDocument()
	if doc == nil || doc.Backend == nil {
		return false
	}
	doc.Backend.SetText(textfx.ReverseLineOrder(doc.Backend.GetText()))
	w.RefreshSummary()
	w.RefreshSelection()
	w.RefreshPosition()
	return true
}

// MoveLineUpActiveDocument swaps the caret's line with the line above it
// (Edit > Move Line Up, Notepad++ Ctrl+Shift+Up) through textfx,
// rewriting the backend text in place. It reports whether a move ran:
// with no window, no document, or no backend, or when the caret's line
// is already first, it reports false and changes nothing. A successful
// move refreshes all three readouts because text, selection anchors, and
// caret lines may shift. Like the sort ops there is no shortcut: the
// action rides on the menu item.
func (w *Window) MoveLineUpActiveDocument() bool {
	if w == nil {
		return false
	}
	doc := w.GetActiveDocument()
	if doc == nil || doc.Backend == nil {
		return false
	}
	text := doc.Backend.GetText()
	line := editor.OffsetLine(text, doc.Backend.GetCursorPos())
	moved, ok := textfx.MoveLineUp(text, line)
	if !ok {
		return false
	}
	doc.Backend.SetText(moved)
	w.RefreshSummary()
	w.RefreshSelection()
	w.RefreshPosition()
	return true
}

// MoveLineDownActiveDocument swaps the caret's line with the line below
// it (Edit > Move Line Down, Notepad++ Ctrl+Shift+Down) through textfx,
// rewriting the backend text in place. It reports whether a move ran:
// with no window, no document, or no backend, or when the caret's line
// is already last, it reports false and changes nothing. A successful
// move refreshes all three readouts because text, selection anchors, and
// caret lines may shift. Like the sort ops there is no shortcut: the
// action rides on the menu item.
func (w *Window) MoveLineDownActiveDocument() bool {
	if w == nil {
		return false
	}
	doc := w.GetActiveDocument()
	if doc == nil || doc.Backend == nil {
		return false
	}
	text := doc.Backend.GetText()
	line := editor.OffsetLine(text, doc.Backend.GetCursorPos())
	moved, ok := textfx.MoveLineDown(text, line)
	if !ok {
		return false
	}
	doc.Backend.SetText(moved)
	w.RefreshSummary()
	w.RefreshSelection()
	w.RefreshPosition()
	return true
}

// EOLToSpaceActiveDocument converts every end-of-line character in the
// active buffer into a space (Edit > EOL to Space) through textfx,
// rewriting the backend text in place. It reports whether a conversion
// ran: with no window, no document, or no backend it reports false and
// changes nothing. A successful conversion refreshes all three readouts
// because text, selection anchors, and caret lines may shift. Like the
// sort ops there is no shortcut: the action rides on the menu item.
func (w *Window) EOLToSpaceActiveDocument() bool {
	if w == nil {
		return false
	}
	doc := w.GetActiveDocument()
	if doc == nil || doc.Backend == nil {
		return false
	}
	doc.Backend.SetText(textfx.ConvertEOLToSpace(doc.Backend.GetText()))
	w.RefreshSummary()
	w.RefreshSelection()
	w.RefreshPosition()
	return true
}

// SpaceToEOLActiveDocument converts every space in the active buffer
// into a newline (Edit > Space to EOL) through textfx, rewriting the
// backend text in place. It reports whether a conversion ran: with no
// window, no document, or no backend it reports false and changes
// nothing. A successful conversion refreshes all three readouts because
// text, selection anchors, and caret lines may shift. Like the sort ops
// there is no shortcut: the action rides on the menu item.
func (w *Window) SpaceToEOLActiveDocument() bool {
	if w == nil {
		return false
	}
	doc := w.GetActiveDocument()
	if doc == nil || doc.Backend == nil {
		return false
	}
	doc.Backend.SetText(textfx.ConvertSpaceToEOL(doc.Backend.GetText()))
	w.RefreshSummary()
	w.RefreshSelection()
	w.RefreshPosition()
	return true
}

// DeleteLineActiveDocument deletes the caret's line (Edit > Delete Line,
// Notepad++ Ctrl+L) through textfx, rewriting the backend text in place.
// It reports whether a deletion ran: with no window, no document, or no
// backend it reports false and changes nothing. A successful deletion
// refreshes all three readouts because text, selection anchors, and
// caret lines may shift. Like the sort ops there is no shortcut: the
// action rides on the menu item.
func (w *Window) DeleteLineActiveDocument() bool {
	if w == nil {
		return false
	}
	doc := w.GetActiveDocument()
	if doc == nil || doc.Backend == nil {
		return false
	}
	text := doc.Backend.GetText()
	line := editor.OffsetLine(text, doc.Backend.GetCursorPos())
	doc.Backend.SetText(textfx.DeleteLine(text, line))
	w.RefreshSummary()
	w.RefreshSelection()
	w.RefreshPosition()
	return true
}

// TabToSpaceActiveDocument expands every tab in the active buffer into
// spaces (Edit > TAB to Space) through textfx, rewriting the backend
// text in place. It reports whether a conversion ran: with no window, no
// document, or no backend it reports false and changes nothing. A
// successful conversion refreshes all three readouts because text,
// selection anchors, and caret lines may shift. Like the sort ops there
// is no shortcut: the action rides on the menu item.
func (w *Window) TabToSpaceActiveDocument() bool {
	if w == nil {
		return false
	}
	doc := w.GetActiveDocument()
	if doc == nil || doc.Backend == nil {
		return false
	}
	doc.Backend.SetText(textfx.TabToSpace(doc.Backend.GetText()))
	w.RefreshSummary()
	w.RefreshSelection()
	w.RefreshPosition()
	return true
}

// SpaceToTabActiveDocument converts leading space runs in the active
// buffer into tabs (Edit > Space to TAB) through textfx, rewriting the
// backend text in place. It reports whether a conversion ran: with no
// window, no document, or no backend it reports false and changes
// nothing. A successful conversion refreshes all three readouts because
// text, selection anchors, and caret lines may shift. Like the sort ops
// there is no shortcut: the action rides on the menu item.
func (w *Window) SpaceToTabActiveDocument() bool {
	if w == nil {
		return false
	}
	doc := w.GetActiveDocument()
	if doc == nil || doc.Backend == nil {
		return false
	}
	doc.Backend.SetText(textfx.SpaceToTab(doc.Backend.GetText()))
	w.RefreshSummary()
	w.RefreshSelection()
	w.RefreshPosition()
	return true
}

// SplitLinesActiveDocument breaks overlong lines in the active buffer
// (Edit > Split Lines) through textfx, rewriting the backend text in
// place. Widths ride on the caller: the menu binds
// textfx.DefaultSplitWidth until an edge-margin setting exists. It
// reports whether a split ran: with no window, no document, or no
// backend, or with a non-positive width, it reports false and changes
// nothing. A successful split refreshes all three readouts because text,
// selection anchors, and caret lines may shift. Like the sort ops there
// is no shortcut: the action rides on the menu item.
func (w *Window) SplitLinesActiveDocument(maxWidth int) bool {
	if w == nil {
		return false
	}
	doc := w.GetActiveDocument()
	if doc == nil || doc.Backend == nil {
		return false
	}
	if maxWidth <= 0 {
		return false
	}
	doc.Backend.SetText(textfx.SplitLines(doc.Backend.GetText(), maxWidth))
	w.RefreshSummary()
	w.RefreshSelection()
	w.RefreshPosition()
	return true
}

// InsertDateTimeActiveDocument inserts the current date and time at the
// caret (Edit > Date Time) through textfx, rewriting the backend text
// in place and parking the caret after the stamp. It reports whether an
// insertion ran: with no window, no document, or no backend it reports
// false and changes nothing. A successful insertion refreshes all three
// readouts because text, selection anchors, and caret lines may shift.
// Like the sort ops there is no shortcut: the action rides on the menu
// item.
func (w *Window) InsertDateTimeActiveDocument() bool {
	if w == nil {
		return false
	}
	doc := w.GetActiveDocument()
	if doc == nil || doc.Backend == nil {
		return false
	}
	text := doc.Backend.GetText()
	cursor := doc.Backend.GetCursorPos()
	if cursor < 0 {
		cursor = 0
	}
	if cursor > len(text) {
		cursor = len(text)
	}
	stamp := textfx.DateTimeStamp(time.Now())
	doc.Backend.SetText(text[:cursor] + stamp + text[cursor:])
	doc.Backend.SetCursorPos(cursor + len(stamp))
	w.RefreshSummary()
	w.RefreshSelection()
	w.RefreshPosition()
	return true
}

// SetReadOnlyActiveDocument locks the active document against the save
// gate (Edit > Set Read-Only) by setting the Document flag Save All
// reads. The backend stays untouched, so unlike the text ops a
// backend-less document locks fine. It reports whether the flag
// changed: with no window or no document, or when the document is
// already locked, it reports false and changes nothing. Locking changes
// no text, selection, or caret, so no readout refreshes.
func (w *Window) SetReadOnlyActiveDocument() bool {
	if w == nil {
		return false
	}
	doc := w.GetActiveDocument()
	if doc == nil {
		return false
	}
	if doc.ReadOnly {
		return false
	}
	doc.ReadOnly = true
	return true
}

// ClearReadOnlyActiveDocument unlocks the active document for the save
// gate (Edit > Clear Read-Only) by clearing the Document flag Save All
// reads. Like locking, the backend stays untouched and backend-less
// documents unlock fine. It reports whether the flag changed: with no
// window or no document, or when the document is already unlocked, it
// reports false and changes nothing, and no readout refreshes.
func (w *Window) ClearReadOnlyActiveDocument() bool {
	if w == nil {
		return false
	}
	doc := w.GetActiveDocument()
	if doc == nil {
		return false
	}
	if !doc.ReadOnly {
		return false
	}
	doc.ReadOnly = false
	return true
}

// AddEOLConversionMenu is retained for compatibility and returns the
// unified Edit menu (see AddEditMenu), which holds the three EOL
// conversion items alongside the selection actions.
func (w *Window) AddEOLConversionMenu(bar ui.MenuBar) *Menu {
	return w.AddEditMenu(bar)
}

// AddEditMenu surfaces the single unified Edit menu on the given menu
// bar: Select All, Delete Selection, Begin/End Select, the three EOL conversion targets,
// Sort Lines Ascending/Descending, Trim Trailing/Leading Whitespace,
// Remove Blank/Duplicate Lines, Convert to UPPERCASE/lowercase,
// Convert to Proper/Sentence/Invert/Random case, Indent/Outdent Lines,
// Comment/Uncomment Lines, Copy Full Path/Filename/Directory Path,
// Paste Special (Base64), Copy Selection, Cut Selection, Paste from
// Clipboard, Encode/Decode Base64, Duplicate
// Line, Join Lines, Reverse Line Order, Move Line Up/Down, EOL to
// Space / Space to EOL, Delete Line, TAB to Space / Space to TAB,
// Split Lines, Date Time, and Set/Clear Read-Only.
// One Edit surface replaces the
// earlier EOL-only menu, which would otherwise have duplicated the
// "Edit" heading once the selection actions gained items. It returns
// the created menu, or nil when there is no window, no bar, or the bar
// yields an unexpected menu type.
func (w *Window) AddEditMenu(bar ui.MenuBar) *Menu {
	if w == nil || bar == nil {
		return nil
	}
	menu, ok := bar.AddMenu("Edit").(*Menu)
	if !ok {
		return nil
	}
	menu.AddItem("Select All", "", func() { w.SelectAllActiveDocument() })
	menu.AddItem("Delete Selection", "", func() { w.DeleteSelectionActiveDocument() })
	menu.AddItem("Begin Select", "", func() { w.BeginSelectActiveDocument() })
	menu.AddItem("End Select", "", func() { w.EndSelectActiveDocument() })
	menu.AddItem("Convert to Windows (CRLF)", "", func() { w.ConvertActiveLineEndings(engine.LineEndingCRLF) })
	menu.AddItem("Convert to Unix (LF)", "", func() { w.ConvertActiveLineEndings(engine.LineEndingLF) })
	menu.AddItem("Convert to old Mac (CR)", "", func() { w.ConvertActiveLineEndings(engine.LineEndingCR) })
	menu.AddItem("Sort Lines Ascending", "", func() { w.SortLinesActiveDocument(true) })
	menu.AddItem("Sort Lines Descending", "", func() { w.SortLinesActiveDocument(false) })
	menu.AddItem("Trim Trailing Whitespace", "", func() { w.TrimTrailingWhitespaceActiveDocument() })
	menu.AddItem("Remove Blank Lines", "", func() { w.RemoveBlankLinesActiveDocument() })
	menu.AddItem("Convert to UPPERCASE", "", func() { w.ConvertCaseActiveDocument(true) })
	menu.AddItem("Convert to lowercase", "", func() { w.ConvertCaseActiveDocument(false) })
	menu.AddItem("Trim Leading Whitespace", "", func() { w.TrimLeadingWhitespaceActiveDocument() })
	menu.AddItem("Remove Duplicate Lines", "", func() { w.RemoveDuplicateLinesActiveDocument() })
	menu.AddItem("Convert to Proper Case", "", func() { w.ConvertCaseProperActiveDocument() })
	menu.AddItem("Convert to Sentence case", "", func() { w.ConvertCaseSentenceActiveDocument() })
	menu.AddItem("Convert to iNVERT Case", "", func() { w.ConvertCaseInvertActiveDocument() })
	menu.AddItem("Convert to ranDoM Case", "", func() { w.ConvertCaseRandomActiveDocument() })
	menu.AddItem("Indent Lines", "", func() { w.IndentActiveDocument() })
	menu.AddItem("Outdent Lines", "", func() { w.OutdentActiveDocument() })
	menu.AddItem("Comment Lines", "", func() { w.CommentActiveDocument() })
	menu.AddItem("Uncomment Lines", "", func() { w.UncommentActiveDocument() })
	menu.AddItem("Copy Full Path", "", func() { w.CopyFullPathActiveDocument() })
	menu.AddItem("Copy Filename", "", func() { w.CopyFilenameActiveDocument() })
	menu.AddItem("Copy Directory Path", "", func() { w.CopyDirectoryPathActiveDocument() })
	menu.AddItem("Paste Special (Base64)", "", func() { w.PasteSpecialActiveDocument() })
	menu.AddItem("Copy Selection", "", func() { w.CopySelectionToClipboard() })
	menu.AddItem("Cut Selection", "", func() { w.CutSelectionToClipboard() })
	menu.AddItem("Paste from Clipboard", "", func() { w.PasteFromClipboard() })
	menu.AddItem("Encode Base64", "", func() { w.Base64EncodeActiveDocument() })
	menu.AddItem("Decode Base64", "", func() { w.Base64DecodeActiveDocument() })
	menu.AddItem("Duplicate Line", "", func() { w.DuplicateLineActiveDocument() })
	menu.AddItem("Join Lines", "", func() { w.JoinLinesActiveDocument() })
	menu.AddItem("Reverse Line Order", "", func() { w.ReverseLineOrderActiveDocument() })
	menu.AddItem("Move Line Up", "", func() { w.MoveLineUpActiveDocument() })
	menu.AddItem("Move Line Down", "", func() { w.MoveLineDownActiveDocument() })
	menu.AddItem("EOL to Space", "", func() { w.EOLToSpaceActiveDocument() })
	menu.AddItem("Space to EOL", "", func() { w.SpaceToEOLActiveDocument() })
	menu.AddItem("Delete Line", "", func() { w.DeleteLineActiveDocument() })
	menu.AddItem("TAB to Space", "", func() { w.TabToSpaceActiveDocument() })
	menu.AddItem("Space to TAB", "", func() { w.SpaceToTabActiveDocument() })
	menu.AddItem("Split Lines", "", func() { w.SplitLinesActiveDocument(textfx.DefaultSplitWidth) })
	menu.AddItem("Date Time", "", func() { w.InsertDateTimeActiveDocument() })
	menu.AddItem("Set Read-Only", "", func() { w.SetReadOnlyActiveDocument() })
	menu.AddItem("Clear Read-Only", "", func() { w.ClearReadOnlyActiveDocument() })
	return menu
}
