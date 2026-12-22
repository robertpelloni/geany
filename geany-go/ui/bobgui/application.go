package bobgui

import (
	"fmt"
	"github.com/geany/geany-go/editor"
	"github.com/geany/geany-go/keybindings"
	"github.com/geany/geany-go/macros"
	"github.com/geany/geany-go/search"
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
	title string
	docs  []*editor.Document
	// activeDoc is the active tab index into docs (File > Close
	// Multiple and the future tab-strip selection render from it).
	// The zero value keeps the first document active, preserving
	// the pre-tab-model behavior until SetActiveDocument runs. The
	// close ops normalize it after every mutation; readers clamp a
	// stale index back to the first document instead of panicking.
	activeDoc          int
	tabWidget          *TabWidget
	statusBar          *StatusBar
	searchBar          *SearchBar
	theme              *editor.ThemeManager
	configuratorOpen   bool
	configuratorDlg    *StyleConfiguratorDialog
	dashboard          *ui.Dashboard
	keybindings        *keybindings.Manager
	shortcutMapperOpen bool
	recent             *editor.RecentFiles
	findDialog         *ui.FindDialog
	bookmarkClipboard  []string
	// searchResults is the window's last Find in Files hit list (the
	// model half of Notepad++'s Search Results window, which the
	// native layer renders). FindInFilesFromDialog replaces it per
	// run; SearchResults reads a copy, so callers never alias it.
	searchResults []search.FileHit
	// clipboard is the window's in-memory text clipboard backing the
	// Edit > Copy to Clipboard path items and Paste Special; hasClipboard
	// reports whether anything was ever copied. Per-window and
	// in-memory like bookmarkClipboard; no system clipboard is claimed.
	clipboard    string
	hasClipboard bool
	// docMap is the window-owned minimap state backend the native
	// frontends render from (Notepad++ Document Map parity).
	// NewWindow always installs one, so the View toggle never
	// meets a nil backend on a live window.
	docMap *ui.DocumentMap
	// compareView is the window-owned side-by-side Compare view state
	// backend the native frontends render from (Notepad++ Compare
	// plugin parity). NewWindow always installs one, so the Search
	// compare ops never meet a nil view on a live window.
	compareView *ui.CompareView
	// syncScroll is the window-owned split-view scroll-sync backend
	// the native frontends render from (Notepad++ View > Synchronize
	// Scrolling parity). NewWindow always installs one, so the View
	// toggle never meets a nil group on a live window.
	syncScroll *ui.SyncedScrollGroup
	// showWhitespace, showEndOfLine, showIndentGuide, and
	// showLineNumbers are the window-owned Show Symbol flags the
	// native frontends render from (Notepad++ View > Show Symbol
	// parity: whitespace/TAB, end of line, indent guide, line
	// numbers). Zero values keep everything hidden, matching the
	// widget defaults, until a toggle flips them.
	showWhitespace  bool
	showEndOfLine   bool
	showIndentGuide bool
	showLineNumbers bool
	// wordWrap is the window-owned word-wrap flag the native
	// frontends render from (Notepad++ View > Word Wrap parity).
	// The zero value keeps wrapping off, matching the widget
	// default, until the toggle flips it.
	wordWrap bool
	// zoomLevel is the window-owned relative zoom in points the
	// native frontends render from (Notepad++ View > Zoom parity:
	// Zoom In, Zoom Out, Restore Default Zoom). Zero is the default
	// size; the level clamps to [-10, +20] like Scintilla so wild
	// values can never reach layout.
	zoomLevel int
	// fullscreen and alwaysOnTop are the window-owned chrome flags
	// the native frontends render from (Notepad++ View > Toggle Full
	// Screen and Always on Top parity). Zero values keep the normal
	// window, matching default chrome, until a toggle flips them.
	fullscreen  bool
	alwaysOnTop bool
	// macroEngine is the window-owned macro recorder owned by the
	// Macro menu ops (Notepad++ Macro parity: Start/Stop Recording
	// and Playback). NewWindow always installs one with a playback
	// executor bound to the active document, so the ops never meet
	// a nil engine on a live window.
	macroEngine *macros.Engine
}

func NewWindow() *Window {
	w := &Window{
		title:       "Geany Ultra (bobgui)",
		docs:        make([]*editor.Document, 0),
		tabWidget:   NewTabWidget(),
		statusBar:   NewStatusBar(),
		searchBar:   NewSearchBar(),
		docMap:      ui.NewDocumentMap(),
		compareView: ui.NewCompareView(),
	}
	// The playback executor is applyMacroAction in macro.go, which
	// replays recorded text inserts at the clamped caret and refreshes
	// the readouts after a run.
	w.macroEngine = macros.NewEngine(w.applyMacroAction)
	// The scroll-sync group backs View > Synchronized Scrolling; the
	// native split views mirror through it.
	w.syncScroll = ui.NewSyncedScrollGroup()
	return w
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
	if w == nil || len(w.docs) == 0 {
		return nil
	}
	if w.activeDoc < 0 || w.activeDoc >= len(w.docs) {
		return w.docs[0]
	}
	return w.docs[w.activeDoc]
}

// SetActiveDocument switches the active tab by document index (the
// model half of native tab clicks, backing File > Close Multiple >
// All to the Left/Right). It reports whether the switch ran: a nil
// window, an empty window, or an out-of-range index reports false
// and changes nothing. Switching refreshes all three readouts
// because counts, selection, and caret follow the newly active
// buffer.
func (w *Window) SetActiveDocument(index int) bool {
	if w == nil || index < 0 || index >= len(w.docs) {
		return false
	}
	w.activeDoc = index
	w.SyncTabsWithDocuments()
	w.RefreshSummary()
	w.RefreshSelection()
	w.RefreshPosition()
	return true
}

// ActiveDocumentIndex probes the active tab index. A nil window or
// an empty window probes -1 (no active document); a stale index
// clamps to the first document, matching GetActiveDocument.
func (w *Window) ActiveDocumentIndex() int {
	if w == nil || len(w.docs) == 0 {
		return -1
	}
	if w.activeDoc < 0 || w.activeDoc >= len(w.docs) {
		return 0
	}
	return w.activeDoc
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
	text            string
	multiLineTabs   bool
	documentMap     bool
	wordWrap        bool
	whitespace      bool
	endOfLine       bool
	indentGuideline bool
	lineNumbers     bool
}

func NewEditorWidget() ui.EditorWidget {
	return &Editor{}
}

func (e *Editor) SetText(text string)    { e.text = text }
func (e *Editor) GetText() string        { return e.text }
func (e *Editor) AppendText(text string) { e.text += text }
func (e *Editor) ClearAll()              { e.text = "" }
func (e *Editor) SetReadOnly(ro bool)    {}
func (e *Editor) GetLineCount() int      { return 1 }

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
