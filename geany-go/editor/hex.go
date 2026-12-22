package editor

import (
	"fmt"
	"strings"
	"sync"
)

// HexView is the byte-level backend for the native Hex viewer tab
// (Notepad++ Hex-Editor parity). It owns a private copy of the inspected
// bytes so hex edits never alias the caller's buffer, and every mutation is
// bounds-checked instead of panicking.
type HexView struct {
	mu   sync.RWMutex
	data []byte
}

func NewHexView(data []byte) *HexView {
	cpy := make([]byte, len(data))
	copy(cpy, data)
	return &HexView{data: cpy}
}

func (h *HexView) Len() int {
	h.mu.RLock()
	defer h.mu.RUnlock()
	return len(h.data)
}

// Bytes returns a copy of the viewed bytes.
func (h *HexView) Bytes() []byte {
	h.mu.RLock()
	defer h.mu.RUnlock()
	cpy := make([]byte, len(h.data))
	copy(cpy, h.data)
	return cpy
}

func (h *HexView) ByteAt(i int) (byte, error) {
	h.mu.RLock()
	defer h.mu.RUnlock()
	if i < 0 || i >= len(h.data) {
		return 0, fmt.Errorf("hex offset %d out of range [0,%d)", i, len(h.data))
	}
	return h.data[i], nil
}

func (h *HexView) SetByte(i int, v byte) error {
	h.mu.Lock()
	defer h.mu.Unlock()
	if i < 0 || i >= len(h.data) {
		return fmt.Errorf("hex offset %d out of range [0,%d)", i, len(h.data))
	}
	h.data[i] = v
	return nil
}

// OpenHexView snapshots data into a document-owned HexView so the Hex tab
// lifecycle follows the document. It replaces any previously opened view.
func (d *Document) OpenHexView(data []byte) *HexView {
	d.Hex = NewHexView(data)
	return d.Hex
}

// HexViewHandle returns the open Hex view, if any.
func (d *Document) HexViewHandle() (*HexView, bool) {
	if d.Hex == nil {
		return nil, false
	}
	return d.Hex, true
}

// CloseHexView drops the document-owned Hex view.
func (d *Document) CloseHexView() {
	d.Hex = nil
}

// Dump renders classic hexdump rows: offset, hex bytes, and ASCII gutter.
// bytesPerRow is clamped to [1,32] and defaults to 16 when non-positive.
func (h *HexView) Dump(bytesPerRow int) string {
	if bytesPerRow <= 0 {
		bytesPerRow = 16
	}
	if bytesPerRow > 32 {
		bytesPerRow = 32
	}
	h.mu.RLock()
	defer h.mu.RUnlock()
	if len(h.data) == 0 {
		return ""
	}
	var sb strings.Builder
	for off := 0; off < len(h.data); off += bytesPerRow {
		end := off + bytesPerRow
		if end > len(h.data) {
			end = len(h.data)
		}
		row := h.data[off:end]
		fmt.Fprintf(&sb, "%08x  ", off)
		for i := 0; i < bytesPerRow; i++ {
			if i < len(row) {
				fmt.Fprintf(&sb, "%02x ", row[i])
			} else {
				sb.WriteString("   ")
			}
			if i == bytesPerRow/2-1 {
				sb.WriteString(" ")
			}
		}
		sb.WriteString(" |")
		for _, c := range row {
			if c >= 32 && c <= 126 {
				sb.WriteByte(c)
			} else {
				sb.WriteByte('.')
			}
		}
		sb.WriteString("|\n")
	}
	return sb.String()
}
