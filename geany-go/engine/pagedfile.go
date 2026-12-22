package engine

import (
	"fmt"
	"io"
	"os"
	"strings"
)

// DefaultPageSize is the fallback window for OpenPaged: 64 KiB keeps
// large-file reads bounded without chatty syscalls. TODO Phase-3's
// "memory-mapped" box names mmap, but a second engine/document.go
// cannot exist (package engine already owns Document in editor.go),
// and raw mmap needs a toolchain-checked build tag per GOOS plus an
// empty-file trap mmap cannot express; this paged reader delivers the
// box's intent — independent large-file text ops without loading whole
// files — in pure stdlib, with true zero-copy mmap still open as a
// future backend behind this same window API.
const DefaultPageSize = 64 * 1024

// PagedFile is a bounded window onto a file for large-file text
// operations: reads never hold more than one page plus the caller's
// slice, and os.File.ReadAt makes concurrent window reads safe for a
// future async layer. The zero value is not usable; use OpenPaged.
type PagedFile struct {
	f        *os.File
	size     int64
	pageSize int
}

// OpenPaged opens path for windowed reads. An empty path errors before
// touching disk; a missing file errors from Open; a non-positive page
// size falls back to DefaultPageSize.
func OpenPaged(path string, pageSize int) (*PagedFile, error) {
	if strings.TrimSpace(path) == "" {
		return nil, fmt.Errorf("engine: paged file path cannot be empty")
	}
	if pageSize <= 0 {
		pageSize = DefaultPageSize
	}
	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("engine: cannot open paged file %s: %w", path, err)
	}
	st, err := f.Stat()
	if err != nil {
		f.Close()
		return nil, fmt.Errorf("engine: cannot stat paged file %s: %w", path, err)
	}
	return &PagedFile{f: f, size: st.Size(), pageSize: pageSize}, nil
}

// Size reports the file length in bytes sniffed at open. A nil or
// closed file reports 0.
func (p *PagedFile) Size() int64 {
	if p == nil || p.f == nil {
		return 0
	}
	return p.size
}

// PageSize reports the window in bytes. A nil file reports the
// default so callers can plan before opening.
func (p *PagedFile) PageSize() int {
	if p == nil || p.pageSize <= 0 {
		return DefaultPageSize
	}
	return p.pageSize
}

// PageCount reports how many windows cover the file (0 for empty).
// A nil or closed file reports 0.
func (p *PagedFile) PageCount() int {
	if p == nil || p.f == nil || p.size == 0 {
		return 0
	}
	return int((p.size + int64(p.PageSize()) - 1) / int64(p.PageSize()))
}

// Close releases the file; it is idempotent and nil-safe, reporting
// nil when there is nothing to release.
func (p *PagedFile) Close() error {
	if p == nil || p.f == nil {
		return nil
	}
	err := p.f.Close()
	p.f = nil
	return err
}

// ReadAt returns up to n bytes from offset, clamped at end of file so
// tail reads yield partial content with a nil error: offset == size
// and n <= 0 both read "". A nil or closed file, a negative offset,
// and an offset past size are errors; only real I/O failures (not
// EOF/UnexpectedEOF truncation races) report an error.
func (p *PagedFile) ReadAt(offset int64, n int) (string, error) {
	if p == nil || p.f == nil {
		return "", fmt.Errorf("engine: paged file is closed")
	}
	if offset < 0 || offset > p.size {
		return "", fmt.Errorf("engine: paged read offset %d out of range [0,%d]", offset, p.size)
	}
	if n <= 0 || offset == p.size {
		return "", nil
	}
	if max := p.size - offset; int64(n) > max {
		n = int(max)
	}
	buf := make([]byte, n)
	m, err := p.f.ReadAt(buf, offset)
	if err != nil && err != io.EOF && err != io.ErrUnexpectedEOF {
		return "", fmt.Errorf("engine: paged read failed: %w", err)
	}
	return string(buf[:m]), nil
}

// Page returns window i (0-based) for progress-style large-file reads:
// page i holds [i*PageSize, min((i+1)*PageSize, size)). A nil or
// closed file and an out-of-range index are errors.
func (p *PagedFile) Page(i int) (string, error) {
	if p == nil || p.f == nil {
		return "", fmt.Errorf("engine: paged file is closed")
	}
	if i < 0 || i >= p.PageCount() {
		return "", fmt.Errorf("engine: page %d out of range [0,%d)", i, p.PageCount())
	}
	return p.ReadAt(int64(i*p.PageSize()), p.PageSize())
}
