package engine

import (
	"encoding/binary"
	"unicode/utf16"
	"unicode/utf8"
)

// DecodeToUTF8 converts data to a UTF-8 string using DetectEncoding's BOM
// sniffing: UTF-16 LE/BE bodies decode through utf16.Decode (unpaired
// surrogates become U+FFFD), UTF-32 LE/BE words decode in the BOM's byte
// order (out-of-range values and surrogate halves become U+FFFD), and BOM-less
// valid UTF-8 passes through unchanged. Trailing partial units (an odd
// byte, three leftover bytes) are dropped and documented rather than
// decoded. Data with no BOM that is not valid UTF-8 reports "Unknown"
// with a best-effort raw passthrough so callers can still display
// something while offering a manual codec choice. Empty input reports
// UTF-8 with an empty string.
func DecodeToUTF8(data []byte) (text string, encoding string) {
	enc, _, body := DetectEncoding(data)
	switch enc {
	case "UTF-8":
		return string(body), enc
	case "UTF-16 LE":
		return decodeUTF16(body, binary.LittleEndian), enc
	case "UTF-16 BE":
		return decodeUTF16(body, binary.BigEndian), enc
	case "UTF-32 LE":
		return decodeUTF32(body, binary.LittleEndian), enc
	case "UTF-32 BE":
		return decodeUTF32(body, binary.BigEndian), enc
	default:
		return string(data), "Unknown"
	}
}

// decodeUTF16 interprets body as 2-byte units in order, dropping a
// trailing lone byte.
func decodeUTF16(body []byte, order binary.ByteOrder) string {
	units := make([]uint16, 0, len(body)/2)
	for i := 0; i+1 < len(body); i += 2 {
		units = append(units, order.Uint16(body[i:i+2]))
	}
	return string(utf16.Decode(units))
}

// decodeUTF32 interprets body as 4-byte words in order, dropping trailing
// partial words and mapping out-of-range values and surrogate halves to
// U+FFFD.
func decodeUTF32(body []byte, order binary.ByteOrder) string {
	runes := make([]rune, 0, len(body)/4)
	for i := 0; i+3 < len(body); i += 4 {
		v := order.Uint32(body[i : i+4])
		r := rune(v)
		if v > utf8.MaxRune || (r >= 0xD800 && r <= 0xDFFF) {
			r = utf8.RuneError
		}
		runes = append(runes, r)
	}
	return string(runes)
}
