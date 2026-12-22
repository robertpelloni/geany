package editor

import (
	"fmt"

	"github.com/geany/geany-go/engine"
)

// OpenDecoded opens path the way the editor's File > Open path should:
// bytes travel through engine.ReadDecoded so UTF-16/32 buffers with BOMs
// land as readable UTF-8, the detected Encoding and HasBOM are recorded
// on the document exactly as sniffed, and the decoded text is loaded into
// backend. Unknown bytes open best-effort with Encoding "Unknown" so the
// UI can offer a manual codec choice. A nil backend is an error because
// there is nowhere to load the text.
func OpenDecoded(id int, path string, backend Backend) (*Document, error) {
	if backend == nil {
		return nil, fmt.Errorf("editor: cannot open %q with a nil backend", path)
	}
	decoded, err := engine.ReadDecoded(path)
	if err != nil {
		return nil, err
	}
	doc := NewDocument(id, path, backend)
	doc.Encoding = decoded.Encoding
	doc.HasBOM = decoded.HasBOM
	backend.SetText(decoded.Text)
	return doc, nil
}
