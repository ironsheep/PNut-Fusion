package cli_test

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"github.com/ironsheep/PNut-Fusion/internal/testkit"
)

// Every line the preprocessor hands the compiler is known by the file it was
// read from, so an error in an included file names that file at its own
// line, an error after the include names the includer, and the DEBUG text of
// an included file is its own. Each case was measured on pnut-ts 1.55.13.

// wantSingleError requires a failed run whose only output is the error text,
// and no binary.
func wantSingleError(t *testing.T, dir string, r testkit.Result, want string) {
	t.Helper()
	if r.Code != 1 || r.Stderr != want+"\r\n" {
		t.Errorf("exit %d, stderr %q, want %q", r.Code, r.Stderr, want+"\r\n")
	}
	if _, err := os.Stat(filepath.Join(dir, "top.bin")); err == nil {
		t.Error("top.bin was written")
	}
}

// debugImage compiles top.spin2 of dir with -d and returns top.bin.
func debugImage(t *testing.T, dir, top string) []byte {
	t.Helper()
	r := testkit.Run(dir, "-q", "-d", "--", top+".spin2")
	if r.Code != 0 {
		t.Fatalf("%s: exit %d\n%s", top, r.Code, output(r))
	}
	bin, err := os.ReadFile(filepath.Join(dir, top+".bin"))
	if err != nil {
		t.Fatal(err)
	}
	return bin
}

// requireFlatBuild requires the build of top with includes to hold every
// text and to equal the build of the same lines in one file.
func requireFlatBuild(t *testing.T, files testkit.Files, texts ...string) {
	t.Helper()
	dir := testkit.Dir(t, files)
	withInclude := debugImage(t, dir, "top")
	for _, text := range texts {
		if !bytes.Contains(withInclude, []byte(text)) {
			t.Errorf("the image lacks %q", text)
		}
	}
	if flat := debugImage(t, dir, "flat"); !bytes.Equal(withInclude, flat) {
		t.Errorf("the build with includes (%d bytes) differs from the flat one (%d bytes)", len(withInclude), len(flat))
	}
}

// An error in the includer after an include is the includer's, at its own line.
//
// Measured on pnut-ts 1.55.13: "top.spin2:3:error:Expected an instruction or
// variable".
func TestAnErrorInTheIncluderAfterAnIncludeIsTheIncluders(t *testing.T) {
	dir := testkit.Dir(t, testkit.Files{
		"inc.spin2": "PUB helper()\n  return\n\n\n",
		"top.spin2": "#include \"inc.spin2\"\nPUB main()\n  junk junk\n",
	})
	wantSingleError(t, dir, testkit.Run(dir, "-q", "top.spin2"), "top.spin2:3:error:Expected an instruction or variable")
}

// A backtick DEBUG display in an include keeps the include's text, and the
// image is that of the same lines in one file.
//
// Measured on pnut-ts 1.55.13: with -d, top.bin and flat.bin are the same
// 9270 bytes.
func TestABacktickDebugInAnIncludeEqualsTheFlatBuild(t *testing.T) {
	inc := "CON _clkfreq = 200_000_000\n\nPUB helper()\n  debug(`incdisplay)\n"
	body := "\nPUB main()\n  debug(`topdisplay)\n"
	requireFlatBuild(t, testkit.Files{
		"inc.spin2":  inc,
		"top.spin2":  "#include \"inc.spin2\"\n" + body,
		"flat.spin2": inc + body,
	}, "incdisplay", "topdisplay")
}

// An error two includes down is the innermost file's, at its own line.
//
// Measured on pnut-ts 1.55.13: "leaf.spin2:5:error:Expected an instruction or
// variable".
func TestANestedIncludeErrorNamesTheInnermostFile(t *testing.T) {
	dir := testkit.Dir(t, testkit.Files{
		"leaf.spin2": "PUB leaf()\n\n\n\n  junk junk\n",
		"mid.spin2":  "PUB middle()\n  return\n#include \"leaf.spin2\"\nPUB middle2()\n  return\n",
		"top.spin2":  "PUB main()\n  return\n#include \"mid.spin2\"\n",
	})
	wantSingleError(t, dir, testkit.Run(dir, "-q", "top.spin2"), "leaf.spin2:5:error:Expected an instruction or variable")
}

// The DEBUG text in the innermost of two includes is its own, and the image
// is that of the same lines in one file.
//
// Measured on pnut-ts 1.55.13: with -d, top.bin and flat.bin are the same
// 9287 bytes.
func TestNestedIncludeDebugEqualsTheFlatBuild(t *testing.T) {
	leaf := "CON _clkfreq = 200_000_000\n\nPUB leaf() | leafvar\n  debug(udec(leafvar))\n"
	mid := "\nPUB middle() | midvar\n  debug(udec(midvar))\n"
	top := "\nPUB main() | topvar\n  debug(udec(topvar))\n"
	requireFlatBuild(t, testkit.Files{
		"leaf.spin2": leaf,
		"mid.spin2":  "#include \"leaf.spin2\"\n" + mid,
		"top.spin2":  "#include \"mid.spin2\"\n" + top,
		"flat.spin2": leaf + mid + top,
	}, "leafvar", "midvar", "topvar")
}

// A brace comment left open at the end of an include is reported in the
// include, at the line after its last, not in the includer.
//
// Measured on pnut-ts 1.55.13: `inc.spin2:4:error:Expected "}"`.
func TestAnUnterminatedBraceAtTheEndOfAnIncludeIsReportedInTheInclude(t *testing.T) {
	dir := testkit.Dir(t, testkit.Files{
		"inc.spin2": "PUB helper()\n  return\n{ open\n",
		"top.spin2": "PUB main()\n  return\n#include \"inc.spin2\"\nPUB two()\n  return\n",
	})
	wantSingleError(t, dir, testkit.Run(dir, "-q", "top.spin2"), `inc.spin2:4:error:Expected "}"`)
}
