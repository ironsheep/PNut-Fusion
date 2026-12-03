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
