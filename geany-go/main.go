package main

/*
#include <stdlib.h>
*/
import "C"

import (
	"fmt"
	"time"
	"unsafe"
	"github.com/geany/geany-go/config"
	"github.com/geany/geany-go/editor"
	"github.com/geany/geany-go/keybindings"
	"github.com/geany/geany-go/macros"
	"github.com/geany/geany-go/parser"
	"github.com/geany/geany-go/plugins"
	"github.com/geany/geany-go/project"
	"github.com/geany/geany-go/scintilla"
	"github.com/geany/geany-go/search"
	"github.com/geany/geany-go/session"
	"github.com/geany/geany-go/symbols"
	"github.com/geany/geany-go/templates"
	"github.com/geany/geany-go/textfx"
	"github.com/geany/geany-go/ui"
	"github.com/geany/geany-go/ui/bobgui"
	"github.com/geany/geany-go/ui/bobui"
	"github.com/geany/geany-go/ui/btk"
	"github.com/geany/geany-go/version"
)

// Global instances for the FFI bridge
var (
	configMgr    *config.Manager
	macroEngine  *macros.Engine
	pluginMgr    *plugins.Manager
	projectMgr   *project.Manager
	searchEng    *search.Engine
	symbolSpace  *symbols.Workspace
	templateEng  *templates.Engine
	editorMgr    *editor.Editor
	activeScin   *scintilla.ScintillaEditor
	tabMgr       ui.TabManager
	codeParser   *parser.Parser
	uiDispatcher *ui.EventDispatcher
	uiRegistry   *ui.Registry
	// Requested parity display flags. Frontends apply these on bind and read
	// them back through the getters below, so C++ always sees the last value
	// it set even before a frontend attaches.
	uiDocumentMapVisible bool
	uiSyncScrollEnabled  bool
	themeMgr         *editor.ThemeManager
	sessionSnap      session.Snapshot
)

//export GeanyGo_Initialize
func GeanyGo_Initialize() {
	fmt.Println("[Geany-Go FFI] Initializing Go ultra-project backend...")

	configMgr = config.NewManager()
	projectMgr = project.NewManager()

	executor := func(a macros.Action) error {
		fmt.Printf("[Geany-Go FFI] Executing Macro Action: %v\n", a)
		return nil
	}
	macroEngine = macros.NewEngine(executor)

	pluginMgr = plugins.NewManager()
	searchEng = search.NewEngine()
	symbolSpace = symbols.NewWorkspace()
	codeParser = parser.NewParser()
	uiDispatcher = ui.NewEventDispatcher()

	// Initialize UI Registry and register multi-toolkit frontends
	uiRegistry = ui.NewRegistry()
	uiRegistry.Register(ui.FrontendBobGUI, bobgui.NewApp())
	uiRegistry.Register(ui.FrontendBobUI, bobui.NewApp())
	uiRegistry.Register(ui.FrontendBTK, btk.NewApp())

	prefs := &templates.Preferences{
		Developer: "Geany User",
		Version:   version.AppVersion,
	}
	templateEng = templates.NewEngine(prefs)

	// Initialize the Editor document lifecycle manager
	editorMgr = editor.NewEditor()

	// Initialize UI Tab Manager
	tabMgr = ui.NewDefaultTabManager()

	// Style Configurator theme state shared by all frontends.
	themeMgr = editor.NewThemeManager("Default")
	if uiRegistry != nil {
		uiRegistry.SetThemeManager(themeMgr)
	}

	// Single unified dashboard surface shared by all frontends.
	if uiRegistry != nil {
		uiRegistry.SetDashboard(ui.DefaultDashboard())
	}

	// Shared Shortcut Mapper table for all frontends.
	if uiRegistry != nil {
		uiRegistry.SetKeybindings(keybindings.NewManager())
	}
}

//export GeanyGo_Shutdown
func GeanyGo_Shutdown() {
	fmt.Println("[Geany-Go FFI] Shutting down Go backend...")
	if pluginMgr != nil {
		pluginMgr.DisableAll()
	}
}

//export GeanyGo_Scintilla_Bind
func GeanyGo_Scintilla_Bind(fnPtr int64, objPtr int64) {
	fmt.Printf("[Geany-Go FFI] Binding Scintilla pointers: fn=%v, obj=%v\n", fnPtr, objPtr)
	activeScin = scintilla.NewScintillaEditor(fnPtr, objPtr)
}

//export GeanyGo_Editor_OpenDocument
func GeanyGo_Editor_OpenDocument(cPath *C.char) int {
	if editorMgr == nil {
		return -1
	}
	path := C.GoString(cPath)
	doc, err := editorMgr.OpenDocument(path)
	if err != nil {
		fmt.Printf("[Geany-Go FFI] Error opening document: %v\n", err)
		return -1
	}
	if uiDispatcher != nil {
		uiDispatcher.Dispatch(ui.UIEvent{
			Type:    ui.EventDocOpened,
			Payload: path,
		})
	}
	return doc.ID
}

//export GeanyGo_Config_SetString
func GeanyGo_Config_SetString(cSection *C.char, cKey *C.char, cValue *C.char) {
	if configMgr == nil {
		return
	}
	section := C.GoString(cSection)
	key := C.GoString(cKey)
	value := C.GoString(cValue)
	configMgr.SetString(section, key, value)
}

//export GeanyGo_Config_GetString
func GeanyGo_Config_GetString(cSection *C.char, cKey *C.char, cFallback *C.char) *C.char {
	if configMgr == nil {
		return cFallback
	}
	section := C.GoString(cSection)
	key := C.GoString(cKey)
	fallback := C.GoString(cFallback)

	val := configMgr.GetString(section, key, fallback)
	return C.CString(val) // Caller must free this memory
}

//export GeanyGo_FreeString
// GeanyGo_FreeString frees a string allocated by Go via C.CString
func GeanyGo_FreeString(str *C.char) {
	C.free(unsafe.Pointer(str))
}

//export GeanyGo_Project_Create
func GeanyGo_Project_Create(cName *C.char, cFilename *C.char, cBasePath *C.char) int {
	if projectMgr == nil {
		return 0
	}
	name := C.GoString(cName)
	filename := C.GoString(cFilename)
	basePath := C.GoString(cBasePath)

	_, err := projectMgr.Create(name, filename, basePath)
	if err != nil {
		fmt.Printf("[Geany-Go FFI] Error creating project: %v\n", err)
		return 0
	}
	return 1
}

//export GeanyGo_Project_Open
func GeanyGo_Project_Open(cFilename *C.char) int {
	if projectMgr == nil {
		return 0
	}
	filename := C.GoString(cFilename)

	_, err := projectMgr.Load(filename)
	if err != nil {
		fmt.Printf("[Geany-Go FFI] Error opening project: %v\n", err)
		return 0
	}
	return 1
}

//export GeanyGo_Project_Close
func GeanyGo_Project_Close() {
	if projectMgr != nil {
		projectMgr.Close()
	}
}

//export GeanyGo_TextFX_SortLines
func GeanyGo_TextFX_SortLines(cText *C.char, ascending bool, caseSensitive bool) *C.char {
	text := C.GoString(cText)
	sorted := textfx.SortLines(text, ascending, caseSensitive)
	return C.CString(sorted)
}

//export GeanyGo_TextFX_ToProperCase
func GeanyGo_TextFX_ToProperCase(cText *C.char) *C.char {
	text := C.GoString(cText)
	converted := textfx.ToProperCase(text)
	return C.CString(converted)
}

//export GeanyGo_TextFX_ToSentenceCase
func GeanyGo_TextFX_ToSentenceCase(cText *C.char) *C.char {
	text := C.GoString(cText)
	converted := textfx.ToSentenceCase(text)
	return C.CString(converted)
}

//export GeanyGo_TextFX_TrimTrailingWhitespace
func GeanyGo_TextFX_TrimTrailingWhitespace(cText *C.char) *C.char {
	text := C.GoString(cText)
	formatted := textfx.TrimTrailingWhitespace(text)
	return C.CString(formatted)
}

//export GeanyGo_TextFX_RemoveBlankLines
func GeanyGo_TextFX_RemoveBlankLines(cText *C.char) *C.char {
	text := C.GoString(cText)
	cleaned := textfx.RemoveBlankLines(text)
	return C.CString(cleaned)
}

//export GeanyGo_TextFX_RemoveDuplicateLines
func GeanyGo_TextFX_RemoveDuplicateLines(cText *C.char) *C.char {
	text := C.GoString(cText)
	deduped := textfx.RemoveDuplicateLines(text)
	return C.CString(deduped)
}

//export GeanyGo_TextFX_EncodeBase64
func GeanyGo_TextFX_EncodeBase64(cText *C.char) *C.char {
	text := C.GoString(cText)
	encoded := textfx.EncodeBase64(text)
	return C.CString(encoded)
}

//export GeanyGo_TextFX_DecodeBase64
func GeanyGo_TextFX_DecodeBase64(cText *C.char) *C.char {
	text := C.GoString(cText)
	decoded, err := textfx.DecodeBase64(text)
	if err != nil {
		return C.CString("")
	}
	return C.CString(decoded)
}

//export GeanyGo_UI_SetTabOrientation
func GeanyGo_UI_SetTabOrientation(vertical bool) {
	if tabMgr != nil {
		if vertical {
			tabMgr.SetOrientation(ui.Vertical)
		} else {
			tabMgr.SetOrientation(ui.Horizontal)
		}
	}
}

//export GeanyGo_UI_SetMultiLineTabs
func GeanyGo_UI_SetMultiLineTabs(enable bool) {
	if tabMgr != nil {
		tabMgr.SetMultiLine(enable)
	}
}

//export GeanyGo_UI_IsMultiLineTabs
func GeanyGo_UI_IsMultiLineTabs() bool {
	if tabMgr == nil {
		return false
	}
	return tabMgr.IsMultiLine()
}

//export GeanyGo_UI_SetDocumentMapVisible
func GeanyGo_UI_SetDocumentMapVisible(visible bool) {
	uiDocumentMapVisible = visible
}

//export GeanyGo_UI_IsDocumentMapVisible
func GeanyGo_UI_IsDocumentMapVisible() bool {
	return uiDocumentMapVisible
}

//export GeanyGo_UI_SetSyncScroll
func GeanyGo_UI_SetSyncScroll(enable bool) {
	uiSyncScrollEnabled = enable
}

//export GeanyGo_UI_IsSyncScroll
func GeanyGo_UI_IsSyncScroll() bool {
	return uiSyncScrollEnabled
}

//export GeanyGo_UI_SetThemeName
func GeanyGo_UI_SetThemeName(cName *C.char) {
	if cName == nil {
		return
	}
	name := C.GoString(cName)
	if themeMgr == nil {
		themeMgr = editor.NewThemeManager(name)
		return
	}
	themeMgr.Rename(name)
}

//export GeanyGo_UI_GetThemeName
func GeanyGo_UI_GetThemeName() *C.char {
	if themeMgr == nil {
		return C.CString("none")
	}
	return C.CString(themeMgr.ThemeName())
}

//export GeanyGo_UI_SetThemeStyle
func GeanyGo_UI_SetThemeStyle(cKey *C.char, cFore *C.char, cBack *C.char, bold bool, italic bool, fontSize int) {
	if cKey == nil {
		return
	}
	if themeMgr == nil {
		themeMgr = editor.NewThemeManager("Default")
	}
	key := C.GoString(cKey)
	var fore, back string
	if cFore != nil {
		fore = C.GoString(cFore)
	}
	if cBack != nil {
		back = C.GoString(cBack)
	}
	themeMgr.SetStyle(key, editor.Style{Fore: fore, Back: back, Bold: bold, Italic: italic, FontSize: fontSize})
}

//export GeanyGo_UI_ResetTheme
func GeanyGo_UI_ResetTheme() {
	if themeMgr == nil {
		return
	}
	themeMgr.ResetAll()
}

//export GeanyGo_UI_SetThemeFiletypeStyle
func GeanyGo_UI_SetThemeFiletypeStyle(cFiletype *C.char, cKey *C.char, cFore *C.char, cBack *C.char, bold bool, italic bool, fontSize int) {
	if cFiletype == nil || cKey == nil {
		return
	}
	if themeMgr == nil {
		themeMgr = editor.NewThemeManager("Default")
	}
	filetype := C.GoString(cFiletype)
	key := C.GoString(cKey)
	var fore, back string
	if cFore != nil {
		fore = C.GoString(cFore)
	}
	if cBack != nil {
		back = C.GoString(cBack)
	}
	themeMgr.SetFiletypeStyle(filetype, key, editor.Style{Fore: fore, Back: back, Bold: bold, Italic: italic, FontSize: fontSize})
}

//export GeanyGo_UI_ResetThemeFiletype
func GeanyGo_UI_ResetThemeFiletype(cFiletype *C.char) {
	if cFiletype == nil || themeMgr == nil {
		return
	}
	themeMgr.ResetFiletype(C.GoString(cFiletype))
}

//export GeanyGo_UI_GetThemeStyleFore
func GeanyGo_UI_GetThemeStyleFore(cFiletype *C.char, cKey *C.char) *C.char {
	if cKey == nil || themeMgr == nil {
		return C.CString("")
	}
	var filetype string
	if cFiletype != nil {
		filetype = C.GoString(cFiletype)
	}
	st, ok := themeMgr.GetStyle(filetype, C.GoString(cKey))
	if !ok {
		return C.CString("")
	}
	return C.CString(st.Fore)
}

// configuratorRow is the display-ready projection native list widgets
// bind to: the resolved style plus the override badge. Emphasis and size
// travel with the style when applied; the list shows colors and badges.
type configuratorRow struct {
	key   string
	fore  string
	back  string
	badge string
}

// configuratorRows resolves the effective rows for filetype in display
// order from the shared theme manager, or nil when it is missing.
func configuratorRows(cFiletype *C.char) []configuratorRow {
	if themeMgr == nil {
		return nil
	}
	var filetype string
	if cFiletype != nil {
		filetype = C.GoString(cFiletype)
	}
	keys := themeMgr.ListEffectiveStyles(filetype)
	rows := make([]configuratorRow, 0, len(keys))
	for _, k := range keys {
		st, ok := themeMgr.GetStyle(filetype, k)
		if !ok {
			continue
		}
		badge := ""
		if themeMgr.IsFiletypeOverride(filetype, k) {
			badge = "override"
		}
		rows = append(rows, configuratorRow{key: k, fore: st.Fore, back: st.Back, badge: badge})
	}
	return rows
}

// configuratorRowAt indexes the resolved rows, reporting misses.
func configuratorRowAt(cFiletype *C.char, index int) (configuratorRow, bool) {
	rows := configuratorRows(cFiletype)
	if index < 0 || index >= len(rows) {
		return configuratorRow{}, false
	}
	return rows[index], true
}

//export GeanyGo_Configurator_RowCount
func GeanyGo_Configurator_RowCount(cFiletype *C.char) int {
	return len(configuratorRows(cFiletype))
}

//export GeanyGo_Configurator_RowKey
func GeanyGo_Configurator_RowKey(cFiletype *C.char, index int) *C.char {
	if r, ok := configuratorRowAt(cFiletype, index); ok {
		return C.CString(r.key)
	}
	return C.CString("")
}

//export GeanyGo_Configurator_RowFore
func GeanyGo_Configurator_RowFore(cFiletype *C.char, index int) *C.char {
	if r, ok := configuratorRowAt(cFiletype, index); ok {
		return C.CString(r.fore)
	}
	return C.CString("")
}

//export GeanyGo_Configurator_RowBack
func GeanyGo_Configurator_RowBack(cFiletype *C.char, index int) *C.char {
	if r, ok := configuratorRowAt(cFiletype, index); ok {
		return C.CString(r.back)
	}
	return C.CString("")
}

//export GeanyGo_Configurator_RowBadge
func GeanyGo_Configurator_RowBadge(cFiletype *C.char, index int) *C.char {
	if r, ok := configuratorRowAt(cFiletype, index); ok {
		return C.CString(r.badge)
	}
	return C.CString("")
}

//export GeanyGo_Session_Capture
func GeanyGo_Session_Capture(cTheme *C.char, cFrontend *C.char) int {
	if editorMgr == nil {
		return -1
	}
	var theme, frontend string
	if cTheme != nil {
		theme = C.GoString(cTheme)
	}
	if cFrontend != nil {
		frontend = C.GoString(cFrontend)
	}
	// Caret positions now come from the backend cursor offsets through
	// session.CaptureEditor; untitled buffers still cannot round-trip
	// through path-based reopen and are skipped there.
	sessionSnap = session.CaptureEditor(editorMgr, theme, frontend, time.Now().Unix())
	return len(sessionSnap.Docs)
}

//export GeanyGo_Session_DocCount
func GeanyGo_Session_DocCount() int {
	return len(sessionSnap.Docs)
}

//export GeanyGo_Session_DocPath
func GeanyGo_Session_DocPath(index int) *C.char {
	paths := sessionSnap.DocPaths()
	if index < 0 || index >= len(paths) {
		return C.CString("")
	}
	return C.CString(paths[index])
}

//export GeanyGo_Session_ApplyTheme
func GeanyGo_Session_ApplyTheme() int {
	if uiRegistry == nil {
		return 0
	}
	sessionSnap.ApplyTheme(uiRegistry)
	return 1
}

//export GeanyGo_Session_Save
func GeanyGo_Session_Save(cPath *C.char) int {
	if cPath == nil {
		return 0
	}
	if err := sessionSnap.Save(C.GoString(cPath)); err != nil {
		return 0
	}
	return 1
}

//export GeanyGo_Session_Load
func GeanyGo_Session_Load(cPath *C.char) int {
	if cPath == nil {
		return 0
	}
	snap, err := session.Load(C.GoString(cPath))
	if err != nil {
		return 0
	}
	sessionSnap = snap
	return 1
}

//export GeanyGo_Session_ReopenAll
func GeanyGo_Session_ReopenAll() int {
	if editorMgr == nil {
		return -1
	}
	res, err := sessionSnap.Reopen(session.EditorOpener(editorMgr))
	if err != nil {
		return -1
	}
	// Restore recorded caret positions onto the reopened documents;
	// backend-less documents keep their origin caret.
	sessionSnap.ApplyCarets(editorMgr.Documents())
	return len(res.Opened)
}

//export GeanyGo_UI_DispatchEvent
func GeanyGo_UI_DispatchEvent(eventType int, payload *C.char) {
	if uiDispatcher == nil {
		return
	}
	var pyld string
	if payload != nil {
		pyld = C.GoString(payload)
	}
	uiDispatcher.Dispatch(ui.UIEvent{
		Type:    ui.EventType(eventType),
		Payload: pyld,
	})
}

//export GeanyGo_UI_SetActiveFrontend
func GeanyGo_UI_SetActiveFrontend(cName *C.char) int {
	if uiRegistry == nil || cName == nil {
		return 0
	}
	name := C.GoString(cName)
	if err := uiRegistry.SetActive(ui.FrontendType(name)); err != nil {
		fmt.Printf("[Geany-Go FFI] Error setting active UI frontend %s: %v\n", name, err)
		return 0
	}
	return 1
}

//export GeanyGo_UI_GetActiveFrontend
func GeanyGo_UI_GetActiveFrontend() *C.char {
	if uiRegistry == nil {
		return C.CString("none")
	}
	active, _ := uiRegistry.GetActive()
	return C.CString(string(active))
}

//export GeanyGo_Parser_ParseAndIndex
func GeanyGo_Parser_ParseAndIndex(cFilename *C.char, cContent *C.char, cLang *C.char) int {
	if codeParser == nil || symbolSpace == nil {
		return 0
	}
	filename := C.GoString(cFilename)
	content := C.GoString(cContent)
	lang := C.GoString(cLang)

	syms, err := codeParser.ParseSource(filename, content, lang)
	if err != nil {
		fmt.Printf("[Geany-Go Parser] Error parsing %s: %v\n", filename, err)
		return 0
	}

	symbolSpace.AddFileSymbols(filename, syms)

	if uiDispatcher != nil {
		uiDispatcher.Dispatch(ui.UIEvent{
			Type:    ui.EventSymbolsUpdated,
			Payload: filename,
		})
	}
	return len(syms)
}

func main() {}
