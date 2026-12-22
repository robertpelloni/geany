package engine

import "testing"

func TestDetectEncodingBOMs(t *testing.T) {
	enc, bom, body := DetectEncoding([]byte{0xEF, 0xBB, 0xBF, 'A'})
	if enc != "UTF-8" || !bom || string(body) != "A" {
		t.Fatalf("UTF-8 BOM wrong: %q %v %q", enc, bom, body)
	}
	enc, bom, body = DetectEncoding([]byte{0xFF, 0xFE, 0x41, 0x00})
	if enc != "UTF-16 LE" || !bom || len(body) != 2 || body[0] != 0x41 {
		t.Fatalf("UTF-16 LE BOM wrong: %q %v %v", enc, bom, body)
	}
	enc, bom, body = DetectEncoding([]byte{0xFE, 0xFF, 0x00, 0x41})
	if enc != "UTF-16 BE" || !bom || len(body) != 2 || body[1] != 0x41 {
		t.Fatalf("UTF-16 BE BOM wrong: %q %v %v", enc, bom, body)
	}
}

func TestDetectEncodingPlainAndEmpty(t *testing.T) {
	enc, bom, body := DetectEncoding([]byte("hello"))
	if enc != "UTF-8" || bom || string(body) != "hello" {
		t.Fatalf("plain ASCII must be BOM-less UTF-8: %q %v %q", enc, bom, body)
	}
	enc, bom, _ = DetectEncoding(nil)
	if enc != "UTF-8" || bom {
		t.Fatalf("empty input must be BOM-less UTF-8: %q %v", enc, bom)
	}
}

func TestDetectEncodingUnknown(t *testing.T) {
	// 0x80 alone is never valid UTF-8 and carries no BOM.
	enc, bom, body := DetectEncoding([]byte{0x80})
	if enc != "Unknown" || bom || len(body) != 1 {
		t.Fatalf("lone continuation byte must be Unknown: %q %v %v", enc, bom, body)
	}
	// A lone BOM prefix byte is not a BOM; it is also invalid UTF-8.
	enc, bom, _ = DetectEncoding([]byte{0xEF})
	if enc != "Unknown" || bom {
		t.Fatalf("lone 0xEF must be Unknown without BOM: %q %v", enc, bom)
	}
}

func TestDetectEncodingUTF32(t *testing.T) {
	enc, bom, body := DetectEncoding([]byte{0xFF, 0xFE, 0x00, 0x00, 0x41, 0x00, 0x00, 0x00})
	if enc != "UTF-32 LE" || !bom || len(body) != 4 || body[0] != 0x41 {
		t.Fatalf("UTF-32 LE BOM wrong: %q %v %v", enc, bom, body)
	}
	enc, bom, body = DetectEncoding([]byte{0x00, 0x00, 0xFE, 0xFF, 0x00, 0x00, 0x00, 0x41})
	if enc != "UTF-32 BE" || !bom || len(body) != 4 || body[3] != 0x41 {
		t.Fatalf("UTF-32 BE BOM wrong: %q %v %v", enc, bom, body)
	}
	// Near miss: FF FE 41 00 is UTF-16 LE, not UTF-32 LE, because the
	// third byte is not 0x00.
	enc, bom, body = DetectEncoding([]byte{0xFF, 0xFE, 0x41, 0x00})
	if enc != "UTF-16 LE" || !bom || len(body) != 2 {
		t.Fatalf("FF FE 41 00 must stay UTF-16 LE: %q %v %v", enc, bom, body)
	}
	// Near miss: 00 00 41 FE is not a UTF-32 BE BOM; 0x41 makes the
	// buffer invalid UTF-8, so it reports Unknown.
	enc, bom, _ = DetectEncoding([]byte{0x00, 0x00, 0x41, 0xFE})
	if enc != "Unknown" || bom {
		t.Fatalf("00 00 41 FE must be Unknown without BOM: %q %v", enc, bom)
	}
}
