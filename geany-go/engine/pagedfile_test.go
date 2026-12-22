package engine

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writePagedFixture(t *testing.T, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "large.txt")
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatalf("fixture setup failed: %v", err)
	}
	return path
}

func TestOpenPagedGuards(t *testing.T) {
	if _, err := OpenPaged("", 0); err == nil {
		t.Fatal("empty path must error")
	}
	if _, err := OpenPaged("   ", 0); err == nil {
		t.Fatal("blank path must error")
	}
	if _, err := OpenPaged(filepath.Join(t.TempDir(), "missing.txt"), 0); err == nil {
		t.Fatal("missing file must error")
	}
	var nilFile *PagedFile
	if nilFile.Size() != 0 || nilFile.PageCount() != 0 {
		t.Fatal("nil file must report zero size and pages")
	}
	if nilFile.PageSize() != DefaultPageSize {
		t.Fatal("nil file must report the default page size")
	}
	if err := nilFile.Close(); err != nil {
		t.Fatalf("nil close must succeed: %v", err)
	}
	if _, err := nilFile.ReadAt(0, 8); err == nil {
		t.Fatal("nil read must error")
	}
	if _, err := nilFile.Page(0); err == nil {
		t.Fatal("nil page must error")
	}
}

func TestPagedFileWindows(t *testing.T) {
	const content = "abcdefghij" // 10 bytes
	path := writePagedFixture(t, content)

	p, err := OpenPaged(path, 4)
	if err != nil {
		t.Fatalf("open must run: %v", err)
	}
	defer p.Close()
	if p.Size() != 10 {
		t.Fatalf("size must read 10, got %d", p.Size())
	}
	if p.PageSize() != 4 {
		t.Fatalf("page size must read 4, got %d", p.PageSize())
	}
	if p.PageCount() != 3 {
		t.Fatalf("10 bytes at 4 per page must count 3, got %d", p.PageCount())
	}
	for i, want := range []string{"abcd", "efgh", "ij"} {
		got, err := p.Page(i)
		if err != nil || got != want {
			t.Fatalf("page %d must read %q, got %q, %v", i, want, got, err)
		}
	}
	if _, err := p.Page(-1); err == nil {
		t.Fatal("negative page must error")
	}
	if _, err := p.Page(3); err == nil {
		t.Fatal("past-end page must error")
	}
	// Reassembling every window reproduces the file exactly.
	var sb strings.Builder
	for i := 0; i < p.PageCount(); i++ {
		win, err := p.Page(i)
		if err != nil {
			t.Fatalf("reassembly page %d failed: %v", i, err)
		}
		sb.WriteString(win)
	}
	if sb.String() != content {
		t.Fatalf("reassembled content must match, got %q", sb.String())
	}
}

func TestPagedFileReadAt(t *testing.T) {
	path := writePagedFixture(t, "abcdefghij")
	p, err := OpenPaged(path, 0) // default page size
	if err != nil {
		t.Fatalf("open must run: %v", err)
	}
	defer p.Close()
	if p.PageSize() != DefaultPageSize {
		t.Fatal("non-positive page size must fall back to the default")
	}
	if got, err := p.ReadAt(2, 3); err != nil || got != "cde" {
		t.Fatalf("mid read must return cde, got %q, %v", got, err)
	}
	if got, err := p.ReadAt(8, 10); err != nil || got != "ij" {
		t.Fatalf("tail read must clamp to ij, got %q, %v", got, err)
	}
	if got, err := p.ReadAt(10, 5); err != nil || got != "" {
		t.Fatalf("end-offset read must be empty, got %q, %v", got, err)
	}
	if got, err := p.ReadAt(0, 0); err != nil || got != "" {
		t.Fatalf("zero-length read must be empty, got %q, %v", got, err)
	}
	if _, err := p.ReadAt(-1, 1); err == nil {
		t.Fatal("negative offset must error")
	}
	if _, err := p.ReadAt(11, 1); err == nil {
		t.Fatal("past-end offset must error")
	}
	if err := p.Close(); err != nil {
		t.Fatalf("close must run: %v", err)
	}
	if err := p.Close(); err != nil {
		t.Fatalf("double close must stay idempotent: %v", err)
	}
	if _, err := p.ReadAt(0, 1); err == nil {
		t.Fatal("read after close must error")
	}
	if p.Size() != 0 || p.PageCount() != 0 {
		t.Fatal("closed file must report zero size and pages")
	}
}

func TestPagedFileEmpty(t *testing.T) {
	path := writePagedFixture(t, "")
	p, err := OpenPaged(path, 4)
	if err != nil {
		t.Fatalf("empty file must open: %v", err)
	}
	defer p.Close()
	if p.Size() != 0 || p.PageCount() != 0 {
		t.Fatal("empty file must count zero")
	}
	if got, err := p.ReadAt(0, 8); err != nil || got != "" {
		t.Fatalf("empty read must be empty, got %q, %v", got, err)
	}
	if _, err := p.Page(0); err == nil {
		t.Fatal("empty file must have no page 0")
	}
}
