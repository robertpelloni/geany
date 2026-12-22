package bobgui

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/geany/geany-go/editor"
)

func TestSaveActiveDocument(t *testing.T) {
	// No window, no document, no backend, no path: nothing to save.
	var nilWindow *Window
	if nilWindow.SaveActiveDocument() {
		t.Fatal("nil window must report no save")
	}
	w := NewWindow()
	if w.SaveActiveDocument() {
		t.Fatal("empty window must report no save")
	}
	w.AddDocument(editor.NewDocument(1, "bare.txt", nil))
	if w.SaveActiveDocument() {
		t.Fatal("backend-less doc must report no save")
	}
	w.AddDocument(editor.NewDocument(2, "", &textBackend{text: "x"}))
	if w.SaveActiveDocument() {
		t.Fatal("active doc is still the backend-less one")
	}
}

func TestSaveActiveDocumentRoundTrip(t *testing.T) {
	root := t.TempDir()
	p := filepath.Join(root, "utf16le.txt")
	os.WriteFile(p, []byte{0xFF, 0xFE, 'h', 0x00, 'i', 0x00}, 0o644)
	w := NewWindow()
	backend := &textBackend{}
	if _, err := w.OpenDecodedFile(1, p, backend); err != nil {
		t.Fatal(err)
	}
	backend.text = "hi!"
	if !w.SaveActiveDocument() {
		t.Fatal("save must report a save")
	}
	disk, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	want := []byte{0xFF, 0xFE, 'h', 0x00, 'i', 0x00, '!', 0x00}
	if string(disk) != string(want) {
		t.Fatalf("round-trip bytes wrong: %v", disk)
	}
	// Read-only documents fail closed without touching the file.
	doc := w.GetActiveDocument()
	doc.ReadOnly = true
	backend.text = "changed"
	if w.SaveActiveDocument() {
		t.Fatal("read-only save must fail")
	}
	disk, _ = os.ReadFile(p)
	if string(disk) != string(want) {
		t.Fatalf("failed save must not touch the file: %v", disk)
	}
}

func TestFileMenuSaveItem(t *testing.T) {
	w := NewWindow()
	menu := w.AddFileMenu(&MenuBar{})
	if menu == nil {
		t.Fatal("menu must be created")
	}
	items := menu.Items()
	if len(items) != 5 || items[0].Title != "Save" || items[1].Title != "Save All" || items[2].Title != "Reload" || items[3].Title != "Close" || items[4].Title != "Close All" {
		t.Fatalf("File menu must hold Save, Save All, Reload, Close, Close All: %+v", items)
	}
	if items[0].Shortcut != "CTRL+S" {
		t.Fatalf("Save item must show the mapper shortcut: %q", items[0].Shortcut)
	}
	// New File items surface their mapper shortcuts; unbound actions show none.
	if items[1].Shortcut != "CTRL+SHIFT+S" || items[2].Shortcut != "" || items[3].Shortcut != "CTRL+W" || items[4].Shortcut != "" {
		t.Fatalf("File items must show live shortcuts: %+v", items)
	}
	// Invoke runs the bound save even with nothing open.
	if !menu.Invoke("Save") {
		t.Fatal("Invoke must run the Save action")
	}
	// Remapping save updates what a fresh menu shows.
	if err := w.Keybindings().SetShortcut("save", "ctrl+alt+s"); err != nil {
		t.Fatal(err)
	}
	fresh := w.AddFileMenu(&MenuBar{})
	if got := fresh.Items()[0].Shortcut; got != "CTRL+ALT+S" {
		t.Fatalf("remapped shortcut must surface: %q", got)
	}
	// Remapping close updates what a fresh menu shows.
	if err := w.Keybindings().SetShortcut("close", "ctrl+q"); err != nil {
		t.Fatal(err)
	}
	if got := w.AddFileMenu(&MenuBar{}).Items()[3].Shortcut; got != "CTRL+Q" {
		t.Fatalf("remapped close must surface: %q", got)
	}
	// End to end: open, edit, invoke the menu item, file updates.
	root := t.TempDir()
	p := filepath.Join(root, "note.txt")
	os.WriteFile(p, []byte("v1"), 0o644)
	backend := &textBackend{}
	if _, err := w.OpenDecodedFile(1, p, backend); err != nil {
		t.Fatal(err)
	}
	backend.text = "v2"
	if !fresh.Invoke("Save") {
		t.Fatal("menu Save must run against the open doc")
	}
	disk, _ := os.ReadFile(p)
	if string(disk) != "v2" {
		t.Fatalf("menu Save must write the file: %q", disk)
	}
	// Close and Close All items act on the window through the menu.
	c := NewWindow()
	q1 := filepath.Join(root, "q1.txt")
	q2 := filepath.Join(root, "q2.txt")
	os.WriteFile(q1, []byte("Q1"), 0o644)
	os.WriteFile(q2, []byte("Q2"), 0o644)
	if _, err := c.OpenDecodedFile(1, q1, &textBackend{}); err != nil {
		t.Fatal(err)
	}
	if _, err := c.OpenDecodedFile(2, q2, &textBackend{}); err != nil {
		t.Fatal(err)
	}
	cmenu := c.AddFileMenu(&MenuBar{})
	if !cmenu.Invoke("Close") {
		t.Fatal("menu Close must run")
	}
	if head, ok := c.RecentFiles().MostRecent(); !ok || head != q1 {
		t.Fatalf("menu Close must track the closed path: %q, %v", head, ok)
	}
	if got := c.GetActiveDocument(); got == nil || got.FileName != q2 {
		t.Fatalf("menu Close must advance to the next doc: %+v", got)
	}
	if !cmenu.Invoke("Close All") {
		t.Fatal("menu Close All must run")
	}
	if c.GetActiveDocument() != nil {
		t.Fatal("menu Close All must empty the window")
	}
	// Nil window and nil bar yield no menu.
	var nilWindow *Window
	if nilWindow.AddFileMenu(&MenuBar{}) != nil {
		t.Fatal("nil window must yield no menu")
	}
	if w.AddFileMenu(nil) != nil {
		t.Fatal("nil bar must yield no menu")
	}
}

func TestSaveActiveDocumentUnknownCodec(t *testing.T) {
	root := t.TempDir()
	p := filepath.Join(root, "raw.bin")
	w := NewWindow()
	doc := editor.NewDocument(1, p, &textBackend{text: "Y"})
	doc.Encoding = "Unknown"
	w.AddDocument(doc)
	if !w.SaveActiveDocument() {
		t.Fatal("unknown codec must save raw bytes")
	}
	disk, err := os.ReadFile(p)
	if err != nil || string(disk) != "Y" {
		t.Fatalf("raw bytes wrong: %q, %v", disk, err)
	}
}

func TestSaveAllDocuments(t *testing.T) {
	// Nil and empty windows save nothing.
	var nilWindow *Window
	if got := nilWindow.SaveAllDocuments(); got != 0 {
		t.Fatalf("nil window must save nothing: %d", got)
	}
	if got := NewWindow().SaveAllDocuments(); got != 0 {
		t.Fatalf("empty window must save nothing: %d", got)
	}
	// Mixed window: the two writable docs write, while untitled,
	// backend-less, and read-only docs are skipped without aborting
	// the rest and without creating files.
	root := t.TempDir()
	f1 := filepath.Join(root, "one.txt")
	f2 := filepath.Join(root, "two.txt")
	f4 := filepath.Join(root, "locked.txt")
	ghost := filepath.Join(root, "ghost.txt")
	os.WriteFile(f1, []byte("old1"), 0o644)
	os.WriteFile(f2, []byte("old2"), 0o644)
	os.WriteFile(f4, []byte("orig"), 0o644)
	b1 := &textBackend{text: "n1"}
	b2 := &textBackend{text: "n2"}
	w := NewWindow()
	w.AddDocument(editor.NewDocument(1, f1, b1))
	w.AddDocument(editor.NewDocument(2, "", &textBackend{text: "u"}))
	w.AddDocument(editor.NewDocument(3, ghost, nil))
	locked := editor.NewDocument(4, f4, &textBackend{text: "changed"})
	locked.ReadOnly = true
	w.AddDocument(locked)
	w.AddDocument(editor.NewDocument(5, f2, b2))
	if got := w.SaveAllDocuments(); got != 2 {
		t.Fatalf("save-all must save exactly the writable docs: %d", got)
	}
	if disk, _ := os.ReadFile(f1); string(disk) != "n1" {
		t.Fatalf("first doc must write: %q", disk)
	}
	if disk, _ := os.ReadFile(f2); string(disk) != "n2" {
		t.Fatalf("second doc must write: %q", disk)
	}
	if disk, _ := os.ReadFile(f4); string(disk) != "orig" {
		t.Fatalf("read-only doc must stay untouched: %q", disk)
	}
	if _, err := os.Stat(ghost); !os.IsNotExist(err) {
		t.Fatalf("skipped doc must create no file: %v", err)
	}
	// The menu item runs the same path: edit, invoke, file updates.
	b1.text = "n1b"
	menu := w.AddFileMenu(&MenuBar{})
	if !menu.Invoke("Save All") {
		t.Fatal("menu Save All must run")
	}
	if disk, _ := os.ReadFile(f1); string(disk) != "n1b" {
		t.Fatalf("menu Save All must write the file: %q", disk)
	}
}

func TestReloadActiveDocument(t *testing.T) {
	// Nil, empty, and pathless windows reload nothing.
	var nilWindow *Window
	if nilWindow.ReloadActiveDocument() {
		t.Fatal("nil window must reload nothing")
	}
	w := NewWindow()
	if w.ReloadActiveDocument() {
		t.Fatal("empty window must reload nothing")
	}
	w.AddDocument(editor.NewDocument(1, "", &textBackend{text: "u"}))
	if w.ReloadActiveDocument() {
		t.Fatal("pathless doc must reload nothing")
	}
	// An external disk change wins over unsaved backend edits.
	root := t.TempDir()
	p := filepath.Join(root, "live.txt")
	os.WriteFile(p, []byte("v1"), 0o644)
	v := NewWindow()
	backend := &textBackend{}
	if _, err := v.OpenDecodedFile(1, p, backend); err != nil {
		t.Fatal(err)
	}
	backend.text = "dirty"
	os.WriteFile(p, []byte("v2-external"), 0o644)
	if !v.ReloadActiveDocument() {
		t.Fatal("reload must report a reload")
	}
	if backend.GetText() != "v2-external" {
		t.Fatalf("reload must take the disk content: %q", backend.GetText())
	}
	// A vanished file fails closed with the backend text preserved.
	os.Remove(p)
	backend.text = "dirty2"
	if v.ReloadActiveDocument() {
		t.Fatal("missing file must not reload")
	}
	if backend.GetText() != "dirty2" {
		t.Fatalf("failed reload must preserve the backend: %q", backend.GetText())
	}
	// The menu item runs the same path.
	os.WriteFile(p, []byte("v3"), 0o644)
	menu := v.AddFileMenu(&MenuBar{})
	if !menu.Invoke("Reload") {
		t.Fatal("menu Reload must run")
	}
	if backend.GetText() != "v3" {
		t.Fatalf("menu Reload must refresh content: %q", backend.GetText())
	}
}

func TestSaveActiveDocumentAs(t *testing.T) {
	// Nil window, empty path, and document-less windows save nothing.
	var nilWindow *Window
	if nilWindow.SaveActiveDocumentAs(filepath.Join(t.TempDir(), "x.txt")) {
		t.Fatal("nil window must report no save")
	}
	w := NewWindow()
	if w.SaveActiveDocumentAs("") {
		t.Fatal("empty path must report no save")
	}
	if w.SaveActiveDocumentAs(filepath.Join(t.TempDir(), "nobody.txt")) {
		t.Fatal("empty window must report no save")
	}
	// Untitled buffers gain the new path and keep it afterwards.
	root := t.TempDir()
	dst := filepath.Join(root, "renamed.txt")
	doc := editor.NewDocument(1, "", &textBackend{text: "hello"})
	w.AddDocument(doc)
	if !w.SaveActiveDocumentAs(dst) {
		t.Fatal("save-as must report a save")
	}
	if disk, err := os.ReadFile(dst); err != nil || string(disk) != "hello" {
		t.Fatalf("save-as bytes wrong: %q, %v", disk, err)
	}
	if doc.FileName != dst || doc.ReadOnly {
		t.Fatalf("buffer must keep the new writable path: %+v", doc)
	}
	// A read-only source still saves to a fresh destination while the
	// origin file stays untouched; afterwards plain Save follows the
	// new path, proving the buffer really moved.
	v := NewWindow()
	src := filepath.Join(root, "orig.txt")
	os.WriteFile(src, []byte("v1"), 0o644)
	backend := &textBackend{}
	if _, err := v.OpenDecodedFile(2, src, backend); err != nil {
		t.Fatal(err)
	}
	moved := filepath.Join(root, "moved.txt")
	odoc := v.GetActiveDocument()
	odoc.ReadOnly = true
	backend.text = "v2"
	if !v.SaveActiveDocumentAs(moved) {
		t.Fatal("read-only save-as must succeed to a new path")
	}
	if disk, _ := os.ReadFile(src); string(disk) != "v1" {
		t.Fatalf("save-as must not touch the origin: %q", disk)
	}
	if disk, _ := os.ReadFile(moved); string(disk) != "v2" {
		t.Fatalf("save-as must write the destination: %q", disk)
	}
	backend.text = "v3"
	if !v.SaveActiveDocument() {
		t.Fatal("Save must follow the buffer to its new path")
	}
	if disk, _ := os.ReadFile(moved); string(disk) != "v3" {
		t.Fatalf("post-move Save must write the new path: %q", disk)
	}
}
