package editor

import (
	"fmt"
	"os"
	"sync"
)

// RecentFiles tracks the Notepad++ File-menu parity set: a most-recent-first
// list of file paths backing "Restore Recent Closed File" (pop the head) and
// "Open All Recent Files" (snapshot the list). It is standalone state rather
// than a Document field because the list must outlive any single buffer;
// callers push paths via TrackClose when a document closes.
//
// The zero value is not usable because capacity needs a default; use
// NewRecentFiles. All methods are safe for concurrent use from UI event
// handlers and background file watchers.
type RecentFiles struct {
	mu       sync.RWMutex
	capacity int
	files    []string
}

// DefaultRecentCapacity bounds memory and menu length while keeping enough
// history for Open-All-Recent to stay useful.
const DefaultRecentCapacity = 20

func NewRecentFiles(capacity int) *RecentFiles {
	if capacity <= 0 {
		capacity = DefaultRecentCapacity
	}
	return &RecentFiles{capacity: capacity}
}

// Add pushes path to the front, moving any existing entry instead of
// duplicating it, and trims the tail past capacity. Empty paths are ignored
// because untitled buffers have no path to restore.
func (r *RecentFiles) Add(path string) {
	if path == "" {
		return
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	kept := r.files[:0]
	for _, p := range r.files {
		if p != path {
			kept = append(kept, p)
		}
	}
	r.files = append([]string{path}, kept...)
	if len(r.files) > r.capacity {
		r.files = r.files[:r.capacity]
	}
}

// Remove drops every occurrence of path (normally at most one).
func (r *RecentFiles) Remove(path string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	kept := r.files[:0]
	for _, p := range r.files {
		if p != path {
			kept = append(kept, p)
		}
	}
	// Nil out the trimmed tail so closed paths do not linger in the array.
	for i := len(kept); i < len(r.files); i++ {
		r.files[i] = ""
	}
	r.files = kept
}

// Clear empties the history, e.g. for an "Empty Recent Files List" menu item.
func (r *RecentFiles) Clear() {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.files = nil
}

// List returns a copy in most-recent-first order so callers cannot mutate
// the history through the returned slice.
func (r *RecentFiles) List() []string {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make([]string, len(r.files))
	copy(out, r.files)
	return out
}

// Len reports how many paths are currently tracked.
func (r *RecentFiles) Len() int {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return len(r.files)
}

// MostRecent peeks at the head without removing it.
func (r *RecentFiles) MostRecent() (string, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	if len(r.files) == 0 {
		return "", false
	}
	return r.files[0], true
}

// RestoreLast pops and returns the most recent path for "Restore Recent
// Closed File". It reports false when history is empty.
func (r *RecentFiles) RestoreLast() (string, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if len(r.files) == 0 {
		return "", false
	}
	head := r.files[0]
	r.files = append([]string(nil), r.files[1:]...)
	return head, true
}

// OpenAll returns a snapshot for "Open All Recent Files". The caller opens
// each path; returning a copy keeps iteration stable if a failed open
// removes entries concurrently.
func (r *RecentFiles) OpenAll() []string {
	return r.List()
}

// TrackClose records the document's path in the recent history. Untitled
// documents (empty FileName) contribute nothing. It is a no-op for a nil
// history pointer so close paths do not need nil guards.
func (d *Document) TrackClose(r *RecentFiles) {
	if r == nil || d.FileName == "" {
		return
	}
	r.Add(d.FileName)
}

// SaveCopyAs implements Notepad++ File > "Save a Copy As": it writes content
// (plus BOM when the source document carries one) to destPath while leaving
// the document's own FileName, BaseName, and Changed state untouched, so the
// current buffer keeps pointing at the original file. Unlike Save, it works
// even when the document is marked read-only, because the destination is a
// new file rather than a write to the protected original.
func (d *Document) SaveCopyAs(destPath string, content []byte) error {
	if destPath == "" {
		return fmt.Errorf("cannot save copy with no destination path")
	}
	out := content
	if d.HasBOM && d.Encoding == "UTF-8" {
		bom := []byte{0xEF, 0xBB, 0xBF}
		combined := make([]byte, 0, len(bom)+len(content))
		combined = append(combined, bom...)
		combined = append(combined, content...)
		out = combined
	}
	if err := os.WriteFile(destPath, out, 0644); err != nil {
		return fmt.Errorf("failed to write copy: %v", err)
	}
	return nil
}
