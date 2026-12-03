package cli_test

import (
	"strings"
	"testing"

	"github.com/ironsheep/PNut-Fusion/internal/testkit"
)

// These cases follow PNut-TS's SHORT/pnut-ts.test.ts: the first message
// each of --debug and --verbose writes, as one whole CRLF-ended line. The
// source is an empty file, like the corpus's emptySpinFile.spin2.

func TestShortDebugMessage(t *testing.T) {
	dir := testkit.Dir(t, testkit.Files{"emptySpinFile.spin2": ""})
	r := testkit.Run(dir, "--debug", "emptySpinFile.spin2")
	if !hasLine(r.Stdout, "pnut-fusion: Compiling with DEBUG\r\n") {
		t.Errorf("stdout lacks the DEBUG line:\n%q", r.Stdout)
	}
}

func TestShortVerboseMessage(t *testing.T) {
	dir := testkit.Dir(t, testkit.Files{"emptySpinFile.spin2": ""})
	r := testkit.Run(dir, "--verbose", "emptySpinFile.spin2")
	if !hasLine(r.Stdout, "pnut-fusion: Verbose output is enabled\r\n") {
		t.Errorf("stdout lacks the verbose line:\n%q", r.Stdout)
	}
}

// hasLine reports whether out holds line as a whole line.
func hasLine(out, line string) bool {
	return strings.HasPrefix(out, line) || strings.Contains(out, "\n"+line)
}
