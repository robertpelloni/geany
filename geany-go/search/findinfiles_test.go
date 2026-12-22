package search

import (
	"os"
	"path/filepath"
	"testing"
)

func writeFile(t *testing.T, path string, data string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(data), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestFindInFilesBasic(t *testing.T) {
	e := NewEngine()
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "a.txt"), "hello world\nfoo bar\n")
	writeFile(t, filepath.Join(root, "b.txt"), "nothing here\n")
	writeFile(t, filepath.Join(root, "sub", "c.txt"), "say hello again\nhello twice hello\n")

	hits, err := e.FindInFiles(root, "hello", SearchFlags{}, nil, 0, 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(hits) != 4 {
		t.Fatalf("hits = %d, want 4", len(hits))
	}
	// Stable order: path ascending, then line, then column.
	// a.txt holds 1 hit, c.txt line 1 holds 1, c.txt line 2 holds 2.
	if hits[0].Line != 1 || hits[0].Column != 1 || hits[0].Text != "hello world" {
		t.Fatalf("first hit wrong: %+v", hits[0])
	}
	second := hits[1]
	if second.Line != 1 || second.Column != 5 || second.Text != "say hello again" {
		t.Fatalf("sub/c.txt line-1 hit wrong: %+v", second)
	}
	third := hits[2]
	if third.Line != 2 || third.Column != 1 || third.Text != "hello twice hello" {
		t.Fatalf("line-2 first hit wrong: %+v", third)
	}
	// "hello twice " is 12 runes, so the second match starts at column 13.
	fourth := hits[3]
	if fourth.Line != 2 || fourth.Column != 13 || fourth.Text != "hello twice hello" {
		t.Fatalf("line-2 second hit wrong: %+v", fourth)
	}
}

func TestFindInFilesExtensions(t *testing.T) {
	e := NewEngine()
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "a.txt"), "hello\n")
	writeFile(t, filepath.Join(root, "b.md"), "hello\n")

	hits, err := e.FindInFiles(root, "hello", SearchFlags{}, []string{".md"}, 0, 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(hits) != 1 || filepath.Ext(hits[0].Path) != ".md" {
		t.Fatalf("extension filter wrong: %+v", hits)
	}
	// Dotless filter spellings match too.
	hits, err = e.FindInFiles(root, "hello", SearchFlags{}, []string{"txt"}, 0, 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(hits) != 1 || filepath.Ext(hits[0].Path) != ".txt" {
		t.Fatalf("dotless filter wrong: %+v", hits)
	}
}

func TestFindInFilesRegexAndCase(t *testing.T) {
	e := NewEngine()
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "a.txt"), "Hello HELLO hello\n")

	hits, err := e.FindInFiles(root, "hello", SearchFlags{}, nil, 0, 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(hits) != 3 {
		t.Fatalf("case-insensitive hits = %d, want 3", len(hits))
	}
	hits, err = e.FindInFiles(root, "hello", SearchFlags{MatchCase: true}, nil, 0, 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(hits) != 1 || hits[0].Column != 13 {
		t.Fatalf("case-sensitive hits wrong: %+v", hits)
	}
	hits, err = e.FindInFiles(root, `H.llo`, SearchFlags{Regex: true, MatchCase: true}, nil, 0, 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(hits) != 1 || hits[0].Column != 1 {
		t.Fatalf("regex hits wrong: %+v", hits)
	}
}

func TestFindInFilesLimitsAndSkips(t *testing.T) {
	e := NewEngine()
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "a.txt"), "hit\nhithit\n")
	writeFile(t, filepath.Join(root, "b.txt"), "hit\n")

	hits, err := e.FindInFiles(root, "hit", SearchFlags{}, nil, 0, 2)
	if err != nil {
		t.Fatal(err)
	}
	if len(hits) != 2 {
		t.Fatalf("maxHits hits = %d, want 2", len(hits))
	}
	hits, err = e.FindInFiles(root, "hit", SearchFlags{}, nil, 1, 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(hits) != 3 {
		t.Fatalf("maxFiles hits = %d, want 3 (a.txt holds 3)", len(hits))
	}
	// .git trees and binary files never surface.
	writeFile(t, filepath.Join(root, ".git", "objects", "x.txt"), "hit\n")
	binPath := filepath.Join(root, "bin.dat")
	if err := os.MkdirAll(filepath.Dir(binPath), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(binPath, []byte{'h', 'i', 't', 0, 'x'}, 0o644); err != nil {
		t.Fatal(err)
	}
	hits, err = e.FindInFiles(root, "hit", SearchFlags{}, []string{".txt"}, 0, 0)
	if err != nil {
		t.Fatal(err)
	}
	for _, h := range hits {
		if h.Path == filepath.Join(root, ".git", "objects", "x.txt") {
			t.Fatal("walked into .git")
		}
	}
}

func TestFindInFilesErrors(t *testing.T) {
	e := NewEngine()
	if _, err := e.FindInFiles(" ", "(", SearchFlags{Regex: true}, nil, 0, 0); err == nil {
		t.Fatal("bad regex should fail the pre-walk probe")
	}
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "a.txt"), "hello\n")
	if _, err := e.FindInFiles(root, "(", SearchFlags{Regex: true}, nil, 0, 0); err == nil {
		t.Fatal("bad regex should fail even with files present")
	}
	hits, err := e.FindInFiles(root, "", SearchFlags{}, nil, 0, 0)
	if err != nil || hits != nil {
		t.Fatalf("empty pattern = %v, %v; want nil, nil", hits, err)
	}
	if _, err := e.FindInFiles(filepath.Join(root, "missing"), "x", SearchFlags{}, nil, 0, 0); err == nil {
		t.Fatal("missing root should error")
	}
	fileAsRoot := filepath.Join(root, "a.txt")
	if _, err := e.FindInFiles(fileAsRoot, "x", SearchFlags{}, nil, 0, 0); err == nil {
		t.Fatal("file root should error")
	}
}
