package cli_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ironsheep/PNut-Fusion/internal/testkit"
)

// TestCompileError checks how a compile error ends the run. Measured on
// pnut-ts 1.55.12 with "pnut-ts t9.spin2" for the source below: the banner
// and the echo on stdout, then on stderr
//
//	t9.spin2:2:error:Symbol is already defined (m541)
//
// ending with CRLF, no Done or Aborted!, and exit 1.
func TestCompileError(t *testing.T) {
	dir := testkit.Dir(t, testkit.Files{"t9.spin2": "CON\n  A = B\n  A = 2\n  B = 1\n"})
	r := testkit.Run(dir, "t9.spin2")
	if r.Code != 1 || r.Stderr != "t9.spin2:2:error:Symbol is already defined (m541)\r\n" {
		t.Errorf("exit %d, stderr %q", r.Code, r.Stderr)
	}
	if !strings.HasSuffix(r.Stdout, "pnut-fusion: * pnut-fusion t9.spin2\r\n") {
		t.Errorf("stdout %q, want it to end with the echo", r.Stdout)
	}
}

// A lexer error is reported the same way, at the line being read.
func TestLexError(t *testing.T) {
	dir := testkit.Dir(t, testkit.Files{"sub/bad.spin2": "CON\n  X = 1\n  Y = \"abc\n"})
	r := testkit.Run(dir, "-q", "sub/bad.spin2")
	if r.Code != 1 || !strings.HasPrefix(r.Stderr, "sub/bad.spin2:3:error:") || strings.Count(r.Stderr, "\r\n") != 1 {
		t.Errorf("exit %d, stderr %q", r.Code, r.Stderr)
	}
}

// A FILE name written as a symbol that #pragma exportdef defined is refused
// as one -D defined is. Measured on pnut-ts 1.55.12 with "pnut-ts -q
// x.spin2" for the source below:
//
//	x.spin2:4:error:Invalid filename: "XYZ" is a preprocessor symbol (from
//	-D or #pragma exportdef); such symbols carry presence only and cannot be
//	used as a value here -- use a quoted filename
//
// (one line), and exit 1.
func TestFileNamedByExportdefSymbol(t *testing.T) {
	const want = `x.spin2:4:error:Invalid filename: "XYZ" is a preprocessor symbol (from -D or #pragma exportdef); ` +
		"such symbols carry presence only and cannot be used as a value here -- use a quoted filename\r\n"
	dir := testkit.Dir(t, testkit.Files{"x.spin2": "#pragma exportdef XYZ\nDAT\n  orgh\n  file XYZ\n"})
	r := testkit.Run(dir, "-q", "x.spin2")
	if r.Code != 1 || r.Stderr != want {
		t.Errorf("exit %d, stderr %q, want %q", r.Code, r.Stderr, want)
	}
	// The symbol defined by -D gives the same error. Written lower case it
	// is the same symbol, and the error names it upper case: measured with
	// "pnut-ts -q -D XYZ -- x.spin2", the error above, word for word.
	dir = testkit.Dir(t, testkit.Files{"x.spin2": "DAT\n  orgh\n\n  file xyz\n"})
	r = testkit.Run(dir, "-q", "-D", "XYZ", "--", "x.spin2")
	if r.Code != 1 || r.Stderr != want {
		t.Errorf("-D: exit %d, stderr %q, want %q", r.Code, r.Stderr, want)
	}
}

// Two included files of the same name in different folders are two files.
// pnut-ts 1.55.12 takes them as one: with a/x.spin2 holding "PUB fa()" and
// b/x.spin2 "PUB fb()", both included, "pnut-ts -q t.spin2" gives
// "t.spin2:1:error:Expected a unique method name", and compiles when the
// second is named b/y.spin2. Here both methods are compiled.
func TestSameNamedIncludesInTwoFolders(t *testing.T) {
	dir := testkit.Dir(t, testkit.Files{
		"a/x.spin2": "PUB fa()\n",
		"b/x.spin2": "PUB fb()\n",
		"t.spin2":   "#include \"a/x.spin2\"\n#include \"b/x.spin2\"\nPUB main()\n",
	})
	r := testkit.Run(dir, "-q", "-l", "t.spin2")
	if r.Code != 0 {
		t.Fatalf("exit %d\n%s", r.Code, output(r))
	}
	lst, err := os.ReadFile(filepath.Join(dir, "t.lst"))
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"NAME: FA", "NAME: FB", "NAME: MAIN"} {
		if !strings.Contains(string(lst), name) {
			t.Errorf("t.lst lacks %q", name)
		}
	}
}

// The constants of two included files of the same name in different folders
// are both in effect.
//
// Measured on pnut-ts 1.55.13: for "#include "a/x"" and "#include "b/x"" with
// CON FA = 1 and CON FB = 2, "pnut-ts -q -l top.spin2" lists FA as 00000001
// and FB as 00000002.
func TestSameNamedIncludesInTwoFoldersKeepTheirConstants(t *testing.T) {
	dir := testkit.Dir(t, testkit.Files{
		"top.spin2": "#include \"a/x\"\n#include \"b/x\"\nPUB main() : r\n  r := FA + FB\n",
		"a/x.spin2": "CON FA = 1\n",
		"b/x.spin2": "CON FB = 2\n",
	})
	r := testkit.Run(dir, "-q", "-l", "top.spin2")
	if r.Code != 0 {
		t.Fatalf("exit %d\n%s", r.Code, output(r))
	}
	lst, err := os.ReadFile(filepath.Join(dir, "top.lst"))
	if err != nil {
		t.Fatal(err)
	}
	for _, row := range []string{
		"TYPE: CON_INT           VALUE: 00000001          NAME: FA",
		"TYPE: CON_INT           VALUE: 00000002          NAME: FB",
	} {
		if !strings.Contains(string(lst), row) {
			t.Errorf("top.lst lacks %q", row)
		}
	}
}

// --regression resolver writes the resolver report before the source is
// compiled, so a build that then fails still leaves it. Measured on pnut-ts
// 1.55.12 with "-q --regression resolver" on this source: the .resolv
// written, and the error at line 2.
func TestResolverReportWritten(t *testing.T) {
	dir := testkit.Dir(t, testkit.Files{"dumpTables.spin2": "CON\n  X = \n"})
	r := testkit.Run(dir, "-q", "--regression", "resolver", "--", "dumpTables.spin2")
	if r.Code != 1 || !strings.HasSuffix(r.Stderr, `:error:Expected a constant, unary operator, or "("`+"\r\n") {
		t.Errorf("exit %d, stderr %q", r.Code, r.Stderr)
	}
	report, err := os.ReadFile(filepath.Join(dir, "dumpTables.resolv"))
	if err != nil || !strings.HasPrefix(string(report), "' Report for resolver testing\n") {
		t.Errorf("dumpTables.resolv: %v, %.40q", err, report)
	}
}
