package engine

import "unicode/utf8"

// DetectEncoding sniffs a byte buffer the way the Notepad++ Encoding menu
// expects: byte-order marks win first (UTF-8, UTF-32 LE, UTF-32 BE,
// UTF-16 LE, UTF-16 BE), then a UTF-8 validity check, and anything else
// reports "Unknown" so callers can fall back to a user-chosen codec
// instead of misdecoding. The four-byte UTF-32 marks are tested before the
// two-byte UTF-16 ones because FF FE 00 00 carries the FF FE prefix. It
// returns the display label, whether a BOM was present, and the body with
// any BOM stripped. The body aliases data (no copy); empty input reports
// UTF-8 with no BOM. Lone-prefix inputs (e.g. a single 0xEF byte) are not
// BOMs and fall through to the validity check.
func DetectEncoding(data []byte) (encoding string, hasBOM bool, body []byte) {
	if len(data) >= 3 && data[0] == 0xEF && data[1] == 0xBB && data[2] == 0xBF {
		return "UTF-8", true, data[3:]
	}
	if len(data) >= 4 && data[0] == 0xFF && data[1] == 0xFE && data[2] == 0x00 && data[3] == 0x00 {
		return "UTF-32 LE", true, data[4:]
	}
	if len(data) >= 4 && data[0] == 0x00 && data[1] == 0x00 && data[2] == 0xFE && data[3] == 0xFF {
		return "UTF-32 BE", true, data[4:]
	}
	if len(data) >= 2 && data[0] == 0xFF && data[1] == 0xFE {
		return "UTF-16 LE", true, data[2:]
	}
	if len(data) >= 2 && data[0] == 0xFE && data[1] == 0xFF {
		return "UTF-16 BE", true, data[2:]
	}
	if utf8.Valid(data) {
		return "UTF-8", false, data
	}
	return "Unknown", false, data
}
