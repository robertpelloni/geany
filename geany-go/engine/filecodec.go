package engine

import (
	"encoding/binary"
	"fmt"
	"os"
	"unicode/utf16"
)

// DecodedFile is the result of opening a buffer through BOM sniffing:
// Text holds the UTF-8 body for the editor, Encoding names the detected
// codec ("UTF-8", "UTF-16 LE", "UTF-16 BE", "UTF-32 LE", "UTF-32 BE", or
// "Unknown"), and HasBOM reports whether a mark was stripped. It mirrors
// the editor Document's Encoding/HasBOM fields so open paths can record
// exactly how the bytes arrived.
type DecodedFile struct {
	Text     string
	Encoding string
	HasBOM   bool
}

// ReadDecoded opens path and decodes its bytes through DecodeToUTF8 so
// UTF-16/32 buffers with BOMs land in the editor as readable UTF-8.
// Unknown bytes pass through best-effort with Encoding "Unknown" so the
// caller can offer a manual codec choice instead of failing the open.
func ReadDecoded(path string) (DecodedFile, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return DecodedFile{}, fmt.Errorf("failed to open file: %w", err)
	}
	enc, hasBOM, _ := DetectEncoding(raw)
	text, _ := DecodeToUTF8(raw)
	return DecodedFile{Text: text, Encoding: enc, HasBOM: hasBOM}, nil
}

// EncodeToBytes renders text in encoding with an optional leading BOM,
// inverting DecodeToUTF8 for the save path; UTF-8 with no BOM is the
// identity. An unrecognized encoding name is an error rather than a
// silent misencode. Go strings cannot hold lone surrogates, and any
// U+FFFD already in text encodes as itself through utf16.Encode.
func EncodeToBytes(text string, encoding string, withBOM bool) ([]byte, error) {
	switch encoding {
	case "UTF-8":
		out := []byte(text)
		if withBOM {
			out = append([]byte{0xEF, 0xBB, 0xBF}, out...)
		}
		return out, nil
	case "UTF-16 LE":
		return encodeUTF16(text, binary.LittleEndian, withBOM, []byte{0xFF, 0xFE})
	case "UTF-16 BE":
		return encodeUTF16(text, binary.BigEndian, withBOM, []byte{0xFE, 0xFF})
	case "UTF-32 LE":
		return encodeUTF32(text, binary.LittleEndian, withBOM, []byte{0xFF, 0xFE, 0x00, 0x00})
	case "UTF-32 BE":
		return encodeUTF32(text, binary.BigEndian, withBOM, []byte{0x00, 0x00, 0xFE, 0xFF})
	default:
		return nil, fmt.Errorf("unsupported encoding %q", encoding)
	}
}

// WriteEncodedFile saves text to path in encoding with an optional BOM.
func WriteEncodedFile(path string, text string, encoding string, withBOM bool) error {
	raw, err := EncodeToBytes(text, encoding, withBOM)
	if err != nil {
		return err
	}
	if err := os.WriteFile(path, raw, 0o644); err != nil {
		return fmt.Errorf("failed to write file: %w", err)
	}
	return nil
}

// encodeUTF16 maps text through utf16.Encode in order with an optional BOM.
func encodeUTF16(text string, order binary.ByteOrder, withBOM bool, mark []byte) ([]byte, error) {
	var out []byte
	if withBOM {
		out = append(out, mark...)
	}
	for _, unit := range utf16.Encode([]rune(text)) {
		var pair [2]byte
		order.PutUint16(pair[:], unit)
		out = append(out, pair[:]...)
	}
	return out, nil
}

// encodeUTF32 maps text rune by rune in order with an optional BOM;
// non-characters and out-of-range runes cannot occur in a Go string.
func encodeUTF32(text string, order binary.ByteOrder, withBOM bool, mark []byte) ([]byte, error) {
	var out []byte
	if withBOM {
		out = append(out, mark...)
	}
	for _, r := range text {
		var word [4]byte
		order.PutUint32(word[:], uint32(r))
		out = append(out, word[:]...)
	}
	return out, nil
}
