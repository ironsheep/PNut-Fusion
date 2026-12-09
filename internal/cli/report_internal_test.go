package cli

import (
	"bytes"
	"testing"

	"github.com/ironsheep/PNut-Fusion/internal/diag"
)

// TestDiagnosticOnStderr checks how a diagnostic reaches stderr: a P2 one is
// its line, and a P1 syntax error is its first line and three indented facts,
// every line ending with CRLF, on stderr alone.
func TestDiagnosticOnStderr(t *testing.T) {
	for _, tc := range []struct {
		d    diag.Diagnostic
		want string
	}{
		{diag.Diagnostic{File: "a.spin2", Line: 3, Msg: "Divide by zero (m145)"}, "a.spin2:3:error:Divide by zero (m145)\r\n"},
		{diag.Diagnostic{File: "top.spin", Line: 12, Column: 13, Msg: `Expected "," or ")"`,
			Context: &diag.Context{Source: "x := foo(1 2", Item: "2"}},
			"top.spin:12:error:Expected \",\" or \")\"\r\n    Column: 13\r\n    Line: x := foo(1 2\r\n    Offending Item: 2\r\n"},
	} {
		var stdout, stderr bytes.Buffer
		(&reporter{stdout: &stdout, stderr: &stderr}).diagnostic(tc.d)
		if stderr.String() != tc.want || stdout.Len() != 0 {
			t.Errorf("stderr %q, stdout %q; want stderr %q", stderr.String(), stdout.String(), tc.want)
		}
	}
}
