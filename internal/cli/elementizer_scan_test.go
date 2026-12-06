package cli_test

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"github.com/ironsheep/PNut-Fusion/internal/testkit"
)

// Elementizer scan bookkeeping seen through the compiler's output: a comment
// removed from a line must leave every later token at its true place. The
// expected bytes follow from the language rules, and each was measured on
// pnut-ts 1.55.13.

// compiledImage compiles top.spin2 holding src with the options and returns
// the exit code and the bytes of top.bin, or nil when none was written.
func compiledImage(t *testing.T, src string, opts ...string) (int, []byte) {
	t.Helper()
	dir := testkit.Dir(t, testkit.Files{"top.spin2": src})
	r := testkit.Run(dir, append(opts, "--", "top.spin2")...)
	bin, err := os.ReadFile(filepath.Join(dir, "top.bin"))
	if err != nil {
		bin = nil
	}
	if r.Code != 0 {
		t.Logf("exit %d\n%s", r.Code, output(r))
	}
	return r.Code, bin
}

// A DAT-only program's binary is exactly its data bytes.
func dataImage(t *testing.T, con, dat string) []byte {
	t.Helper()
	code, bin := compiledImage(t, "CON\n"+con+"\nDAT\n  org\n  byte "+dat+"\n")
	if code != 0 {
		t.Fatalf("exit %d", code)
	}
	return bin
}

// A {{doc}} comment before a constant name leaves the name intact, in column 3
// or in column 1.
//
// Measured on pnut-ts 1.55.13: both forms give the two bytes 01 03.
func TestADocCommentBeforeAConstantNameLeavesTheName(t *testing.T) {
	for name, con := range map[string]string{
		"indented":    "  A = 1\n  {{d}}F = 3\n",
		"in column 1": "  A = 1\n{{d}}F = 3\n",
	} {
		if got := dataImage(t, con, "A, F"); !bytes.Equal(got, []byte{1, 3}) {
			t.Errorf("%s: image % x, want 01 03", name, got)
		}
	}
}

// A {{doc}} comment that spans two lines leaves the rest of its closing line
// in the expression.
//
// Measured on pnut-ts 1.55.13: A = 1 {{a / b}}+2+4 gives the one byte 07.
func TestADocCommentSpanningLinesLeavesTheRestOfItsClosingLine(t *testing.T) {
	if got := dataImage(t, "  A = 1 {{a\n  b}}+2+4\n", "A"); !bytes.Equal(got, []byte{7}) {
		t.Errorf("image % x, want 07", got)
	}
}

// A brace comment between two DEBUG arguments does not change the image.
//
// Measured on pnut-ts 1.55.13: debug(udec(abc){c}, udec(abc)) with -d writes
// the same 9244 bytes as debug(udec(abc), udec(abc)).
func TestABraceCommentBetweenDebugArgumentsDoesNotChangeTheImage(t *testing.T) {
	code, withComment := compiledImage(t, "PUB main() | abc\n  debug(udec(abc){c}, udec(abc))\n", "-d")
	if code != 0 {
		t.Fatalf("with the comment: exit %d", code)
	}
	code, plain := compiledImage(t, "PUB main() | abc\n  debug(udec(abc), udec(abc))\n", "-d")
	if code != 0 {
		t.Fatalf("without the comment: exit %d", code)
	}
	if len(plain) != 9244 {
		t.Errorf("the plain image is %d bytes, want 9244", len(plain))
	}
	if !bytes.Equal(withComment, plain) {
		t.Errorf("the image with the comment (%d bytes) differs from the one without (%d bytes)", len(withComment), len(plain))
	}
}
