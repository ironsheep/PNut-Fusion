package cli_test

import (
	"strings"
	"testing"

	"github.com/ironsheep/PNut-Fusion/internal/testkit"
)

// One mistake, as each command line reports it: the pnuts one at the place of
// the mistake and in corrected words, and --openspin in OpenSpin's own text at
// OpenSpin's own place.
func TestP1ErrorOnEachCommandLine(t *testing.T) {
	for _, tc := range []struct {
		name, top       string
		pnuts, gcc      string
		openSpin        string
		openSpinFollows string
	}{
		{"an object that is not there", "PUB main\n  a.go\nOBJ\n  a : \"gone\"\n",
			"top.spin:4:error:Cannot find gone.spin\r\n    Column: 7\r\n    Line:   a : \"gone\"\r\n    Offending Item: \"gone\"\r\n",
			"top.spin:4:7: error: Cannot find gone.spin\r\n    Line:   a : \"gone\"\r\n    Offending Item: \"gone\"\r\n",
			"gone.spin : error : Can not find/open file.\n", ""},
		{"a comment that is never closed", "PUB main\n  return 1 { one\n\n",
			"top.spin:2:error:Expected \"}\"\r\n    Column: 12\r\n    Line:   return 1 { one\r\n    Offending Item: {\r\n",
			"top.spin:2:12: error: Expected \"}\"\r\n    Line:   return 1 { one\r\n    Offending Item: {\r\n",
			"top.spin(4:1) : error : Expected \"}\"\n", "Line:\nEnd Of File\nOffending Item: N/A\n"},
		{"a line that ends too soon", "CON\n  A = 5 +\n  B = 1\nPUB main\n",
			"top.spin:2:error:Expected a constant, unary operator, or \"(\"\r\n    Column: 10\r\n    Line:   A = 5 +\r\n    Offending Item: end of line\r\n",
			"top.spin:2:10: error: Expected a constant, unary operator, or \"(\"\r\n    Line:   A = 5 +\r\n    Offending Item: end of line\r\n",
			"top.spin(3:3) : error : Expected \",\" or end of line\n", "Line:\n  B = 1\nOffending Item: B\n"},
		{"a misspelt message", "PUB main\n  return 1 }\n",
			"top.spin:2:error:\"}\" must be preceded by \"{\" to form a comment\r\n    Column: 12\r\n    Line:   return 1 }\r\n    Offending Item: }\r\n",
			"top.spin:2:12: error: \"}\" must be preceded by \"{\" to form a comment\r\n    Line:   return 1 }\r\n    Offending Item: }\r\n",
			"top.spin(2:12) : error : \"}\" must be preceeded by \"{\" to form a comment\n", "Line:\n  return 1 }\nOffending Item: }\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := testkit.Dir(t, testkit.Files{"top.spin": tc.top})
			if r := testkit.Run(dir, "-q", "top.spin"); r.Code != 1 || r.Stderr != tc.pnuts {
				t.Errorf("pnuts: exit %d\n%q\nwant\n%q", r.Code, r.Stderr, tc.pnuts)
			}
			if r := testkit.Run(dir, "-q", "--diagnostics", "gcc", "top.spin"); r.Code != 1 || r.Stderr != tc.gcc {
				t.Errorf("--diagnostics gcc: exit %d\n%q\nwant\n%q", r.Code, r.Stderr, tc.gcc)
			}
			r := testkit.Run(dir, "--openspin", "-q", "top.spin")
			if r.Code != 1 || !strings.Contains(r.Stdout, tc.openSpin+tc.openSpinFollows) {
				t.Errorf("--openspin: exit %d\n%q\nwant it to hold\n%q", r.Code, r.Stdout, tc.openSpin+tc.openSpinFollows)
			}
		})
	}
}

// A P1 command line with two files is told so in words about Spin files.
func TestP1MoreThanOneFile(t *testing.T) {
	r := testkit.Run(testkit.Dir(t, testkit.Files{"a.spin": "PUB main\n", "b.spin": "PUB main\n"}), "-q", "a.spin", "b.spin")
	if want := "pnuts: ERROR- Cannot compile more than one file at a time; give one .spin file\r\n"; r.Code != 1 || r.Stderr != want {
		t.Errorf("exit %d, stderr %q, want %q", r.Code, r.Stderr, want)
	}
}
