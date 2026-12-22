package ui

import "testing"

func TestParityTogglesRoundtrip(t *testing.T) {
	w := &MockEditorWidget{}
	w.EnableMultiLineTabs(true)
	w.ShowDocumentMap(true)
	w.SetWordWrap(true)
	w.ShowWhitespace(true)
	w.ShowEndOfLine(true)
	w.ShowIndentGuideline(true)
	w.ShowLineNumbers(true)
	if !w.IsMultiLineTabsEnabled() {
		t.Errorf("MultiLineTabs write was not readable back")
	}
	if !w.IsDocumentMapVisible() {
		t.Errorf("DocumentMap write was not readable back")
	}
	if !w.IsWordWrapEnabled() {
		t.Errorf("WordWrap write was not readable back")
	}
	if !w.IsWhitespaceVisible() {
		t.Errorf("Whitespace write was not readable back")
	}
	if !w.IsEndOfLineVisible() {
		t.Errorf("EndOfLine write was not readable back")
	}
	if !w.IsIndentGuidelineVisible() {
		t.Errorf("IndentGuideline write was not readable back")
	}
	if !w.IsLineNumbersVisible() {
		t.Errorf("LineNumbers write was not readable back")
	}
	w.EnableMultiLineTabs(false)
	w.ShowDocumentMap(false)
	w.SetWordWrap(false)
	w.ShowWhitespace(false)
	w.ShowEndOfLine(false)
	w.ShowIndentGuideline(false)
	w.ShowLineNumbers(false)
	if w.IsMultiLineTabsEnabled() {
		t.Errorf("MultiLineTabs disable was not readable back")
	}
	if w.IsDocumentMapVisible() {
		t.Errorf("DocumentMap hide was not readable back")
	}
	if w.IsWordWrapEnabled() {
		t.Errorf("WordWrap disable was not readable back")
	}
	if w.IsWhitespaceVisible() {
		t.Errorf("Whitespace hide was not readable back")
	}
	if w.IsEndOfLineVisible() {
		t.Errorf("EndOfLine hide was not readable back")
	}
	if w.IsIndentGuidelineVisible() {
		t.Errorf("IndentGuideline hide was not readable back")
	}
	if w.IsLineNumbersVisible() {
		t.Errorf("LineNumbers hide was not readable back")
	}
}
