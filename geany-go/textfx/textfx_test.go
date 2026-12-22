package textfx

import (
	"strings"
	"testing"
	"time"
)

func TestSortLines(t *testing.T) {
	input := "banana\nApple\nCherry"
	expectedInsensitive := "Apple\nbanana\nCherry"
	if res := SortLines(input, true, false); res != expectedInsensitive {
		t.Errorf("Expected %q, got %q", expectedInsensitive, res)
	}

	expectedSensitive := "Apple\nCherry\nbanana"
	if res := SortLines(input, true, true); res != expectedSensitive {
		t.Errorf("Expected %q, got %q", expectedSensitive, res)
	}
}

func TestToProperCase(t *testing.T) {
	input := "hello world from go"
	expected := "Hello World From Go"
	if res := ToProperCase(input); res != expected {
		t.Errorf("Expected %q, got %q", expected, res)
	}
}

func TestToSentenceCase(t *testing.T) {
	input := "hello world! how are you?"
	expected := "Hello world! How are you?"
	if res := ToSentenceCase(input); res != expected {
		t.Errorf("Expected %q, got %q", expected, res)
	}
}

func TestRemoveBlankLines(t *testing.T) {
	input := "hello\n\n  \nworld\n\n!"
	expected := "hello\nworld\n!"
	if res := RemoveBlankLines(input); res != expected {
		t.Errorf("Expected %q, got %q", expected, res)
	}
}

func TestRemoveDuplicateLines(t *testing.T) {
	input := "a\na\nb\nc\nc\nc\nd"
	expected := "a\nb\nc\nd"
	if res := RemoveDuplicateLines(input); res != expected {
		t.Errorf("Expected %q, got %q", expected, res)
	}
}

func TestEncodeBase64(t *testing.T) {
	input := "Hello, Geany Ultra!"
	encoded := EncodeBase64(input)
	expected := "SGVsbG8sIEdlYW55IFVsdHJhIQ=="
	if encoded != expected {
		t.Errorf("Expected %q, got %q", expected, encoded)
	}
}

func TestDecodeBase64(t *testing.T) {
	input := "SGVsbG8sIEdlYW55IFVsdHJhIQ=="
	decoded, err := DecodeBase64(input)
	if err != nil {
		t.Fatalf("Unexpected error decoding base64: %v", err)
	}
	expected := "Hello, Geany Ultra!"
	if decoded != expected {
		t.Errorf("Expected %q, got %q", expected, decoded)
	}

	// Invalid input test
	_, err = DecodeBase64("!!!invalid-base64!!!")
	if err == nil {
		t.Errorf("Expected error for invalid base64, got nil")
	}
}

func TestDuplicateLine(t *testing.T) {
	input := "a\nb\nc"
	if res := DuplicateLine(input, 2); res != "a\nb\nb\nc" {
		t.Errorf("Expected %q, got %q", "a\nb\nb\nc", res)
	}
	// Lines clamp into the buffer.
	if res := DuplicateLine(input, 0); res != "a\na\nb\nc" {
		t.Errorf("Expected %q, got %q", "a\na\nb\nc", res)
	}
	if res := DuplicateLine(input, 9); res != "a\nb\nc\nc" {
		t.Errorf("Expected %q, got %q", "a\nb\nc\nc", res)
	}
}

func TestMoveLineUpDown(t *testing.T) {
	input := "a\nb\nc"
	if res, ok := MoveLineUp(input, 2); !ok || res != "b\na\nc" {
		t.Errorf("Expected %q, true, got %q, %v", "b\na\nc", res, ok)
	}
	if res, ok := MoveLineDown(input, 2); !ok || res != "a\nc\nb" {
		t.Errorf("Expected %q, true, got %q, %v", "a\nc\nb", res, ok)
	}
	// Boundaries fail closed.
	if res, ok := MoveLineUp(input, 1); ok || res != input {
		t.Errorf("Expected %q, false, got %q, %v", input, res, ok)
	}
	if res, ok := MoveLineDown(input, 3); ok || res != input {
		t.Errorf("Expected %q, false, got %q, %v", input, res, ok)
	}
	// Lines clamp into the buffer.
	if res, ok := MoveLineDown(input, 0); !ok || res != "b\na\nc" {
		t.Errorf("Expected %q, true, got %q, %v", "b\na\nc", res, ok)
	}
	if res, ok := MoveLineUp(input, 9); !ok || res != "a\nc\nb" {
		t.Errorf("Expected %q, true, got %q, %v", "a\nc\nb", res, ok)
	}
}

func TestDateTimeStamp(t *testing.T) {
	fixed := time.Date(2026, time.December, 22, 10, 30, 0, 0, time.UTC)
	if res := DateTimeStamp(fixed); res != "2026-12-22 10:30:00" {
		t.Errorf("Expected %q, got %q", "2026-12-22 10:30:00", res)
	}
}

func TestSplitLines(t *testing.T) {
	if res := SplitLines("aaa bbb ccc", 5); res != "aaa\nbbb\nccc" {
		t.Errorf("Expected %q, got %q", "aaa\nbbb\nccc", res)
	}
	// No space within the limit hard-splits.
	if res := SplitLines("abcdefgh", 3); res != "abc\ndef\ngh" {
		t.Errorf("Expected %q, got %q", "abc\ndef\ngh", res)
	}
	// Short lines pass through; non-positive widths change nothing.
	if res := SplitLines("a\nb", 5); res != "a\nb" {
		t.Errorf("Expected %q, got %q", "a\nb", res)
	}
	if res := SplitLines("a b", 0); res != "a b" {
		t.Errorf("Expected %q, got %q", "a b", res)
	}
}

func TestTabSpace(t *testing.T) {
	if res := TabToSpace("a\tb"); res != "a    b" {
		t.Errorf("Expected %q, got %q", "a    b", res)
	}
	if res := SpaceToTab("    x"); res != "\tx" {
		t.Errorf("Expected %q, got %q", "\tx", res)
	}
	// Short remainders and interior spacing stay untouched.
	if res := SpaceToTab("  x"); res != "  x" {
		t.Errorf("Expected %q, got %q", "  x", res)
	}
	if res := SpaceToTab("a  b"); res != "a  b" {
		t.Errorf("Expected %q, got %q", "a  b", res)
	}
}

func TestDeleteLine(t *testing.T) {
	input := "a\nb\nc"
	if res := DeleteLine(input, 2); res != "a\nc" {
		t.Errorf("Expected %q, got %q", "a\nc", res)
	}
	// Lines clamp into the buffer.
	if res := DeleteLine(input, 0); res != "b\nc" {
		t.Errorf("Expected %q, got %q", "b\nc", res)
	}
	if res := DeleteLine(input, 9); res != "a\nb" {
		t.Errorf("Expected %q, got %q", "a\nb", res)
	}
	// Deleting the only line yields empty text.
	if res := DeleteLine("x", 1); res != "" {
		t.Errorf("Expected %q, got %q", "", res)
	}
}

func TestConvertEOLSpace(t *testing.T) {
	input := "a\r\nb\nc\rd"
	if res := ConvertEOLToSpace(input); res != "a b c d" {
		t.Errorf("Expected %q, got %q", "a b c d", res)
	}
	// Runs of spaces become runs of newlines with no collapsing.
	if res := ConvertSpaceToEOL("a  b"); res != "a\n\nb" {
		t.Errorf("Expected %q, got %q", "a\n\nb", res)
	}
}

func TestReverseLineOrder(t *testing.T) {
	input := "a\nb\nc"
	if res := ReverseLineOrder(input); res != "c\nb\na" {
		t.Errorf("Expected %q, got %q", "c\nb\na", res)
	}
	// A single line reverses onto itself.
	if res := ReverseLineOrder("x"); res != "x" {
		t.Errorf("Expected %q, got %q", "x", res)
	}
}

func TestJoinLines(t *testing.T) {
	input := "a\nb\nc"
	if res, ok := JoinLines(input, 1, 3); !ok || res != "a b c" {
		t.Errorf("Expected %q, true, got %q, %v", "a b c", res, ok)
	}
	// Reversed ranges normalize.
	if res, ok := JoinLines(input, 3, 2); !ok || res != "a\nb c" {
		t.Errorf("Expected %q, true, got %q, %v", "a\nb c", res, ok)
	}
	// Ranges covering fewer than two lines report false unchanged.
	if res, ok := JoinLines(input, 2, 2); ok || res != input {
		t.Errorf("Expected %q, false, got %q, %v", input, res, ok)
	}
	if res, ok := JoinLines(input, 3, 9); ok || res != input {
		t.Errorf("Expected %q, false, got %q, %v", input, res, ok)
	}
}

func TestInvertCase(t *testing.T) {
	if res := ToInvertCase("hELLO wORLD 123!"); res != "Hello World 123!" {
		t.Errorf("Expected %q, got %q", "Hello World 123!", res)
	}
	if res := ToInvertCase(""); res != "" {
		t.Errorf("Expected empty, got %q", res)
	}
	// Double inversion is the identity.
	if res := ToInvertCase(ToInvertCase("aB1")); res != "aB1" {
		t.Errorf("Expected %q, got %q", "aB1", res)
	}
}

func TestIndentOutdent(t *testing.T) {
	if res := IndentLines("a\nb"); res != "\ta\n\tb" {
		t.Errorf("Expected %q, got %q", "\ta\n\tb", res)
	}
	if res := OutdentLines("\ta\n\tb"); res != "a\nb" {
		t.Errorf("Expected %q, got %q", "a\nb", res)
	}
	// Up to one tabWidth of spaces outdents; longer runs keep the rest.
	if res := OutdentLines("    x"); res != "x" {
		t.Errorf("Expected %q, got %q", "x", res)
	}
	if res := OutdentLines("  x"); res != "x" {
		t.Errorf("Expected %q, got %q", "x", res)
	}
	if res := OutdentLines("      x"); res != "  x" {
		t.Errorf("Expected %q, got %q", "  x", res)
	}
	// No leading whitespace passes through; round-trip is exact.
	if res := OutdentLines("x"); res != "x" {
		t.Errorf("Expected %q, got %q", "x", res)
	}
	if res := OutdentLines(IndentLines("a\n\nb")); res != "a\n\nb" {
		t.Errorf("Expected round-trip %q, got %q", "a\n\nb", res)
	}
}

func TestCommentLines(t *testing.T) {
	// Non-blank lines gain the prefix plus one space; blanks pass.
	if res := CommentLines("a\n\nb", "//"); res != "// a\n\n// b" {
		t.Errorf("Expected %q, got %q", "// a\n\n// b", res)
	}
	if res := CommentLines("x = 1", "#"); res != "# x = 1" {
		t.Errorf("Expected %q, got %q", "# x = 1", res)
	}
	// Uncomment strips one level plus the added space; the pair
	// round-trips exactly and already-commented lines stack.
	if res := UncommentLines("// a\n\n// b", "//"); res != "a\n\nb" {
		t.Errorf("Expected %q, got %q", "a\n\nb", res)
	}
	if res := UncommentLines("#x", "#"); res != "x" {
		t.Errorf("Expected %q, got %q", "x", res)
	}
	if res := CommentLines("// a", "//"); res != "// // a" {
		t.Errorf("Expected %q, got %q", "// // a", res)
	}
	if res := UncommentLines("// // a", "//"); res != "// a" {
		t.Errorf("Expected %q, got %q", "// a", res)
	}
	// Line-start only: indented prefixes stay put.
	if res := UncommentLines("  // x", "//"); res != "  // x" {
		t.Errorf("Expected %q, got %q", "  // x", res)
	}
	// Empty prefixes change nothing.
	if res := CommentLines("a", ""); res != "a" {
		t.Errorf("Expected %q, got %q", "a", res)
	}
	if res := UncommentLines("// a", ""); res != "// a" {
		t.Errorf("Expected %q, got %q", "// a", res)
	}
	if res := UncommentLines(CommentLines("a\n\nb", "//"), "//"); res != "a\n\nb" {
		t.Errorf("Expected round-trip %q, got %q", "a\n\nb", res)
	}
}

func TestRandomCase(t *testing.T) {
	// Letters survive with case randomized; non-letters stay put.
	res := ToRandomCase("ab12!", 1)
	if len([]rune(res)) != 5 {
		t.Fatalf("Expected 5 runes, got %q", res)
	}
	if got := strings.ToLower(res); got != "ab12!" {
		t.Errorf("Expected letters preserved as %q, got %q", "ab12!", got)
	}
	if res[2] != '1' || res[3] != '2' || res[4] != '!' {
		t.Errorf("Non-letters must pass through untouched, got %q", res)
	}
	// Same seed is deterministic; empty stays empty.
	if again := ToRandomCase("ab12!", 1); again != res {
		t.Errorf("Same seed must repeat, got %q then %q", res, again)
	}
	if empty := ToRandomCase("", 7); empty != "" {
		t.Errorf("Expected empty, got %q", empty)
	}
}
