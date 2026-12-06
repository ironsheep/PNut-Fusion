package regress

import (
	"fmt"
	"strings"
)

// The diagnostic comparison below is stricter than CompareException. That
// rule judges a report against a golden and forgives the (mNNN) code, the
// directory part of a file name and surrounding space, because the goldens
// were written on other machines. Here the Go compiler and the reference
// compile the same files in the same run, so nothing needs forgiving: every
// line of stderr, code included, must be the line the reference printed.

const (
	// referenceProgram is the name pnut-ts prefixes its own lines with.
	referenceProgram = "pnut-ts"
	// ourProgram is the name PNut-Fusion prefixes its own lines with.
	ourProgram = "pnut-fusion"

	// dirToken stands for the directory a compile ran in, in both texts.
	dirToken = "<DIR>"
)

// diagnosticText is what a run reported on stderr, made comparable: the
// directory the run's files lived in is replaced by dirToken, and a line that
// starts with the reference's program name starts with ours instead. The
// program name differs on purpose and is the only text normalised beyond the
// directory; message text, (mNNN) codes, line numbers and line endings are
// left exactly as the compiler printed them.
func diagnosticText(stderr []byte, dir string, program string) string {
	text := strings.ReplaceAll(string(stderr), dir, dirToken)
	if program == referenceProgram {
		lines := strings.Split(text, "\n")
		for i, line := range lines {
			if rest, ok := strings.CutPrefix(line, referenceProgram+":"); ok {
				lines[i] = ourProgram + ":" + rest
			}
		}
		text = strings.Join(lines, "\n")
	}
	return text
}

// DiffDiagnostics compares the exit code and the stderr lines of the
// reference's run (in refDir) with those of the run under test (in gotDir).
// It returns each difference found, empty when the runs agree.
func DiffDiagnostics(ref, got Result, refDir, gotDir string) []string {
	var problems []string
	if ref.ExitCode != got.ExitCode {
		problems = append(problems, fmt.Sprintf("exit code %d, reference %d", got.ExitCode, ref.ExitCode))
	}
	refLines := strings.Split(diagnosticText(ref.Stderr, refDir, referenceProgram), "\n")
	gotLines := strings.Split(diagnosticText(got.Stderr, gotDir, ourProgram), "\n")
	for i := range max(len(refLines), len(gotLines)) {
		r, g := lineAt(refLines, i), lineAt(gotLines, i)
		if r != g {
			problems = append(problems, fmt.Sprintf("stderr line %d:\n    got:       %q\n    reference: %q", i+1, g, r))
		}
	}
	return problems
}
