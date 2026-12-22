package bobgui

import (
	"reflect"
	"testing"

	"github.com/geany/geany-go/editor"
)

func TestTabWidgetActiveCursor(t *testing.T) {
	var nilTab *TabWidget
	if nilTab.ActiveTab() != -1 {
		t.Fatal("nil widget must probe -1")
	}
	if nilTab.Titles() != nil {
		t.Fatal("nil widget must report no titles")
	}
	if err := nilTab.SetActiveTab(0); err == nil {
		t.Fatal("nil widget set must error")
	}
	tw := NewTabWidget()
	if tw.ActiveTab() != -1 {
		t.Fatalf("fresh strip must probe -1, got %d", tw.ActiveTab())
	}
	if err := tw.SetActiveTab(0); err == nil {
		t.Fatal("set on empty strip must error")
	}
	tw.AddTab("a.txt")
	tw.AddTab("b.txt")
	if tw.ActiveTab() != 0 {
		t.Fatalf("first tab must park the cursor at 0, got %d", tw.ActiveTab())
	}
	if err := tw.SetActiveTab(1); err != nil {
		t.Fatalf("in-range set must run: %v", err)
	}
	if tw.ActiveTab() != 1 {
		t.Fatalf("cursor must read 1, got %d", tw.ActiveTab())
	}
	if err := tw.SetActiveTab(5); err == nil {
		t.Fatal("out-of-range set must error")
	}
	if tw.ActiveTab() != 1 {
		t.Fatal("failed set must preserve the cursor")
	}
	titles := tw.Titles()
	titles[0] = "MUTATED"
	if again := tw.Titles(); again[0] != "a.txt" {
		t.Fatalf("titles must return copies: %+v", again)
	}
}

func TestSyncTabsWithDocuments(t *testing.T) {
	var nilWindow *Window
	if nilWindow.SyncTabsWithDocuments() {
		t.Fatal("nil window must miss sync")
	}
	if (&Window{}).SyncTabsWithDocuments() {
		t.Fatal("nil strip must miss sync")
	}
	w := NewWindow()
	if !w.SyncTabsWithDocuments() {
		t.Fatal("empty sync must run")
	}
	if w.GetTabWidget().Count() != 0 {
		t.Fatal("empty window must hold no tabs")
	}
	open3 := func() *Window {
		win := NewWindow()
		win.AddDocument(editor.NewDocument(1, "a.txt", &textBackend{text: "a"}))
		win.AddDocument(editor.NewDocument(2, "b.txt", &textBackend{text: "b"}))
		win.AddDocument(editor.NewDocument(3, "c.txt", &textBackend{text: "c"}))
		return win
	}
	w = open3()
	if w.GetTabWidget().Count() != 3 {
		t.Fatalf("opens must hold 3 tabs, got %d", w.GetTabWidget().Count())
	}
	if got := w.GetTabWidget().Titles(); !reflect.DeepEqual(got, []string{"a.txt", "b.txt", "c.txt"}) {
		t.Fatalf("strip titles must follow docs: %+v", got)
	}
	// A tab click parks both cursors on the same tab.
	if !w.SetActiveDocument(2) {
		t.Fatal("SetActiveDocument(2) must run")
	}
	if w.GetTabWidget().ActiveTab() != 2 {
		t.Fatalf("strip cursor must follow the click, got %d", w.GetTabWidget().ActiveTab())
	}
	// Closing the middle tab keeps counts, titles, and cursor truthful.
	w.SetActiveDocument(1)
	if !w.CloseActiveDocument() {
		t.Fatal("close must run")
	}
	if w.GetTabWidget().Count() != 2 {
		t.Fatalf("close must drop one tab, got %d", w.GetTabWidget().Count())
	}
	if got := w.GetTabWidget().Titles(); !reflect.DeepEqual(got, []string{"a.txt", "c.txt"}) {
		t.Fatalf("titles must track survivors: %+v", got)
	}
	if w.GetTabWidget().ActiveTab() != 1 {
		t.Fatalf("cursor must park on the slid-in tab, got %d", w.GetTabWidget().ActiveTab())
	}
	// Ghost tabs from behind the window's back heal on next sync.
	w.GetTabWidget().AddTab("ghost")
	if !w.SyncTabsWithDocuments() {
		t.Fatal("healing sync must run")
	}
	if got := w.GetTabWidget().Titles(); !reflect.DeepEqual(got, []string{"a.txt", "c.txt"}) {
		t.Fatalf("healed strip must match docs exactly: %+v", got)
	}
	// Close-family ops each leave an aligned strip.
	left := open3()
	left.SetActiveDocument(2)
	left.CloseLeftDocuments()
	if got := left.GetTabWidget().Titles(); !reflect.DeepEqual(got, []string{"c.txt"}) {
		t.Fatalf("close-left must leave c only: %+v", got)
	}
	right := open3()
	right.SetActiveDocument(0)
	right.CloseRightDocuments()
	if got := right.GetTabWidget().Titles(); !reflect.DeepEqual(got, []string{"a.txt"}) {
		t.Fatalf("close-right must leave a only: %+v", got)
	}
	others := open3()
	others.SetActiveDocument(1)
	others.CloseOtherDocuments()
	if got := others.GetTabWidget().Titles(); !reflect.DeepEqual(got, []string{"b.txt"}) {
		t.Fatalf("close-others must leave b only: %+v", got)
	}
	if others.GetTabWidget().ActiveTab() != 0 {
		t.Fatal("lone survivor must park the cursor at 0")
	}
	all := open3()
	if all.CloseAllDocuments() == nil {
		t.Fatal("close-all must track paths")
	}
	if all.GetTabWidget().Count() != 0 {
		t.Fatalf("close-all must empty the strip, got %d", all.GetTabWidget().Count())
	}
	if all.GetTabWidget().ActiveTab() != -1 {
		t.Fatal("empty strip must probe -1")
	}
}
