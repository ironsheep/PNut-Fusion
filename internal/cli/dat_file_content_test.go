package cli_test

import (
	"bytes"
	"strings"
	"testing"

	"github.com/ironsheep/PNut-Fusion/internal/testkit"
)

// A DAT FILE directive places the named file's bytes in the image, whatever
// those bytes are. The cases read the bytes back out of the written .obj.

// objectWithFile compiles a DAT-only program holding data.dat with -O and
// returns the bytes of top.obj.
func objectWithFile(t *testing.T, content string) []byte {
	t.Helper()
	dir := testkit.Dir(t, testkit.Files{
		"data.dat":  content,
		"top.spin2": "DAT\n  org\n  file \"data.dat\"\n",
	})
	r := testkit.Run(dir, "-O", "--", "top.spin2")
	if r.Code != 0 || strings.Contains(output(r), "error") {
		t.Fatalf("exit %d\n%s", r.Code, output(r))
	}
	return readBinary(t, dir, "top.obj")
}

// Files whose first bytes spell the marker an older loader used for a failed
// read, and files of any other bytes, are placed in full.
//
// Measured on pnut-ts 1.55.13 with "-O": top.obj is the data file itself, of
// 12, 7 and 5 bytes for the three, and 0 bytes for an empty file.
func TestDatFileContentIsPlacedWhateverItsBytes(t *testing.T) {
	for _, tc := range []struct{ name, content string }{
		{"a file starting with XY$$ZZY", "XY$$ZZYreal\n"},
		{"a file holding exactly XY$$ZZY", "XY$$ZZY"},
		{"a plain file", "\x01\x02\x03\xfe\xff"},
		{"an empty file", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if obj := objectWithFile(t, tc.content); !bytes.Equal(obj, []byte(tc.content)) {
				t.Errorf("the object holds % x, want % x", obj, tc.content)
			}
		})
	}
}

// An empty data file adds no bytes, and a file of one byte adds one.
//
// Measured on pnut-ts 1.55.13 with "-O": the objects are 0 and 1 bytes.
func TestAnEmptyDatFileAddsNoBytes(t *testing.T) {
	empty, one := objectWithFile(t, ""), objectWithFile(t, "\x5a")
	if len(one) != len(empty)+1 {
		t.Errorf("the object of one byte is %d bytes and the empty one %d", len(one), len(empty))
	}
}
