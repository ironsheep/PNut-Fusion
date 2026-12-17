package cli

import (
	"bytes"
	"strings"
	"testing"
	"unicode"
)

// The limit line is PNut-Fusion's own text, so it keeps the rules of
// docs/internals/Message-Voicing.md: rule 1, sentence case, no period and no
// program name, which the reporter puts before it; rule 4, what failed, then
// one clause in the imperative saying what to do.
func TestTheLimitLineKeepsTheVoicingRules(t *testing.T) {
	for _, n := range []int{2, 25} {
		line := stoppedAfter(n)
		want := map[int]string{
			2:  "Stopped after 2 errors; use --max-errors 0 to report them all",
			25: "Stopped after 25 errors; use --max-errors 0 to report them all",
		}[n]
		if line != want {
			t.Errorf("limit %d: %q, want %q", n, line, want)
		}
		// Rule 1.
		if r := []rune(line)[0]; !unicode.IsUpper(r) {
			t.Errorf("%q does not begin with a capital", line)
		}
		if strings.HasSuffix(line, ".") {
			t.Errorf("%q ends with a period", line)
		}
		for _, name := range []string{DefaultProgram, "pnut-fusion", "pnut-ts"} {
			if strings.Contains(line, name+":") || strings.HasPrefix(line, name) {
				t.Errorf("%q carries the program name %s", line, name)
			}
		}
		// Rule 4.
		failed, fix, ok := strings.Cut(line, "; ")
		if !ok || strings.Contains(fix, "; ") {
			t.Fatalf("%q is not \"<what failed>; <what to do>\"", line)
		}
		if !strings.Contains(failed, "errors") {
			t.Errorf("the first clause %q does not say what stopped the compile", failed)
		}
		if !strings.HasPrefix(fix, "use --max-errors 0 ") {
			t.Errorf("the fix %q is not an imperative naming the option that reports every error", fix)
		}
	}
}

// The limit line goes to stderr, under the name the command was invoked as,
// with no ERROR- tag, ending as every line about the run ends.
func TestTheLimitLineIsANoticeOnStderr(t *testing.T) {
	var stdout, stderr bytes.Buffer
	r := &reporter{stdout: &stdout, stderr: &stderr, program: "pnut-fusion"}
	r.notice(stoppedAfter(3))
	if want := "pnut-fusion: Stopped after 3 errors; use --max-errors 0 to report them all\r\n"; stderr.String() != want || stdout.Len() != 0 {
		t.Errorf("stderr %q, stdout %q; want stderr %q", stderr.String(), stdout.String(), want)
	}
}
