package editor

// Line-based comparison backend for the side-by-side Compare view
// (Notepad++ Compare plugin parity). DiffLines computes the longest-common-
// subsequence edit script between two line slices. It runs in O(n*m) time and
// memory, which suits interactive side-by-side views of typical source files;
// callers diffing generated or minified giants should chunk first.
type DiffOp int

const (
	DiffSame DiffOp = iota
	DiffDel
	DiffAdd
)

// DiffLine is one row of the comparison: unchanged lines carry both indexes,
// deletions carry only an A index, additions only a B index.
type DiffLine struct {
	Op     DiffOp
	AIndex int
	BIndex int
	Text   string
}

func DiffLines(a, b []string) []DiffLine {
	n, m := len(a), len(b)
	if n == 0 && m == 0 {
		return nil
	}
	// LCS length table over line suffixes.
	lcs := make([][]int, n+1)
	for i := range lcs {
		lcs[i] = make([]int, m+1)
	}
	for i := n - 1; i >= 0; i-- {
		for j := m - 1; j >= 0; j-- {
			if a[i] == b[j] {
				lcs[i][j] = lcs[i+1][j+1] + 1
			} else if lcs[i+1][j] >= lcs[i][j+1] {
				lcs[i][j] = lcs[i+1][j]
			} else {
				lcs[i][j] = lcs[i][j+1]
			}
		}
	}
	var out []DiffLine
	i, j := 0, 0
	for i < n && j < m {
		switch {
		case a[i] == b[j]:
			out = append(out, DiffLine{Op: DiffSame, AIndex: i, BIndex: j, Text: a[i]})
			i++
			j++
		case lcs[i+1][j] >= lcs[i][j+1]:
			out = append(out, DiffLine{Op: DiffDel, AIndex: i, BIndex: -1, Text: a[i]})
			i++
		default:
			out = append(out, DiffLine{Op: DiffAdd, AIndex: -1, BIndex: j, Text: b[j]})
			j++
		}
	}
	for ; i < n; i++ {
		out = append(out, DiffLine{Op: DiffDel, AIndex: i, BIndex: -1, Text: a[i]})
	}
	for ; j < m; j++ {
		out = append(out, DiffLine{Op: DiffAdd, AIndex: -1, BIndex: j, Text: b[j]})
	}
	return out
}

// DiffChanged returns only the added and deleted rows for gutter rendering.
func DiffChanged(rows []DiffLine) []DiffLine {
	out := make([]DiffLine, 0, len(rows))
	for _, r := range rows {
		if r.Op != DiffSame {
			out = append(out, r)
		}
	}
	return out
}

// DiffClean reports whether two line slices are identical.
func DiffClean(rows []DiffLine) bool {
	for _, r := range rows {
		if r.Op != DiffSame {
			return false
		}
	}
	return true
}

// DiffLines runs the comparison backend for the owning document so UI
// adapters have one entry point on the *Document handle they already hold.
func (d *Document) DiffLines(a, b []string) []DiffLine {
	return DiffLines(a, b)
}
