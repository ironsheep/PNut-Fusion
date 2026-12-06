package cli_test

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ironsheep/PNut-Fusion/internal/testkit"
)

// How a source file's bytes become text, seen through the compiled image: a
// byte-order mark decides, else UTF-16LE only when the first block looks like
// it, else Latin-1, with a NUL reported at its own line. Each expectation was
// measured on pnut-ts 1.55.13.

// utf16le is text, which must be ASCII, as UTF-16 little-endian bytes with no
// byte-order mark.
func utf16le(text string) string {
	var b strings.Builder
	for _, c := range []byte(text) {
		b.WriteByte(c)
		b.WriteByte(0)
	}
	return b.String()
}

// readBinary returns the bytes of the file name in dir.
func readBinary(t *testing.T, dir, name string) []byte {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(dir, name))
	if err != nil {
		t.Fatal(err)
	}
	return b
}

// binaryOf compiles the source bytes as t.spin2 and returns t.bin.
func binaryOf(t *testing.T, name, src string) []byte {
	t.Helper()
	dir := testkit.Dir(t, testkit.Files{name + ".spin2": src})
	r := testkit.Run(dir, "-q", "--", name+".spin2")
	if r.Code != 0 {
		t.Fatalf("%s: exit %d\n%s", name, r.Code, output(r))
	}
	return readBinary(t, dir, name+".bin")
}

// UTF-16LE with no byte-order mark is recognised from the first block of the
// file, and a file longer than that block loads whole.
//
// Measured on pnut-ts 1.55.13: a 1,200-character comment after the program
// gives the same 6292 bytes as the Latin-1 file.
func TestUTF16LEWithNoMarkLongerThanTheFirstBlockLoads(t *testing.T) {
	text := "{Spin2_v55}\nPUB main() | x\n  x := 1\n'" + strings.Repeat("x", 1200) + "\n"
	plain := binaryOf(t, "long_plain", text)
	if len(plain) != 6292 {
		t.Errorf("the plain image is %d bytes, want 6292", len(plain))
	}
	if got := binaryOf(t, "long_u16le", utf16le(text)); !bytes.Equal(got, plain) {
		t.Errorf("the UTF-16LE image (%d bytes) differs from the plain one (%d bytes)", len(got), len(plain))
	}
}

// Bytes from 0x80 up stay what they are in the image, with a UTF-8 mark in
// front of the file or none.
//
// Measured on pnut-ts 1.55.13: byte "caf\xe9",0 puts 63 61 66 E9 in the 6300
// byte image, and the mark changes nothing.
func TestLatin1HighBytesAreByteFaithfulWithAndWithoutAUTF8Mark(t *testing.T) {
	const body = "{Spin2_v55}\nPUB main() | x\n  x := 1\nDAT\n  s byte \"caf\xe9\", 0\n"
	bare := binaryOf(t, "latin1", body)
	if len(bare) != 6300 || !bytes.Contains(bare, []byte("caf\xe9\x00")) {
		t.Errorf("the image is %d bytes and holds % x, want 6300 bytes holding 63 61 66 e9 00", len(bare), bare[len(bare)-20:])
	}
	if marked := binaryOf(t, "latin1_bom", "\xef\xbb\xbf"+body); !bytes.Equal(marked, bare) {
		t.Errorf("the image with a UTF-8 mark (%d bytes) differs from the one without (%d bytes)", len(marked), len(bare))
	}
}

// A NUL after a UTF-8 mark is reported at its own line.
//
// Measured on pnut-ts 1.55.13: "t.spin2:3:error:File contains NUL bytes at line
// 3", for the mark, two lines of code and then the NUL.
func TestANULAfterAUTF8MarkNamesItsLine(t *testing.T) {
	dir := testkit.Dir(t, testkit.Files{"t.spin2": "\xef\xbb\xbfPUB main()\n  return\n\x00\n"})
	r := testkit.Run(dir, "-q", "--", "t.spin2")
	if r.Code != 1 || r.Stderr != "t.spin2:3:error:File contains NUL bytes at line 3\r\n" {
		t.Errorf("exit %d, stderr %q", r.Code, r.Stderr)
	}
}
