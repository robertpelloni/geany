package search

import (
	"bytes"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"unicode/utf8"
)

// FileHit is one Find in Files match (Notepad++ Search > Find in Files):
// the file path as walked, the 1-based line number, the 1-based rune
// column where the match starts within that line, and the full line text
// without its line break so UIs can render `path:line:col: text`.
type FileHit struct {
	Path   string
	Line   int
	Column int
	Text   string
}

// FindInFiles searches every text file under root (recursively) for
// pattern, reusing FindAll per line so MatchCase/WholeWord/Regex semantics
// stay identical to single-buffer search. An empty pattern yields no hits.
// extensions filters by file suffix (e.g. ".go", "txt"); nil or empty means
// all files. maxFiles caps how many files are read (<=0 unlimited) and
// maxHits caps returned hits (<=0 unlimited); both stop the walk early.
// `.git` directories are skipped. Files that cannot be read or that contain
// a NUL byte (binary) are skipped without aborting the search. A bad regex
// pattern aborts with the compile error and no partial hits: it is probed
// once before the walk so errors surface even for empty trees. Results
// arrive in stable order: file path ascending, then line, then column.
func (e *Engine) FindInFiles(root string, pattern string, flags SearchFlags, extensions []string, maxFiles int, maxHits int) ([]FileHit, error) {
	if pattern == "" {
		return nil, nil
	}
	info, err := os.Stat(root)
	if err != nil {
		return nil, err
	}
	if !info.IsDir() {
		return nil, fs.ErrInvalid
	}
	// Probe once so an invalid regex fails before any file is opened.
	if _, err := e.FindAll(" ", pattern, flags); err != nil {
		return nil, err
	}

	wantExt := make(map[string]bool, len(extensions))
	for _, ext := range extensions {
		ext = strings.ToLower(strings.TrimSpace(ext))
		if ext == "" {
			continue
		}
		if !strings.HasPrefix(ext, ".") {
			ext = "." + ext
		}
		wantExt[ext] = true
	}

	var paths []string
	walkErr := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil // Skip unreadable entries, keep the search going.
		}
		if d.IsDir() {
			if d.Name() == ".git" {
				return filepath.SkipDir
			}
			return nil
		}
		if len(wantExt) > 0 && !wantExt[strings.ToLower(filepath.Ext(path))] {
			return nil
		}
		paths = append(paths, path)
		return nil
	})
	if walkErr != nil {
		return nil, walkErr
	}
	sort.Strings(paths)

	var out []FileHit
	read := 0
FileLoop:
	for _, path := range paths {
		if maxFiles > 0 && read >= maxFiles {
			break
		}
		content, err := os.ReadFile(path)
		if err != nil {
			continue // Skip unreadable files without aborting.
		}
		read++
		if bytes.IndexByte(content, 0) >= 0 {
			continue // Binary file: text search has nothing to show.
		}
		lines := strings.Split(string(content), "\n")
		for i, raw := range lines {
			line := strings.TrimSuffix(raw, "\r")
			matches, err := e.FindAll(line, pattern, flags)
			if err != nil {
				return nil, err
			}
			for _, m := range matches {
				if maxHits > 0 && len(out) >= maxHits {
					break FileLoop
				}
				out = append(out, FileHit{
					Path:   path,
					Line:   i + 1,
					Column: utf8.RuneCountInString(line[:m.Start]) + 1,
					Text:   line,
				})
			}
		}
	}
	return out, nil
}
