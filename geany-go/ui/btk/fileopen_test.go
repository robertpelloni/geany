package btk

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/geany/geany-go/editor"
	"github.com/geany/geany-go/engine"
)

// textBackend is a Backend double holding plain text, a cursor offset,
// and a selection range. Only GetText/SetText/GetCursorPos/
// SetCursorPos/GetSelection/SetSelection/DeleteRange/GetTextRange are
// ever exercised on the open/convert/refresh/goto/select paths
// (verified against OpenDecoded, Summary, ConvertLineEndings, GotoLine,
// SelectAll, and DeleteSelection, and SelectionSummary), so the embedded
// interface stays nil.
type textBackend struct {
	editor.Backend
	text     string
	cursor   int
	selStart int
	selEnd   int
}

func (b *textBackend) GetText() string { return b.text }
func (b *textBackend) SetText(s string) { b.text = s }
func (b *textBackend) GetCursorPos() int { return b.cursor }
func (b *textBackend) SetCursorPos(pos int) { b.cursor = pos }
func (b *textBackend) GetSelection() (int, int) { return b.selStart, b.selEnd }
func (b *textBackend) SetSelection(start, end int) { b.selStart, b.selEnd = start, end }
func (b *textBackend) DeleteRange(start, end int) {
	if start < 0 {
		start = 0
	}
	if end > len(b.text) {
		end = len(b.text)
	}
	if start < end {
		b.text = b.text[:start] + b.text[end:]
	}
}
func (b *textBackend) GetTextRange(start, end int) string {
	if start < 0 {
		start = 0
	}
	if end > len(b.text) {
		end = len(b.text)
	}
	if start >= end {
		return ""
	}
	return b.text[start:end]
}

func writeRaw(t *testing.T, path string, raw []byte) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, raw, 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestOpenDecodedFileRoundtrip(t *testing.T) {
	root := t.TempDir()
	p := filepath.Join(root, "utf16le.txt")
	writeRaw(t, p, []byte{0xFF, 0xFE, 'h', 0x00, 'i', 0x00})
	w := NewWindow()
	backend := &textBackend{}
	doc, err := w.OpenDecodedFile(7, p, backend)
	if err != nil {
		t.Fatal(err)
	}
	if doc.Encoding != "UTF-16 LE" || !doc.HasBOM {
		t.Fatalf("codec not recorded: %+v", doc)
	}
	if got := backend.GetText(); got != "hi" {
		t.Fatalf("backend text wrong: %q", got)
	}
	if len(w.docs) != 1 {
		t.Fatalf("document not registered: %d docs", len(w.docs))
	}
	// The summary readout follows the decoded text: "hi" is 1 word, 2 chars.
	if got := w.statusBar.SummaryText(); got != "Words 1, Chars 2" {
		t.Fatalf("summary not refreshed: %q", got)
	}
	// Failures register nothing.
	if _, err := w.OpenDecodedFile(8, p, nil); err == nil {
		t.Fatal("nil backend must error")
	}
	if _, err := w.OpenDecodedFile(9, filepath.Join(root, "missing.txt"), &textBackend{}); err == nil {
		t.Fatal("missing file must error")
	}
	if len(w.docs) != 1 {
		t.Fatalf("failures must register nothing: %d docs", len(w.docs))
	}
	var nilWindow *Window
	if _, err := nilWindow.OpenDecodedFile(10, p, &textBackend{}); err == nil {
		t.Fatal("nil window must error")
	}
}

func TestEOLConversionMenu(t *testing.T) {
	w := NewWindow()
	menu := w.AddEOLConversionMenu(&MenuBar{})
	if menu == nil {
		t.Fatal("menu must be created")
	}
	if got := len(menu.Items()); got != 31 {
		t.Fatalf("items = %d, want unified Edit menu of 31", got)
	}
	// Menu actions execute truthfully on an empty window: they run and
	// safely report nothing to convert/select/delete/sort/trim/case.
	for _, title := range []string{"Select All", "Delete Selection", "Convert to Windows (CRLF)", "Convert to Unix (LF)", "Convert to old Mac (CR)", "Sort Lines Ascending", "Sort Lines Descending", "Trim Trailing Whitespace", "Remove Blank Lines", "Convert to UPPERCASE", "Convert to lowercase", "Trim Leading Whitespace", "Remove Duplicate Lines", "Convert to Proper Case", "Convert to Sentence case", "Encode Base64", "Decode Base64", "Duplicate Line", "Join Lines", "Reverse Line Order", "Move Line Up", "Move Line Down", "EOL to Space", "Space to EOL", "Delete Line", "TAB to Space", "Space to TAB", "Split Lines", "Date Time", "Set Read-Only", "Clear Read-Only"} {
		if !menu.Invoke(title) {
			t.Fatalf("Invoke(%q) must run its action", title)
		}
	}
	if w.ConvertActiveLineEndings(engine.LineEndingLF) {
		t.Fatal("empty window must report no conversion")
	}
	if w.ConvertActiveLineEndings("bogus") {
		t.Fatal("bogus style must report no conversion")
	}
	// Full round-trip: open CRLF text, convert, backend text changes.
	root := t.TempDir()
	p := filepath.Join(root, "crlf.txt")
	writeRaw(t, p, []byte("a\r\nb\r\n"))
	backend := &textBackend{}
	if _, err := w.OpenDecodedFile(1, p, backend); err != nil {
		t.Fatal(err)
	}
	if !w.ConvertActiveLineEndings(engine.LineEndingLF) {
		t.Fatal("CRLF->LF must report a conversion")
	}
	if got := backend.GetText(); got != "a\nb\n" {
		t.Fatalf("converted text wrong: %q", got)
	}
	// Nil window and nil bar stay safe.
	var nilWindow *Window
	if nilWindow.ConvertActiveLineEndings(engine.LineEndingLF) {
		t.Fatal("nil window must report no conversion")
	}
	if nilWindow.AddEOLConversionMenu(&MenuBar{}) != nil {
		t.Fatal("nil window must yield no menu")
	}
	if w.AddEOLConversionMenu(nil) != nil {
		t.Fatal("nil bar must yield no menu")
	}
}

func TestEditMenuSelectionItems(t *testing.T) {
	// Menu-driven Select All spans the whole buffer...
	w := NewWindow()
	backend := &textBackend{text: "abcdef"}
	w.AddDocument(editor.NewDocument(1, "t.txt", backend))
	menu := w.AddEditMenu(&MenuBar{})
	if menu == nil {
		t.Fatal("menu must be created")
	}
	if !menu.Invoke("Select All") {
		t.Fatal("menu Select All must run")
	}
	if start, end := backend.GetSelection(); start != 0 || end != 6 {
		t.Fatalf("menu Select All must span the buffer: (%d, %d)", start, end)
	}
	// ...and menu-driven Delete Selection removes the span.
	if !menu.Invoke("Delete Selection") {
		t.Fatal("menu Delete Selection must run")
	}
	if backend.text != "" {
		t.Fatalf("menu Delete Selection must empty the buffer: %q", backend.text)
	}
	if backend.cursor != 0 {
		t.Fatalf("caret must collapse to origin: %d", backend.cursor)
	}
	// Nil guards match the other builders.
	var nilWindow *Window
	if nilWindow.AddEditMenu(&MenuBar{}) != nil {
		t.Fatal("nil window must yield no menu")
	}
	if w.AddEditMenu(nil) != nil {
		t.Fatal("nil bar must yield no menu")
	}
}

func TestDocSwitchRefreshesSelection(t *testing.T) {
	// Opening a file with a preset span shows it in the bar at once.
	root := t.TempDir()
	p := filepath.Join(root, "note.txt")
	os.WriteFile(p, []byte("ab\r\ncd"), 0o644)
	w := NewWindow()
	backend := &textBackend{}
	backend.SetSelection(0, 2)
	if _, err := w.OpenDecodedFile(1, p, backend); err != nil {
		t.Fatal(err)
	}
	if got := w.statusBar.SelectionText(); got != "Sel 1 words, 2 chars" {
		t.Fatalf("open must refresh the bar: %q", got)
	}
	// EOL conversion keeps the span and refreshes both readouts.
	if !w.ConvertActiveLineEndings(engine.LineEndingLF) {
		t.Fatal("conversion must run")
	}
	if backend.GetText() != "ab\ncd" {
		t.Fatalf("text must convert: %q", backend.GetText())
	}
	if got := w.statusBar.SelectionText(); got != "Sel 1 words, 2 chars" {
		t.Fatalf("conversion must refresh the bar: %q", got)
	}
	// Reload re-reads the disk and re-anchors both readouts.
	os.WriteFile(p, []byte("wx yz"), 0o644)
	if !w.ReloadActiveDocument() {
		t.Fatal("reload must run")
	}
	if got := w.statusBar.SummaryText(); got != "Words 2, Chars 5" {
		t.Fatalf("reload must refresh the summary: %q", got)
	}
	if got := w.statusBar.SelectionText(); got != "Sel 1 words, 2 chars" {
		t.Fatalf("reload must refresh the bar: %q", got)
	}
}

func TestSortLinesActiveDocument(t *testing.T) {
	// Nil window, empty window, and backend-less doc sort nothing.
	var nilWindow *Window
	if nilWindow.SortLinesActiveDocument(true) {
		t.Fatal("nil window must sort nothing")
	}
	w := NewWindow()
	if w.SortLinesActiveDocument(true) {
		t.Fatal("empty window must sort nothing")
	}
	w.AddDocument(editor.NewDocument(1, "bare.txt", nil))
	if w.SortLinesActiveDocument(false) {
		t.Fatal("backend-less doc must sort nothing")
	}
	// Live buffer sorts both directions with a refreshed summary.
	v := NewWindow()
	backend := &textBackend{text: "b\na\nc"}
	v.AddDocument(editor.NewDocument(2, "t.txt", backend))
	if !v.SortLinesActiveDocument(true) {
		t.Fatal("ascending sort must report a sort")
	}
	if got := backend.GetText(); got != "a\nb\nc" {
		t.Fatalf("ascending text wrong: %q", got)
	}
	if got := v.statusBar.SummaryText(); got != "Words 3, Chars 5" {
		t.Fatalf("summary must follow the sort: %q", got)
	}
	if !v.SortLinesActiveDocument(false) {
		t.Fatal("descending sort must report a sort")
	}
	if got := backend.GetText(); got != "c\nb\na" {
		t.Fatalf("descending text wrong: %q", got)
	}
	// Menu-driven sort rewrites through the same op.
	menu := v.AddEditMenu(&MenuBar{})
	if !menu.Invoke("Sort Lines Ascending") {
		t.Fatal("menu sort must run")
	}
	if got := backend.GetText(); got != "a\nb\nc" {
		t.Fatalf("menu sort text wrong: %q", got)
	}
}

func TestBlankOperationsActiveDocument(t *testing.T) {
	// Nil window, empty window, and backend-less doc change nothing.
	var nilWindow *Window
	if nilWindow.TrimTrailingWhitespaceActiveDocument() {
		t.Fatal("nil window must trim nothing")
	}
	if nilWindow.RemoveBlankLinesActiveDocument() {
		t.Fatal("nil window must remove nothing")
	}
	w := NewWindow()
	if w.TrimTrailingWhitespaceActiveDocument() {
		t.Fatal("empty window must trim nothing")
	}
	if w.RemoveBlankLinesActiveDocument() {
		t.Fatal("empty window must remove nothing")
	}
	w.AddDocument(editor.NewDocument(1, "bare.txt", nil))
	if w.TrimTrailingWhitespaceActiveDocument() {
		t.Fatal("backend-less doc must trim nothing")
	}
	if w.RemoveBlankLinesActiveDocument() {
		t.Fatal("backend-less doc must remove nothing")
	}
	// Live buffer trims trailing runs with a refreshed summary.
	v := NewWindow()
	backend := &textBackend{text: "a  \nb\t\nc"}
	v.AddDocument(editor.NewDocument(2, "t.txt", backend))
	if !v.TrimTrailingWhitespaceActiveDocument() {
		t.Fatal("trim must report a trim")
	}
	if got := backend.GetText(); got != "a\nb\nc" {
		t.Fatalf("trimmed text wrong: %q", got)
	}
	if got := v.statusBar.SummaryText(); got != "Words 3, Chars 5" {
		t.Fatalf("summary must follow the trim: %q", got)
	}
	// Blank lines, empty or whitespace-only, drop entirely.
	u := NewWindow()
	ublank := &textBackend{text: "a\n\nb\n \nc"}
	u.AddDocument(editor.NewDocument(3, "u.txt", ublank))
	if !u.RemoveBlankLinesActiveDocument() {
		t.Fatal("removal must report a removal")
	}
	if got := ublank.GetText(); got != "a\nb\nc" {
		t.Fatalf("removed text wrong: %q", got)
	}
	// Menu-driven blank ops rewrite through the same ops.
	w2 := NewWindow()
	wb := &textBackend{text: "x \n"}
	w2.AddDocument(editor.NewDocument(4, "w.txt", wb))
	menu := w2.AddEditMenu(&MenuBar{})
	if !menu.Invoke("Trim Trailing Whitespace") {
		t.Fatal("menu trim must run")
	}
	if got := wb.GetText(); got != "x\n" {
		t.Fatalf("menu trim text wrong: %q", got)
	}
	if !menu.Invoke("Remove Blank Lines") {
		t.Fatal("menu removal must run")
	}
	if got := wb.GetText(); got != "x" {
		t.Fatalf("menu removal text wrong: %q", got)
	}
}

func TestConvertCaseActiveDocument(t *testing.T) {
	// Nil window, empty window, and backend-less doc convert nothing.
	var nilWindow *Window
	if nilWindow.ConvertCaseActiveDocument(true) {
		t.Fatal("nil window must convert nothing")
	}
	w := NewWindow()
	if w.ConvertCaseActiveDocument(true) {
		t.Fatal("empty window must convert nothing")
	}
	w.AddDocument(editor.NewDocument(1, "bare.txt", nil))
	if w.ConvertCaseActiveDocument(false) {
		t.Fatal("backend-less doc must convert nothing")
	}
	// Live buffer converts both directions.
	v := NewWindow()
	backend := &textBackend{text: "aBc\nDe"}
	v.AddDocument(editor.NewDocument(2, "t.txt", backend))
	if !v.ConvertCaseActiveDocument(true) {
		t.Fatal("upper conversion must report a conversion")
	}
	if got := backend.GetText(); got != "ABC\nDE" {
		t.Fatalf("upper text wrong: %q", got)
	}
	if !v.ConvertCaseActiveDocument(false) {
		t.Fatal("lower conversion must report a conversion")
	}
	if got := backend.GetText(); got != "abc\nde" {
		t.Fatalf("lower text wrong: %q", got)
	}
	// Menu-driven conversion rewrites through the same op.
	menu := v.AddEditMenu(&MenuBar{})
	if !menu.Invoke("Convert to UPPERCASE") {
		t.Fatal("menu upper must run")
	}
	if got := backend.GetText(); got != "ABC\nDE" {
		t.Fatalf("menu upper text wrong: %q", got)
	}
	if !menu.Invoke("Convert to lowercase") {
		t.Fatal("menu lower must run")
	}
	if got := backend.GetText(); got != "abc\nde" {
		t.Fatalf("menu lower text wrong: %q", got)
	}
}

func TestLeadingDuplicateOperationsActiveDocument(t *testing.T) {
	// Nil window, empty window, and backend-less doc change nothing.
	var nilWindow *Window
	if nilWindow.TrimLeadingWhitespaceActiveDocument() {
		t.Fatal("nil window must trim nothing")
	}
	if nilWindow.RemoveDuplicateLinesActiveDocument() {
		t.Fatal("nil window must remove nothing")
	}
	w := NewWindow()
	if w.TrimLeadingWhitespaceActiveDocument() {
		t.Fatal("empty window must trim nothing")
	}
	if w.RemoveDuplicateLinesActiveDocument() {
		t.Fatal("empty window must remove nothing")
	}
	w.AddDocument(editor.NewDocument(1, "bare.txt", nil))
	if w.TrimLeadingWhitespaceActiveDocument() {
		t.Fatal("backend-less doc must trim nothing")
	}
	if w.RemoveDuplicateLinesActiveDocument() {
		t.Fatal("backend-less doc must remove nothing")
	}
	// Live buffer trims leading runs with a refreshed summary.
	v := NewWindow()
	backend := &textBackend{text: "  a\n\tb\nc"}
	v.AddDocument(editor.NewDocument(2, "t.txt", backend))
	if !v.TrimLeadingWhitespaceActiveDocument() {
		t.Fatal("trim must report a trim")
	}
	if got := backend.GetText(); got != "a\nb\nc" {
		t.Fatalf("trimmed text wrong: %q", got)
	}
	if got := v.statusBar.SummaryText(); got != "Words 3, Chars 5" {
		t.Fatalf("summary must follow the trim: %q", got)
	}
	// Consecutive duplicates collapse; spaced repeats survive.
	u := NewWindow()
	ublank := &textBackend{text: "b\nb\na\nb"}
	u.AddDocument(editor.NewDocument(3, "u.txt", ublank))
	if !u.RemoveDuplicateLinesActiveDocument() {
		t.Fatal("removal must report a removal")
	}
	if got := ublank.GetText(); got != "b\na\nb" {
		t.Fatalf("removed text wrong: %q", got)
	}
	// Menu-driven ops rewrite through the same ops.
	w2 := NewWindow()
	wb := &textBackend{text: " x\nx"}
	w2.AddDocument(editor.NewDocument(4, "w.txt", wb))
	menu := w2.AddEditMenu(&MenuBar{})
	if !menu.Invoke("Trim Leading Whitespace") {
		t.Fatal("menu trim must run")
	}
	if got := wb.GetText(); got != "x\nx" {
		t.Fatalf("menu trim text wrong: %q", got)
	}
	if !menu.Invoke("Remove Duplicate Lines") {
		t.Fatal("menu removal must run")
	}
	if got := wb.GetText(); got != "x" {
		t.Fatalf("menu removal text wrong: %q", got)
	}
}

func TestProperSentenceCaseOperationsActiveDocument(t *testing.T) {
	// Nil window, empty window, and backend-less doc change nothing.
	var nilWindow *Window
	if nilWindow.ConvertCaseProperActiveDocument() {
		t.Fatal("nil window must convert nothing")
	}
	if nilWindow.ConvertCaseSentenceActiveDocument() {
		t.Fatal("nil window must convert nothing")
	}
	w := NewWindow()
	if w.ConvertCaseProperActiveDocument() {
		t.Fatal("empty window must convert nothing")
	}
	if w.ConvertCaseSentenceActiveDocument() {
		t.Fatal("empty window must convert nothing")
	}
	w.AddDocument(editor.NewDocument(1, "bare.txt", nil))
	if w.ConvertCaseProperActiveDocument() {
		t.Fatal("backend-less doc must convert nothing")
	}
	if w.ConvertCaseSentenceActiveDocument() {
		t.Fatal("backend-less doc must convert nothing")
	}
	// Live buffer converts to Proper Case with a refreshed summary.
	v := NewWindow()
	backend := &textBackend{text: "hello world"}
	v.AddDocument(editor.NewDocument(2, "p.txt", backend))
	if !v.ConvertCaseProperActiveDocument() {
		t.Fatal("proper conversion must report a conversion")
	}
	if got := backend.GetText(); got != "Hello World" {
		t.Fatalf("proper text wrong: %q", got)
	}
	if got := v.statusBar.SummaryText(); got != "Words 2, Chars 11" {
		t.Fatalf("summary must follow the conversion: %q", got)
	}
	// Mixed case folds down to Sentence case across sentence breaks.
	u := NewWindow()
	ublank := &textBackend{text: "hELLO. wORLD"}
	u.AddDocument(editor.NewDocument(3, "s.txt", ublank))
	if !u.ConvertCaseSentenceActiveDocument() {
		t.Fatal("sentence conversion must report a conversion")
	}
	if got := ublank.GetText(); got != "Hello. World" {
		t.Fatalf("sentence text wrong: %q", got)
	}
	// Menu-driven ops rewrite through the same ops.
	w2 := NewWindow()
	wb := &textBackend{text: "hELLO wORLD"}
	w2.AddDocument(editor.NewDocument(4, "w.txt", wb))
	menu := w2.AddEditMenu(&MenuBar{})
	if !menu.Invoke("Convert to Proper Case") {
		t.Fatal("menu proper conversion must run")
	}
	if got := wb.GetText(); got != "Hello World" {
		t.Fatalf("menu proper text wrong: %q", got)
	}
	if !menu.Invoke("Convert to Sentence case") {
		t.Fatal("menu sentence conversion must run")
	}
	if got := wb.GetText(); got != "Hello world" {
		t.Fatalf("menu sentence text wrong: %q", got)
	}
}

func TestBase64OperationsActiveDocument(t *testing.T) {
	// Nil window, empty window, and backend-less doc change nothing.
	var nilWindow *Window
	if nilWindow.Base64EncodeActiveDocument() {
		t.Fatal("nil window must encode nothing")
	}
	if nilWindow.Base64DecodeActiveDocument() {
		t.Fatal("nil window must decode nothing")
	}
	w := NewWindow()
	if w.Base64EncodeActiveDocument() {
		t.Fatal("empty window must encode nothing")
	}
	if w.Base64DecodeActiveDocument() {
		t.Fatal("empty window must decode nothing")
	}
	w.AddDocument(editor.NewDocument(1, "bare.txt", nil))
	if w.Base64EncodeActiveDocument() {
		t.Fatal("backend-less doc must encode nothing")
	}
	if w.Base64DecodeActiveDocument() {
		t.Fatal("backend-less doc must decode nothing")
	}
	// Live buffer encodes with a refreshed summary.
	v := NewWindow()
	backend := &textBackend{text: "hi"}
	v.AddDocument(editor.NewDocument(2, "b.txt", backend))
	if !v.Base64EncodeActiveDocument() {
		t.Fatal("encode must report an encode")
	}
	if got := backend.GetText(); got != "aGk=" {
		t.Fatalf("encoded text wrong: %q", got)
	}
	if got := v.statusBar.SummaryText(); got != "Words 1, Chars 4" {
		t.Fatalf("summary must follow the encode: %q", got)
	}
	// Live buffer decodes; invalid input fails closed and keeps the text.
	u := NewWindow()
	ublank := &textBackend{text: "aGk="}
	u.AddDocument(editor.NewDocument(3, "d.txt", ublank))
	if !u.Base64DecodeActiveDocument() {
		t.Fatal("decode must report a decode")
	}
	if got := ublank.GetText(); got != "hi" {
		t.Fatalf("decoded text wrong: %q", got)
	}
	bad := NewWindow()
	badBackend := &textBackend{text: "!!!"}
	bad.AddDocument(editor.NewDocument(4, "x.txt", badBackend))
	if bad.Base64DecodeActiveDocument() {
		t.Fatal("invalid input must decode nothing")
	}
	if got := badBackend.GetText(); got != "!!!" {
		t.Fatalf("invalid input must leave text untouched: %q", got)
	}
	// Menu-driven ops rewrite through the same ops.
	w2 := NewWindow()
	wb := &textBackend{text: "hi"}
	w2.AddDocument(editor.NewDocument(5, "w.txt", wb))
	menu := w2.AddEditMenu(&MenuBar{})
	if !menu.Invoke("Encode Base64") {
		t.Fatal("menu encode must run")
	}
	if got := wb.GetText(); got != "aGk=" {
		t.Fatalf("menu encoded text wrong: %q", got)
	}
	if !menu.Invoke("Decode Base64") {
		t.Fatal("menu decode must run")
	}
	if got := wb.GetText(); got != "hi" {
		t.Fatalf("menu decoded text wrong: %q", got)
	}
}

func TestDuplicateJoinLineOperationsActiveDocument(t *testing.T) {
	// Nil window, empty window, and backend-less doc change nothing.
	var nilWindow *Window
	if nilWindow.DuplicateLineActiveDocument() {
		t.Fatal("nil window must duplicate nothing")
	}
	if nilWindow.JoinLinesActiveDocument() {
		t.Fatal("nil window must join nothing")
	}
	w := NewWindow()
	if w.DuplicateLineActiveDocument() {
		t.Fatal("empty window must duplicate nothing")
	}
	if w.JoinLinesActiveDocument() {
		t.Fatal("empty window must join nothing")
	}
	w.AddDocument(editor.NewDocument(1, "bare.txt", nil))
	if w.DuplicateLineActiveDocument() {
		t.Fatal("backend-less doc must duplicate nothing")
	}
	if w.JoinLinesActiveDocument() {
		t.Fatal("backend-less doc must join nothing")
	}
	// The caret's line duplicates with a refreshed summary.
	v := NewWindow()
	backend := &textBackend{text: "a\nb"}
	v.AddDocument(editor.NewDocument(2, "d.txt", backend))
	if !v.DuplicateLineActiveDocument() {
		t.Fatal("duplicate must report a duplication")
	}
	if got := backend.GetText(); got != "a\na\nb" {
		t.Fatalf("duplicated text wrong: %q", got)
	}
	if got := v.statusBar.SummaryText(); got != "Words 3, Chars 5" {
		t.Fatalf("summary must follow the duplication: %q", got)
	}
	// A caret on the last line duplicates that line instead.
	backend.SetCursorPos(4)
	if !v.DuplicateLineActiveDocument() {
		t.Fatal("last-line duplicate must report a duplication")
	}
	if got := backend.GetText(); got != "a\na\nb\nb" {
		t.Fatalf("last-line duplicated text wrong: %q", got)
	}
	// A selection joins the lines it spans.
	u := NewWindow()
	ublank := &textBackend{text: "a\nb\nc"}
	ublank.SetSelection(0, 5)
	u.AddDocument(editor.NewDocument(3, "j.txt", ublank))
	if !u.JoinLinesActiveDocument() {
		t.Fatal("join must report a join")
	}
	if got := ublank.GetText(); got != "a b c" {
		t.Fatalf("joined text wrong: %q", got)
	}
	if got := u.statusBar.SummaryText(); got != "Words 3, Chars 5" {
		t.Fatalf("summary must follow the join: %q", got)
	}
	// With no selection the last line has nothing to join with.
	last := NewWindow()
	lastBackend := &textBackend{text: "a\nb"}
	lastBackend.SetCursorPos(3)
	last.AddDocument(editor.NewDocument(4, "l.txt", lastBackend))
	if last.JoinLinesActiveDocument() {
		t.Fatal("last-line join must report nothing")
	}
	if got := lastBackend.GetText(); got != "a\nb" {
		t.Fatalf("last-line join must leave text untouched: %q", got)
	}
	// Menu-driven ops rewrite through the same ops.
	w2 := NewWindow()
	wb := &textBackend{text: "x"}
	w2.AddDocument(editor.NewDocument(5, "w.txt", wb))
	menu := w2.AddEditMenu(&MenuBar{})
	if !menu.Invoke("Duplicate Line") {
		t.Fatal("menu duplicate must run")
	}
	if got := wb.GetText(); got != "x\nx" {
		t.Fatalf("menu duplicated text wrong: %q", got)
	}
	if !menu.Invoke("Join Lines") {
		t.Fatal("menu join must run")
	}
	if got := wb.GetText(); got != "x x" {
		t.Fatalf("menu joined text wrong: %q", got)
	}
}

func TestReverseLineOrderActiveDocument(t *testing.T) {
	// Nil window, empty window, and backend-less doc change nothing.
	var nilWindow *Window
	if nilWindow.ReverseLineOrderActiveDocument() {
		t.Fatal("nil window must reverse nothing")
	}
	w := NewWindow()
	if w.ReverseLineOrderActiveDocument() {
		t.Fatal("empty window must reverse nothing")
	}
	w.AddDocument(editor.NewDocument(1, "bare.txt", nil))
	if w.ReverseLineOrderActiveDocument() {
		t.Fatal("backend-less doc must reverse nothing")
	}
	// Live buffer reverses bottom to top with a refreshed summary.
	v := NewWindow()
	backend := &textBackend{text: "b\na\nc"}
	v.AddDocument(editor.NewDocument(2, "r.txt", backend))
	if !v.ReverseLineOrderActiveDocument() {
		t.Fatal("reversal must report a reversal")
	}
	if got := backend.GetText(); got != "c\na\nb" {
		t.Fatalf("reversed text wrong: %q", got)
	}
	if got := v.statusBar.SummaryText(); got != "Words 3, Chars 5" {
		t.Fatalf("summary must follow the reversal: %q", got)
	}
	// Menu-driven reversal rewrites through the same op.
	w2 := NewWindow()
	wb := &textBackend{text: "a\nb"}
	w2.AddDocument(editor.NewDocument(3, "w.txt", wb))
	menu := w2.AddEditMenu(&MenuBar{})
	if !menu.Invoke("Reverse Line Order") {
		t.Fatal("menu reversal must run")
	}
	if got := wb.GetText(); got != "b\na" {
		t.Fatalf("menu reversed text wrong: %q", got)
	}
}

func TestMoveLineOperationsActiveDocument(t *testing.T) {
	// Nil window, empty window, and backend-less doc change nothing.
	var nilWindow *Window
	if nilWindow.MoveLineUpActiveDocument() {
		t.Fatal("nil window must move nothing")
	}
	if nilWindow.MoveLineDownActiveDocument() {
		t.Fatal("nil window must move nothing")
	}
	w := NewWindow()
	if w.MoveLineUpActiveDocument() {
		t.Fatal("empty window must move nothing")
	}
	if w.MoveLineDownActiveDocument() {
		t.Fatal("empty window must move nothing")
	}
	w.AddDocument(editor.NewDocument(1, "bare.txt", nil))
	if w.MoveLineUpActiveDocument() {
		t.Fatal("backend-less doc must move nothing")
	}
	if w.MoveLineDownActiveDocument() {
		t.Fatal("backend-less doc must move nothing")
	}
	// The first line moves down with a refreshed summary; moving it up
	// fails closed and leaves the text untouched.
	v := NewWindow()
	backend := &textBackend{text: "a\nb\nc"}
	v.AddDocument(editor.NewDocument(2, "m.txt", backend))
	if v.MoveLineUpActiveDocument() {
		t.Fatal("first-line move up must report nothing")
	}
	if got := backend.GetText(); got != "a\nb\nc" {
		t.Fatalf("first-line move up must leave text untouched: %q", got)
	}
	if !v.MoveLineDownActiveDocument() {
		t.Fatal("move down must report a move")
	}
	if got := backend.GetText(); got != "b\na\nc" {
		t.Fatalf("moved-down text wrong: %q", got)
	}
	if got := v.statusBar.SummaryText(); got != "Words 3, Chars 5" {
		t.Fatalf("summary must follow the move: %q", got)
	}
	// The last line moves up; moving it down fails closed.
	backend.SetCursorPos(5)
	if !v.MoveLineUpActiveDocument() {
		t.Fatal("last-line move up must report a move")
	}
	if got := backend.GetText(); got != "b\nc\na" {
		t.Fatalf("moved-up text wrong: %q", got)
	}
	if v.MoveLineDownActiveDocument() {
		t.Fatal("last-line move down must report nothing")
	}
	if got := backend.GetText(); got != "b\nc\na" {
		t.Fatalf("last-line move down must leave text untouched: %q", got)
	}
	// Menu-driven ops rewrite through the same ops.
	w2 := NewWindow()
	wb := &textBackend{text: "a\nb"}
	wb.SetCursorPos(2)
	w2.AddDocument(editor.NewDocument(3, "w.txt", wb))
	menu := w2.AddEditMenu(&MenuBar{})
	if !menu.Invoke("Move Line Up") {
		t.Fatal("menu move up must run")
	}
	if got := wb.GetText(); got != "b\na" {
		t.Fatalf("menu moved-up text wrong: %q", got)
	}
	if !menu.Invoke("Move Line Up") {
		t.Fatal("menu move up again must run")
	}
	if got := wb.GetText(); got != "a\nb" {
		t.Fatalf("menu restored text wrong: %q", got)
	}
}

func TestEOLSpaceOperationsActiveDocument(t *testing.T) {
	// Nil window, empty window, and backend-less doc change nothing.
	var nilWindow *Window
	if nilWindow.EOLToSpaceActiveDocument() {
		t.Fatal("nil window must convert nothing")
	}
	if nilWindow.SpaceToEOLActiveDocument() {
		t.Fatal("nil window must convert nothing")
	}
	w := NewWindow()
	if w.EOLToSpaceActiveDocument() {
		t.Fatal("empty window must convert nothing")
	}
	if w.SpaceToEOLActiveDocument() {
		t.Fatal("empty window must convert nothing")
	}
	w.AddDocument(editor.NewDocument(1, "bare.txt", nil))
	if w.EOLToSpaceActiveDocument() {
		t.Fatal("backend-less doc must convert nothing")
	}
	if w.SpaceToEOLActiveDocument() {
		t.Fatal("backend-less doc must convert nothing")
	}
	// Mixed line endings convert to spaces with a refreshed summary.
	v := NewWindow()
	backend := &textBackend{text: "a\r\nb\nc\rd"}
	v.AddDocument(editor.NewDocument(2, "e.txt", backend))
	if !v.EOLToSpaceActiveDocument() {
		t.Fatal("EOL conversion must report a conversion")
	}
	if got := backend.GetText(); got != "a b c d" {
		t.Fatalf("EOL converted text wrong: %q", got)
	}
	if got := v.statusBar.SummaryText(); got != "Words 4, Chars 7" {
		t.Fatalf("summary must follow the conversion: %q", got)
	}
	// Space runs become newline runs with no collapsing.
	u := NewWindow()
	ublank := &textBackend{text: "a  b"}
	u.AddDocument(editor.NewDocument(3, "s.txt", ublank))
	if !u.SpaceToEOLActiveDocument() {
		t.Fatal("space conversion must report a conversion")
	}
	if got := ublank.GetText(); got != "a\n\nb" {
		t.Fatalf("space converted text wrong: %q", got)
	}
	// Menu-driven ops rewrite through the same ops.
	w2 := NewWindow()
	wb := &textBackend{text: "a\nb"}
	w2.AddDocument(editor.NewDocument(4, "w.txt", wb))
	menu := w2.AddEditMenu(&MenuBar{})
	if !menu.Invoke("EOL to Space") {
		t.Fatal("menu EOL conversion must run")
	}
	if got := wb.GetText(); got != "a b" {
		t.Fatalf("menu EOL converted text wrong: %q", got)
	}
	if !menu.Invoke("Space to EOL") {
		t.Fatal("menu space conversion must run")
	}
	if got := wb.GetText(); got != "a\nb" {
		t.Fatalf("menu space converted text wrong: %q", got)
	}
}

func TestDeleteLineActiveDocument(t *testing.T) {
	// Nil window, empty window, and backend-less doc change nothing.
	var nilWindow *Window
	if nilWindow.DeleteLineActiveDocument() {
		t.Fatal("nil window must delete nothing")
	}
	w := NewWindow()
	if w.DeleteLineActiveDocument() {
		t.Fatal("empty window must delete nothing")
	}
	w.AddDocument(editor.NewDocument(1, "bare.txt", nil))
	if w.DeleteLineActiveDocument() {
		t.Fatal("backend-less doc must delete nothing")
	}
	// The caret's line deletes with a refreshed summary.
	v := NewWindow()
	backend := &textBackend{text: "a\nb\nc"}
	v.AddDocument(editor.NewDocument(2, "d.txt", backend))
	if !v.DeleteLineActiveDocument() {
		t.Fatal("deletion must report a deletion")
	}
	if got := backend.GetText(); got != "b\nc" {
		t.Fatalf("deleted text wrong: %q", got)
	}
	if got := v.statusBar.SummaryText(); got != "Words 2, Chars 3" {
		t.Fatalf("summary must follow the deletion: %q", got)
	}
	// A caret on the last line deletes that line instead.
	backend.SetCursorPos(3)
	if !v.DeleteLineActiveDocument() {
		t.Fatal("last-line deletion must report a deletion")
	}
	if got := backend.GetText(); got != "b" {
		t.Fatalf("last-line deleted text wrong: %q", got)
	}
	// Menu-driven deletion rewrites through the same op.
	w2 := NewWindow()
	wb := &textBackend{text: "a\nb"}
	wb.SetCursorPos(2)
	w2.AddDocument(editor.NewDocument(3, "w.txt", wb))
	menu := w2.AddEditMenu(&MenuBar{})
	if !menu.Invoke("Delete Line") {
		t.Fatal("menu deletion must run")
	}
	if got := wb.GetText(); got != "a" {
		t.Fatalf("menu deleted text wrong: %q", got)
	}
}

func TestTabSpaceOperationsActiveDocument(t *testing.T) {
	// Nil window, empty window, and backend-less doc change nothing.
	var nilWindow *Window
	if nilWindow.TabToSpaceActiveDocument() {
		t.Fatal("nil window must convert nothing")
	}
	if nilWindow.SpaceToTabActiveDocument() {
		t.Fatal("nil window must convert nothing")
	}
	w := NewWindow()
	if w.TabToSpaceActiveDocument() {
		t.Fatal("empty window must convert nothing")
	}
	if w.SpaceToTabActiveDocument() {
		t.Fatal("empty window must convert nothing")
	}
	w.AddDocument(editor.NewDocument(1, "bare.txt", nil))
	if w.TabToSpaceActiveDocument() {
		t.Fatal("backend-less doc must convert nothing")
	}
	if w.SpaceToTabActiveDocument() {
		t.Fatal("backend-less doc must convert nothing")
	}
	// Tabs expand with a refreshed summary.
	v := NewWindow()
	backend := &textBackend{text: "\ta"}
	v.AddDocument(editor.NewDocument(2, "t.txt", backend))
	if !v.TabToSpaceActiveDocument() {
		t.Fatal("tab conversion must report a conversion")
	}
	if got := backend.GetText(); got != "    a" {
		t.Fatalf("tab converted text wrong: %q", got)
	}
	if got := v.statusBar.SummaryText(); got != "Words 1, Chars 5" {
		t.Fatalf("summary must follow the conversion: %q", got)
	}
	// Leading space runs collapse back into tabs.
	u := NewWindow()
	ublank := &textBackend{text: "    a"}
	u.AddDocument(editor.NewDocument(3, "s.txt", ublank))
	if !u.SpaceToTabActiveDocument() {
		t.Fatal("space conversion must report a conversion")
	}
	if got := ublank.GetText(); got != "\ta" {
		t.Fatalf("space converted text wrong: %q", got)
	}
	// Menu-driven ops rewrite through the same ops.
	w2 := NewWindow()
	wb := &textBackend{text: "\ta"}
	w2.AddDocument(editor.NewDocument(4, "w.txt", wb))
	menu := w2.AddEditMenu(&MenuBar{})
	if !menu.Invoke("TAB to Space") {
		t.Fatal("menu tab conversion must run")
	}
	if got := wb.GetText(); got != "    a" {
		t.Fatalf("menu tab converted text wrong: %q", got)
	}
	if !menu.Invoke("Space to TAB") {
		t.Fatal("menu space conversion must run")
	}
	if got := wb.GetText(); got != "\ta" {
		t.Fatalf("menu space converted text wrong: %q", got)
	}
}

func TestSplitLinesOperationsActiveDocument(t *testing.T) {
	// Nil window, empty window, backend-less doc, and non-positive
	// widths split nothing.
	var nilWindow *Window
	if nilWindow.SplitLinesActiveDocument(5) {
		t.Fatal("nil window must split nothing")
	}
	w := NewWindow()
	if w.SplitLinesActiveDocument(5) {
		t.Fatal("empty window must split nothing")
	}
	w.AddDocument(editor.NewDocument(1, "bare.txt", nil))
	if w.SplitLinesActiveDocument(5) {
		t.Fatal("backend-less doc must split nothing")
	}
	w2 := NewWindow()
	backend := &textBackend{text: "aaa bbb ccc"}
	w2.AddDocument(editor.NewDocument(2, "s.txt", backend))
	if w2.SplitLinesActiveDocument(0) {
		t.Fatal("zero width must split nothing")
	}
	if w2.SplitLinesActiveDocument(-1) {
		t.Fatal("negative width must split nothing")
	}
	if got := backend.GetText(); got != "aaa bbb ccc" {
		t.Fatalf("invalid widths must leave text untouched: %q", got)
	}
	// Overlong lines split at word boundaries with a refreshed summary.
	v := NewWindow()
	vbackend := &textBackend{text: "aaa bbb ccc"}
	v.AddDocument(editor.NewDocument(3, "v.txt", vbackend))
	if !v.SplitLinesActiveDocument(5) {
		t.Fatal("split must report a split")
	}
	if got := vbackend.GetText(); got != "aaa\nbbb\nccc" {
		t.Fatalf("split text wrong: %q", got)
	}
	if got := v.statusBar.SummaryText(); got != "Words 3, Chars 11" {
		t.Fatalf("summary must follow the split: %q", got)
	}
	// Menu-driven split uses the default width on an overlong line.
	m := NewWindow()
	long := strings.Repeat("x", 41) + " " + strings.Repeat("y", 41)
	mbackend := &textBackend{text: long}
	m.AddDocument(editor.NewDocument(4, "w.txt", mbackend))
	menu := m.AddEditMenu(&MenuBar{})
	if !menu.Invoke("Split Lines") {
		t.Fatal("menu split must run")
	}
	if got := mbackend.GetText(); got != strings.Repeat("x", 41)+"\n"+strings.Repeat("y", 41) {
		t.Fatalf("menu split text wrong: %q", got)
	}
}

func TestInsertDateTimeActiveDocument(t *testing.T) {
	// Nil window, empty window, and backend-less doc change nothing.
	var nilWindow *Window
	if nilWindow.InsertDateTimeActiveDocument() {
		t.Fatal("nil window must insert nothing")
	}
	w := NewWindow()
	if w.InsertDateTimeActiveDocument() {
		t.Fatal("empty window must insert nothing")
	}
	w.AddDocument(editor.NewDocument(1, "bare.txt", nil))
	if w.InsertDateTimeActiveDocument() {
		t.Fatal("backend-less doc must insert nothing")
	}
	// The 19-char stamp lands at the caret with the caret parked after
	// it; the stamp carries exactly one space, so the word count is
	// deterministic whatever the clock says.
	v := NewWindow()
	backend := &textBackend{text: "ab"}
	backend.SetCursorPos(1)
	v.AddDocument(editor.NewDocument(2, "d.txt", backend))
	if !v.InsertDateTimeActiveDocument() {
		t.Fatal("insertion must report an insertion")
	}
	got := backend.GetText()
	if len(got) != 21 || !strings.HasPrefix(got, "a") || !strings.HasSuffix(got, "b") {
		t.Fatalf("inserted text wrong: %q", got)
	}
	if pos := backend.GetCursorPos(); pos != 20 {
		t.Fatalf("caret must park after the 19-char stamp: %d", pos)
	}
	if summary := v.statusBar.SummaryText(); summary != "Words 2, Chars 21" {
		t.Fatalf("summary must follow the insertion: %q", summary)
	}
	// Menu-driven insertion rewrites through the same op.
	w2 := NewWindow()
	wb := &textBackend{text: "xy"}
	w2.AddDocument(editor.NewDocument(3, "w.txt", wb))
	menu := w2.AddEditMenu(&MenuBar{})
	if !menu.Invoke("Date Time") {
		t.Fatal("menu insertion must run")
	}
	if got := wb.GetText(); len(got) != 21 || !strings.HasSuffix(got, "xy") {
		t.Fatalf("menu inserted text wrong: %q", got)
	}
	if pos := wb.GetCursorPos(); pos != 19 {
		t.Fatalf("menu insertion must park the caret after the stamp: %d", pos)
	}
}

func TestReadOnlyOperationsActiveDocument(t *testing.T) {
	// Nil window and empty window lock and unlock nothing.
	var nilWindow *Window
	if nilWindow.SetReadOnlyActiveDocument() {
		t.Fatal("nil window must lock nothing")
	}
	if nilWindow.ClearReadOnlyActiveDocument() {
		t.Fatal("nil window must unlock nothing")
	}
	w := NewWindow()
	if w.SetReadOnlyActiveDocument() {
		t.Fatal("empty window must lock nothing")
	}
	if w.ClearReadOnlyActiveDocument() {
		t.Fatal("empty window must unlock nothing")
	}
	// Locking needs no backend: the flag lives on the document.
	w.AddDocument(editor.NewDocument(1, "bare.txt", nil))
	if !w.SetReadOnlyActiveDocument() {
		t.Fatal("backend-less doc must lock")
	}
	if !w.ClearReadOnlyActiveDocument() {
		t.Fatal("backend-less doc must unlock")
	}
	// Locking flips the flag idempotently and gates Save All.
	root := t.TempDir()
	p := filepath.Join(root, "ro.txt")
	writeRaw(t, p, []byte("data"))
	v := NewWindow()
	backend := &textBackend{}
	if _, err := v.OpenDecodedFile(2, p, backend); err != nil {
		t.Fatal(err)
	}
	if !v.SetReadOnlyActiveDocument() {
		t.Fatal("lock must report a lock")
	}
	if v.SetReadOnlyActiveDocument() {
		t.Fatal("second lock must report nothing")
	}
	if n := v.SaveAllDocuments(); n != 0 {
		t.Fatalf("locked doc must save nothing: %d", n)
	}
	if !v.ClearReadOnlyActiveDocument() {
		t.Fatal("unlock must report an unlock")
	}
	if v.ClearReadOnlyActiveDocument() {
		t.Fatal("second unlock must report nothing")
	}
	if n := v.SaveAllDocuments(); n != 1 {
		t.Fatalf("unlocked doc must save: %d", n)
	}
	// Menu-driven ops flip the same flag.
	w2 := NewWindow()
	w2.AddDocument(editor.NewDocument(3, "w.txt", &textBackend{}))
	menu := w2.AddEditMenu(&MenuBar{})
	if !menu.Invoke("Set Read-Only") {
		t.Fatal("menu lock must run")
	}
	if !menu.Invoke("Clear Read-Only") {
		t.Fatal("menu unlock must run")
	}
}

func TestSaveCopyAsActiveDocument(t *testing.T) {
	// Nil window, empty path, empty window, and backend-less doc copy nothing.
	var nilWindow *Window
	if nilWindow.SaveCopyAsActiveDocument("c.txt") {
		t.Fatal("nil window must copy nothing")
	}
	w := NewWindow()
	if w.SaveCopyAsActiveDocument("c.txt") {
		t.Fatal("empty window must copy nothing")
	}
	if w.SaveCopyAsActiveDocument("") {
		t.Fatal("empty path must copy nothing")
	}
	w.AddDocument(editor.NewDocument(1, "bare.txt", nil))
	if w.SaveCopyAsActiveDocument("c.txt") {
		t.Fatal("backend-less doc must copy nothing")
	}
	// Untitled buffer copies out while pointing nowhere afterwards.
	root := t.TempDir()
	dest := filepath.Join(root, "copy.txt")
	v := NewWindow()
	v.AddDocument(editor.NewDocument(2, "", &textBackend{text: "hi"}))
	if !v.SaveCopyAsActiveDocument(dest) {
		t.Fatal("copy must report a copy")
	}
	if raw, err := os.ReadFile(dest); err != nil || string(raw) != "hi" {
		t.Fatalf("copy must carry the text: %q, %v", raw, err)
	}
	if got := v.GetActiveDocument().FileName; got != "" {
		t.Fatalf("buffer must stay untitled: %q", got)
	}
	// Read-only documents copy fine with origin and flags untouched.
	origin := filepath.Join(root, "origin.txt")
	os.WriteFile(origin, []byte("keep"), 0o644)
	u := NewWindow()
	backend := &textBackend{}
	if _, err := u.OpenDecodedFile(3, origin, backend); err != nil {
		t.Fatal(err)
	}
	doc := u.GetActiveDocument()
	doc.ReadOnly = true
	shadow := filepath.Join(root, "shadow.txt")
	if !u.SaveCopyAsActiveDocument(shadow) {
		t.Fatal("read-only copy must report a copy")
	}
	if raw, err := os.ReadFile(shadow); err != nil || string(raw) != "keep" {
		t.Fatalf("shadow must carry the text: %q, %v", raw, err)
	}
	if raw, err := os.ReadFile(origin); err != nil || string(raw) != "keep" {
		t.Fatalf("origin must stay untouched: %q, %v", raw, err)
	}
	if doc.FileName != origin || !doc.ReadOnly {
		t.Fatalf("buffer must keep path and flag: %+v", doc)
	}
	// BOM documents copy the BOM along.
	bommed := filepath.Join(root, "bom.txt")
	os.WriteFile(bommed, append([]byte{0xEF, 0xBB, 0xBF}, []byte("hi")...), 0o644)
	b := NewWindow()
	if _, err := b.OpenDecodedFile(4, bommed, &textBackend{}); err != nil {
		t.Fatal(err)
	}
	bdoc := b.GetActiveDocument()
	if bdoc.Encoding != "UTF-8" || !bdoc.HasBOM {
		t.Fatalf("codec not recorded: %+v", bdoc)
	}
	out := filepath.Join(root, "out.txt")
	if !b.SaveCopyAsActiveDocument(out) {
		t.Fatal("BOM copy must report a copy")
	}
	if raw, err := os.ReadFile(out); err != nil || string(raw) != "\xef\xbb\xbfhi" {
		t.Fatalf("copy must carry the BOM: %q, %v", raw, err)
	}
}
