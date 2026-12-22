package bobui

import (
	"fmt"
	"strings"
	"sync"

	"github.com/geany/geany-go/ui"
)

// TabWidget manages Qt6 tab representations with support for multi-line and vertical layout.
type TabWidget struct {
	mu          sync.RWMutex
	tabs        []string
	active      int
	orientation ui.TabOrientation
	multiLine   bool
}

// NewTabWidget initializes a fresh TabWidget for bobui.
func NewTabWidget() *TabWidget {
	return &TabWidget{
		tabs:        make([]string, 0),
		active:      -1,
		orientation: ui.Horizontal,
		multiLine:   false,
	}
}

func (tw *TabWidget) AddTab(title string) int {
	tw.mu.Lock()
	defer tw.mu.Unlock()
	tw.tabs = append(tw.tabs, title)
	if tw.active == -1 {
		tw.active = 0
	}
	return len(tw.tabs) - 1
}

func (tw *TabWidget) RemoveTab(idx int) error {
	tw.mu.Lock()
	defer tw.mu.Unlock()
	if idx < 0 || idx >= len(tw.tabs) {
		return fmt.Errorf("invalid tab index: %d", idx)
	}
	tw.tabs = append(tw.tabs[:idx], tw.tabs[idx+1:]...)
	if tw.active >= len(tw.tabs) {
		tw.active = len(tw.tabs) - 1
	}
	return nil
}

func (tw *TabWidget) SetOrientation(o ui.TabOrientation) {
	tw.mu.Lock()
	defer tw.mu.Unlock()
	tw.orientation = o
}

func (tw *TabWidget) SetMultiLine(enable bool) {
	tw.mu.Lock()
	defer tw.mu.Unlock()
	tw.multiLine = enable
}

func (tw *TabWidget) IsMultiLine() bool {
	tw.mu.RLock()
	defer tw.mu.RUnlock()
	return tw.multiLine
}

func (tw *TabWidget) GetOrientation() ui.TabOrientation {
	tw.mu.RLock()
	defer tw.mu.RUnlock()
	return tw.orientation
}

func (tw *TabWidget) Count() int {
	tw.mu.RLock()
	defer tw.mu.RUnlock()
	return len(tw.tabs)
}

// SetActiveTab parks the tab strip cursor on idx (the model half of a
// native tab click, backing Window.SetActiveDocument). It reports an
// error on a nil widget or an out-of-range index and changes nothing.
func (tw *TabWidget) SetActiveTab(idx int) error {
	if tw == nil {
		return fmt.Errorf("nil tab widget")
	}
	tw.mu.Lock()
	defer tw.mu.Unlock()
	if idx < 0 || idx >= len(tw.tabs) {
		return fmt.Errorf("invalid tab index: %d", idx)
	}
	tw.active = idx
	return nil
}

// ActiveTab probes the tab strip cursor: -1 when no tabs exist or the
// widget is nil, otherwise the active tab index.
func (tw *TabWidget) ActiveTab() int {
	if tw == nil {
		return -1
	}
	tw.mu.RLock()
	defer tw.mu.RUnlock()
	return tw.active
}

// Titles snapshots the strip titles in order for the native renderer;
// mutating the return never disturbs the strip. A nil widget reports
// nil.
func (tw *TabWidget) Titles() []string {
	if tw == nil {
		return nil
	}
	tw.mu.RLock()
	defer tw.mu.RUnlock()
	out := make([]string, len(tw.tabs))
	copy(out, tw.tabs)
	return out
}

// StatusBar represents the IDE status strip displaying caret coordinates, encoding, and filetype.
type StatusBar struct {
	mu       sync.RWMutex
	line     int
	col      int
	encoding string
	fileType string
	message  string
	words    int
	chars    int
	selWords int
	selChars int
}

func NewStatusBar() *StatusBar {
	return &StatusBar{
		line:     1,
		col:      1,
		encoding: "UTF-8",
		fileType: "None",
	}
}

func (sb *StatusBar) SetPosition(line, col int) {
	sb.mu.Lock()
	defer sb.mu.Unlock()
	sb.line = line
	sb.col = col
}

func (sb *StatusBar) SetEncoding(enc string) {
	sb.mu.Lock()
	defer sb.mu.Unlock()
	sb.encoding = enc
}

func (sb *StatusBar) SetFileType(ft string) {
	sb.mu.Lock()
	defer sb.mu.Unlock()
	sb.fileType = ft
}

func (sb *StatusBar) SetMessage(msg string) {
	sb.mu.Lock()
	defer sb.mu.Unlock()
	sb.message = msg
}

func (sb *StatusBar) GetText() string {
	sb.mu.RLock()
	defer sb.mu.RUnlock()
	return fmt.Sprintf("Ln %d, Col %d | %s | %s | %s", sb.line, sb.col, sb.encoding, sb.fileType, sb.message)
}

// SearchBar implements incremental quick-search and replace for the BobUI Qt6 editor.
type SearchBar struct {
	mu           sync.RWMutex
	query        string
	replacement  string
	matchCase    bool
	wholeWord    bool
	resultsCount int
}

func NewSearchBar() *SearchBar {
	return &SearchBar{
		matchCase: false,
		wholeWord: false,
	}
}

func (sb *SearchBar) SetQuery(query string) {
	sb.mu.Lock()
	defer sb.mu.Unlock()
	sb.query = query
}

func (sb *SearchBar) ExecuteSearch(content string) int {
	sb.mu.Lock()
	defer sb.mu.Unlock()
	if sb.query == "" {
		sb.resultsCount = 0
		return 0
	}

	searchContent := content
	query := sb.query
	if !sb.matchCase {
		searchContent = strings.ToLower(content)
		query = strings.ToLower(query)
	}

	count := strings.Count(searchContent, query)
	sb.resultsCount = count
	return count
}

func (sb *SearchBar) GetResultsCount() int {
	sb.mu.RLock()
	defer sb.mu.RUnlock()
	return sb.resultsCount
}
