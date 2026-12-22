package bobgui

import (
	"fmt"
	"github.com/geany/geany-go/editor"
	"github.com/geany/geany-go/keybindings"
	"github.com/geany/geany-go/ui"
)

// App is the bobgui (GTK) implementation of the ui.Application interface.
// It bridges the Go ui layer with the native C++ GTK backend via FFI.
type App struct {
	mainWindow *Window
	isRunning  bool
}

// NewApp creates a new bobgui application instance.
func NewApp() ui.Application {
	return &App{
		mainWindow: NewWindow(),
		isRunning:  false,
	}
}

func (a *App) Init(args []string) error {
	fmt.Println("[bobgui] Initializing GTK subsystem...")
	// In a complete implementation, this would call C.gtk_init via CGO.
	return nil
}

func (a *App) Run() int {
	fmt.Println("[bobgui] Starting GTK main event loop...")
	a.isRunning = true
	// Mocking GTK main loop via C.gtk_main()
	return 0
}

func (a *App) Quit() {
	fmt.Println("[bobgui] Shutting down GTK subsystem...")
	if a.isRunning {
		// Mocking C.gtk_main_quit()
		a.isRunning = false
	}
}

func (a *App) MainWindow() ui.Window {
	return a.mainWindow
}

// -----------------------------------------------------------------------------
// Window Implementation
// -----------------------------------------------------------------------------

type Window struct {
	title     string
	docs      []*editor.Document
	tabWidget *TabWidget
	statusBar *StatusBar
	searchBar *SearchBar
	theme     *editor.ThemeManager
	configuratorOpen bool
	configuratorDlg *StyleConfiguratorDialog
	dashboard *ui.Dashboard
	keybindings *keybindings.Manager
	shortcutMapperOpen bool
	recent *editor.RecentFiles
	findDialog *ui.FindDialog
}

func NewWindow() *Window {
	return &Window{
		title:     "Geany Ultra (bobgui)",
		docs:      make([]*editor.Document, 0),
		tabWidget: NewTabWidget(),
		statusBar: NewStatusBar(),
		searchBar: NewSearchBar(),
	}
}

func (w *Window) SetTitle(title string) {
	w.title = title
	fmt.Printf("[bobgui] Window title set to: %s\n", title)
}

func (w *Window) Show() {
	fmt.Println("[bobgui] Window shown.")
}

func (w *Window) Hide() {
	fmt.Println("[bobgui] Window hidden.")
}

func (w *Window) AddDocument(doc *editor.Document) ui.EditorWidget {
	w.docs = append(w.docs, doc)
	w.tabWidget.AddTab(doc.BaseName)
	w.statusBar.SetFileType(doc.BaseName)
	fmt.Printf("[bobgui] Document added to Window: %s\n", doc.BaseName)
	return NewEditorWidget()
}

func (w *Window) GetActiveDocument() *editor.Document {
	if len(w.docs) > 0 {
		return w.docs[0] // Stub: return first doc
	}
	return nil
}

func (w *Window) GetTabWidget() *TabWidget {
	return w.tabWidget
}

func (w *Window) GetStatusBar() *StatusBar {
	return w.statusBar
}

func (w *Window) GetSearchBar() *SearchBar {
	return w.searchBar
}

func (w *Window) CreateMenuBar() ui.MenuBar {
	return &MenuBar{}
}

func (w *Window) CreateToolBar() ui.Toolbar {
	return &Toolbar{}
}

// -----------------------------------------------------------------------------
// EditorWidget Implementation
// -----------------------------------------------------------------------------

type Editor struct {
	text string
	multiLineTabs bool
	documentMap bool
	wordWrap bool
	whitespace bool
	endOfLine bool
	indentGuideline bool
	lineNumbers bool
}

func NewEditorWidget() ui.EditorWidget {
	return &Editor{}
}

func (e *Editor) SetText(text string) { e.text = text }
func (e *Editor) GetText() string     { return e.text }
func (e *Editor) AppendText(text string) { e.text += text }
func (e *Editor) ClearAll()           { e.text = "" }
func (e *Editor) SetReadOnly(ro bool) {}
func (e *Editor) GetLineCount() int   { return 1 }

func (e *Editor) EnableMultiLineTabs(enable bool) {
	e.multiLineTabs = enable
	fmt.Printf("[bobgui] MultiLineTabs parity feature: %v\n", enable)
}

func (e *Editor) IsMultiLineTabsEnabled() bool { return e.multiLineTabs }

func (e *Editor) ShowDocumentMap(show bool) {
	e.documentMap = show
	fmt.Printf("[bobgui] DocumentMap parity feature: %v\n", show)
}

func (e *Editor) IsDocumentMapVisible() bool { return e.documentMap }

func (e *Editor) SetWordWrap(enable bool) {
	e.wordWrap = enable
	fmt.Printf("[bobgui] WordWrap parity feature: %v\n", enable)
}

func (e *Editor) IsWordWrapEnabled() bool { return e.wordWrap }

func (e *Editor) ShowWhitespace(show bool) {
	e.whitespace = show
	fmt.Printf("[bobgui] Whitespace parity feature: %v\n", show)
}

func (e *Editor) IsWhitespaceVisible() bool { return e.whitespace }

func (e *Editor) ShowEndOfLine(show bool) {
	e.endOfLine = show
	fmt.Printf("[bobgui] EndOfLine parity feature: %v\n", show)
}

func (e *Editor) IsEndOfLineVisible() bool { return e.endOfLine }

func (e *Editor) ShowIndentGuideline(show bool) {
	e.indentGuideline = show
	fmt.Printf("[bobgui] IndentGuideline parity feature: %v\n", show)
}

func (e *Editor) IsIndentGuidelineVisible() bool { return e.indentGuideline }

func (e *Editor) ShowLineNumbers(show bool) {
	e.lineNumbers = show
	fmt.Printf("[bobgui] LineNumbers parity feature: %v\n", show)
}

func (e *Editor) IsLineNumbersVisible() bool { return e.lineNumbers }

// -----------------------------------------------------------------------------
// Menus & Toolbars (Menu records entries so items execute truthfully;
// Toolbar is still a stub pending native button bindings)
// -----------------------------------------------------------------------------

type MenuBar struct{}
func (m *MenuBar) AddMenu(title string) ui.Menu { return &Menu{} }

// MenuItem is one recorded menu entry. Separator marks a visual divider;
// a nil Action means informational, and Invoke reports false for it.
type MenuItem struct {
	Title     string
	Shortcut  string
	Action    func()
	Separator bool
}

type Menu struct {
	items []MenuItem
}
func (m *Menu) AddItem(title string, shortcut string, action func()) {
	if m == nil {
		return
	}
	m.items = append(m.items, MenuItem{Title: title, Shortcut: shortcut, Action: action})
}
func (m *Menu) AddSeparator() {
	if m == nil {
		return
	}
	m.items = append(m.items, MenuItem{Separator: true})
}

// Items returns a snapshot of recorded entries in insertion order.
func (m *Menu) Items() []MenuItem {
	if m == nil {
		return nil
	}
	out := make([]MenuItem, len(m.items))
	copy(out, m.items)
	return out
}

// Invoke runs the first actionable item with the given title and reports
// whether such an item exists. Unknown titles and nil actions return false.
func (m *Menu) Invoke(title string) bool {
	if m == nil {
		return false
	}
	for _, it := range m.items {
		if !it.Separator && it.Title == title {
			if it.Action == nil {
				return false
			}
			it.Action()
			return true
		}
	}
	return false
}

type Toolbar struct{}
func (t *Toolbar) AddButton(icon string, tooltip string, action func()) {}
