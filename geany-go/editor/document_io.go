package editor

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/geany/geany-go/engine"
)

// Open reads the file from disk into memory.
// It verifies existence, sets the ReadOnly flag based on permissions,
// and determines if the file contains valid UTF-8 text.
func (d *Document) Open() error {
	if d.FileName == "" {
		return fmt.Errorf("cannot open document with no filename")
	}

	info, err := os.Stat(d.FileName)
	if err != nil {
		return err
	}

	// Check read-only status based on permissions (no write bit)
	if info.Mode().Perm()&0200 == 0 {
		d.ReadOnly = true
	}

	// Read entire file content
	content, err := os.ReadFile(d.FileName)
	if err != nil {
		return fmt.Errorf("failed to read file: %v", err)
	}

	// Detect the full BOM set (UTF-8/16/32) through the shared engine
	// sniffer so non-UTF-8 buffers report their real codec and BOM
	// instead of falling back to "Unknown" without one.
	enc, hasBOM, _ := engine.DetectEncoding(content)
	d.Encoding = enc
	d.HasBOM = hasBOM

	// Pipe the decoded text into the backend buffer when one is
	// attached. Nil backends keep the previous behavior (detection
	// only), which is how the native widget-owned flow and existing
	// backend-less callers already operate.
	if d.Backend != nil {
		text, _ := engine.DecodeToUTF8(content)
		d.Backend.SetText(text)
	}

	// We are intentionally NOT storing `content` directly on the struct right now
	// because the actual text buffer is owned by the C++ Scintilla widget instance.
	// In the final architecture, this Open() method will pipe the `content` directly
	// into the UI Scintilla instance via the geany-go/scintilla package.

	d.Changed = false
	return nil
}

// Save writes the document back to disk.
func (d *Document) Save(content []byte) error {
	if d.ReadOnly {
		return fmt.Errorf("cannot save read-only document")
	}
	if d.FileName == "" {
		return fmt.Errorf("cannot save document with no filename")
	}

	// Re-apply the BOM of the document's detected encoding, if any.
	// Unknown or BOM-less documents write raw bytes, as before.
	if d.HasBOM {
		if mark := bomForEncoding(d.Encoding); mark != nil {
			content = append(mark, content...)
		}
	}

	// Write to disk (0644 default perms)
	err := os.WriteFile(d.FileName, content, 0644)
	if err != nil {
		return fmt.Errorf("failed to write file: %v", err)
	}

	d.Changed = false
	return nil
}

// RenameTo implements Notepad++ File > Rename: it writes content to
// newPath with the document's BOM rules (like Save), removes the
// original file, and re-points FileName/BaseName at the new path with
// a clean Changed state, so the buffer follows the rename. Renaming
// onto the current path is a truthful no-op. Untitled documents, empty
// destinations, and read-only documents fail closed with nothing
// written, nothing removed, and document state untouched; so does a
// failed write (the original is only removed after the new copy
// lands). A failed removal after a successful write reports the error
// with the document left on the original path.
func (d *Document) RenameTo(newPath string, content []byte) error {
	if d.ReadOnly {
		return fmt.Errorf("cannot rename read-only document")
	}
	if d.FileName == "" {
		return fmt.Errorf("cannot rename untitled document")
	}
	if newPath == "" {
		return fmt.Errorf("cannot rename to an empty path")
	}
	if newPath == d.FileName {
		return nil
	}
	out := content
	if d.HasBOM {
		if mark := bomForEncoding(d.Encoding); mark != nil {
			combined := make([]byte, 0, len(mark)+len(content))
			combined = append(combined, mark...)
			combined = append(combined, content...)
			out = combined
		}
	}
	old := d.FileName
	if err := os.WriteFile(newPath, out, 0644); err != nil {
		return fmt.Errorf("failed to write renamed file: %v", err)
	}
	if err := os.Remove(old); err != nil {
		return fmt.Errorf("renamed copy written but original remains: %v", err)
	}
	d.FileName = newPath
	d.BaseName = filepath.Base(newPath)
	d.Changed = false
	return nil
}

// bomForEncoding returns the leading mark for a detected codec name, or
// nil when the codec carries no BOM. Each call builds a fresh slice so
// appends by the caller never share backing arrays.
func bomForEncoding(encoding string) []byte {
	switch encoding {
	case "UTF-8":
		return []byte{0xEF, 0xBB, 0xBF}
	case "UTF-16 LE":
		return []byte{0xFF, 0xFE}
	case "UTF-16 BE":
		return []byte{0xFE, 0xFF}
	case "UTF-32 LE":
		return []byte{0xFF, 0xFE, 0x00, 0x00}
	case "UTF-32 BE":
		return []byte{0x00, 0x00, 0xFE, 0xFF}
	default:
		return nil
	}
}
