package editor

import (
	"os"
	"path/filepath"
	"testing"
)

func TestDocumentIO(t *testing.T) {
	tempDir := t.TempDir()
	testPath := filepath.Join(tempDir, "test_io.txt")

	// 1. Test Save
	doc := NewDocument(1, testPath, nil)
	content := []byte("Hello Go Document I/O")
	err := doc.Save(content)
	if err != nil {
		t.Fatalf("Save failed: %v", err)
	}

	// Verify file on disk
	diskContent, _ := os.ReadFile(testPath)
	if string(diskContent) != "Hello Go Document I/O" {
		t.Errorf("Disk content mismatch, got: %s", string(diskContent))
	}

	// 2. Test Open
	doc2 := NewDocument(2, testPath, nil)
	err = doc2.Open()
	if err != nil {
		t.Fatalf("Open failed: %v", err)
	}

	if doc2.Encoding != "UTF-8" {
		t.Errorf("Expected UTF-8 encoding, got %s", doc2.Encoding)
	}
	if doc2.HasBOM {
		t.Errorf("Expected no BOM")
	}

	// 3. Test BOM Handling
	bomPath := filepath.Join(tempDir, "bom.txt")
	os.WriteFile(bomPath, []byte{0xEF, 0xBB, 0xBF, 'A', 'B', 'C'}, 0644)

	doc3 := NewDocument(3, bomPath, nil)
	doc3.Open()

	if !doc3.HasBOM {
		t.Errorf("Expected BOM to be detected")
	}

	// Save should preserve BOM
	doc3.Save([]byte{'X', 'Y', 'Z'})
	diskBOM, _ := os.ReadFile(bomPath)
	if len(diskBOM) != 6 || diskBOM[0] != 0xEF {
		t.Errorf("BOM was not preserved on save, got %v", diskBOM)
	}
}

func TestDocumentIOErrors(t *testing.T) {
	doc := NewDocument(1, "", nil)
	err := doc.Open()
	if err == nil {
		t.Errorf("Expected error opening empty path")
	}

	err = doc.Save([]byte("test"))
	if err == nil {
		t.Errorf("Expected error saving empty path")
	}

	tempDir := t.TempDir()
	roPath := filepath.Join(tempDir, "ro.txt")
	os.WriteFile(roPath, []byte("ro"), 0444) // Read-only

	docRO := NewDocument(2, roPath, nil)
	docRO.Open()
	if !docRO.ReadOnly {
		t.Errorf("Expected document to be marked read-only")
	}

	err = docRO.Save([]byte("test"))
	if err == nil {
		t.Errorf("Expected error saving read-only document")
	}
}

func TestDocumentIOCodecUnification(t *testing.T) {
	tempDir := t.TempDir()

	// UTF-16 LE buffers report their real codec and BOM instead of
	// falling back to "Unknown" without one.
	u16Path := filepath.Join(tempDir, "utf16.txt")
	os.WriteFile(u16Path, []byte{0xFF, 0xFE, 'A', 0x00}, 0644)
	doc := NewDocument(10, u16Path, nil)
	if err := doc.Open(); err != nil {
		t.Fatalf("Open failed: %v", err)
	}
	if doc.Encoding != "UTF-16 LE" || !doc.HasBOM {
		t.Errorf("Expected UTF-16 LE with BOM, got %q bom=%v", doc.Encoding, doc.HasBOM)
	}

	// Save re-applies the detected encoding's BOM.
	doc.Save([]byte{'X', 0x00})
	disk, _ := os.ReadFile(u16Path)
	if len(disk) != 4 || disk[0] != 0xFF || disk[1] != 0xFE {
		t.Errorf("UTF-16 LE BOM was not re-applied, got %v", disk)
	}

	// Unknown encodings with a stray BOM flag write raw bytes.
	rawPath := filepath.Join(tempDir, "raw.bin")
	raw := NewDocument(11, rawPath, nil)
	raw.Encoding = "Unknown"
	raw.HasBOM = true
	if err := raw.Save([]byte{'Y'}); err != nil {
		t.Fatalf("Save failed: %v", err)
	}
	disk, _ = os.ReadFile(rawPath)
	if len(disk) != 1 || disk[0] != 'Y' {
		t.Errorf("Unknown encoding must write raw bytes, got %v", disk)
	}
}

func TestDocumentRenameTo(t *testing.T) {
	tempDir := t.TempDir()

	// Untitled, empty destination, and read-only fail closed with
	// nothing written and document state untouched.
	if doc := NewDocument(1, "", nil); doc.RenameTo(filepath.Join(tempDir, "x.txt"), []byte("hi")) == nil {
		t.Fatal("untitled rename must fail")
	}
	old := filepath.Join(tempDir, "old.txt")
	os.WriteFile(old, []byte("v1"), 0644)
	if doc := NewDocument(2, old, nil); doc.RenameTo("", []byte("hi")) == nil {
		t.Fatal("empty destination must fail")
	}
	ro := NewDocument(3, old, nil)
	ro.ReadOnly = true
	dst := filepath.Join(tempDir, "new.txt")
	if ro.RenameTo(dst, []byte("hi")) == nil {
		t.Fatal("read-only rename must fail")
	}
	if _, err := os.Stat(dst); !os.IsNotExist(err) {
		t.Fatal("failed rename must write nothing")
	}
	if disk, _ := os.ReadFile(old); string(disk) != "v1" {
		t.Fatalf("failed rename must leave the original: %q", disk)
	}

	// Live rename writes the buffer, removes the original, and
	// re-points the document with a clean state.
	doc := NewDocument(4, old, nil)
	if err := doc.RenameTo(dst, []byte("v2")); err != nil {
		t.Fatalf("RenameTo failed: %v", err)
	}
	if disk, _ := os.ReadFile(dst); string(disk) != "v2" {
		t.Fatalf("destination bytes wrong: %q", disk)
	}
	if _, err := os.Stat(old); !os.IsNotExist(err) {
		t.Fatal("original must be removed")
	}
	if doc.FileName != dst || doc.BaseName != "new.txt" || doc.Changed {
		t.Fatalf("document must follow the rename cleanly: %+v", doc)
	}

	// Renaming onto the current path is a no-op that still reports ok.
	if err := doc.RenameTo(dst, []byte("other")); err != nil {
		t.Fatalf("same-path rename must report ok: %v", err)
	}
	if disk, _ := os.ReadFile(dst); string(disk) != "v2" {
		t.Fatalf("same-path rename must touch nothing: %q", disk)
	}

	// BOM rules match Save: the recorded mark is re-applied.
	bomOld := filepath.Join(tempDir, "bom.txt")
	os.WriteFile(bomOld, []byte{0xEF, 0xBB, 0xBF, 'A'}, 0644)
	bdoc := NewDocument(5, bomOld, nil)
	bdoc.Open()
	bomNew := filepath.Join(tempDir, "bom-new.txt")
	if err := bdoc.RenameTo(bomNew, []byte{'B'}); err != nil {
		t.Fatalf("RenameTo failed: %v", err)
	}
	disk, _ := os.ReadFile(bomNew)
	if len(disk) != 4 || disk[0] != 0xEF || disk[3] != 'B' {
		t.Fatalf("renamed bytes must re-apply the BOM: %v", disk)
	}
}

func TestDocumentOpenPipesToBackend(t *testing.T) {
	tempDir := t.TempDir()

	// Decoded text lands in an attached backend on open.
	u16Path := filepath.Join(tempDir, "utf16.txt")
	os.WriteFile(u16Path, []byte{0xFF, 0xFE, 'h', 0x00, 'i', 0x00}, 0644)
	backend := &stubBackend{}
	doc := NewDocument(20, u16Path, backend)
	if err := doc.Open(); err != nil {
		t.Fatalf("Open failed: %v", err)
	}
	if got := backend.GetText(); got != "hi" {
		t.Errorf("Backend must hold decoded text, got %q", got)
	}
	if doc.Encoding != "UTF-16 LE" || !doc.HasBOM {
		t.Errorf("Codec must record alongside the pipe, got %q bom=%v", doc.Encoding, doc.HasBOM)
	}

	// Nil backends keep detection-only behavior with no panic.
	bare := NewDocument(21, u16Path, nil)
	if err := bare.Open(); err != nil {
		t.Fatalf("Open failed: %v", err)
	}
	if bare.Encoding != "UTF-16 LE" {
		t.Errorf("Detection must still run without a backend, got %q", bare.Encoding)
	}
}
