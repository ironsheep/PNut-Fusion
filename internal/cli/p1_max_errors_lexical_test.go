package cli_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ironsheep/PNut-Fusion/internal/testkit"
)

// P1 programs for the lexical, barrier and limit tests, whose errors stay off
// line 1.
const (
	// p1LexicalCON has a lexical error in each of two statements, and a CON line
	// that fails: the lexical errors come first, in the order of the text.
	p1LexicalCON = "CON\n  A = 5 /\n  B = 2\n\nPUB main | t\n  t := B\n  t := %%5\n  t := 3\n  t := %%7\n"
	// p1LexicalBodies has a lexical error and a body error in turn.
	p1LexicalBodies = "PUB main | t\n  t := %%5\n  t := 3 +\n  t := 99999999999\n  t := nosuch\n  t := 4\n"
)

// Two lexical errors and an error of the CON block: the lexical errors come
// first, in the order of the text, then the CON error.
func TestP1MaxErrorsReportsLexicalErrorsFirst(t *testing.T) {
	files := testkit.Files{"top.spin": p1LexicalCON}
	want := p1RewriteChain(t, files, []rewrite{replaced("%%5", "5"), replaced("%%7", "7"), replaced("5 /", "5")}, "-q")
	// OpenSpin reports the CON line's error at the line after it.
	if n := strings.Count(want, "error"); n != 3 || !strings.Contains(want, ":7:error") || strings.Index(want, ":3:error") < strings.Index(want, ":9:error") {
		t.Fatalf("the chain is not lexical lines 7 and 9, then the CON error at line 3:\n%s", want)
	}
	p1WantList(t, files, want, "-q")
	p1WantList(t, files, want, "-q", "-u")
}

// A statement with a lexical error is not reported again, and the statements
// after it compile: the lexical errors of the whole text come first, then those
// of the bodies.
func TestP1MaxErrorsLexicalErrorsComeBeforeBodyErrors(t *testing.T) {
	files := testkit.Files{"top.spin": p1LexicalBodies}
	steps := []rewrite{stmt("t := %%5"), stmt("t := 99999999999"), stmt("t := 3 +"), stmt("t := nosuch")}
	want := p1RewriteChain(t, files, steps, "-q")
	if n := strings.Count(want, "error"); n != 4 || strings.Index(want, ":3:") < strings.Index(want, ":4:") {
		t.Fatalf("the chain is not lexical lines 2 and 4, then body lines 3 and 5:\n%s", want)
	}
	p1WantList(t, files, want, "-q")
}

// A limit is not reported once the compile holds an error: the program too large
// for the runtime memory, with a lexical error or a body error, gives that error
// alone. A limit alone is the first error, and is reported.
func TestP1MaxErrorsDoesNotReportALimitAfterAnError(t *testing.T) {
	const big = "\nDAT\n  byte 0[131000]\n"
	for name, src := range map[string]string{
		"body":    "PUB main | t\n  t := 2 +\n  t := 3" + big,
		"lexical": "PUB main | t\n  t := %%5\n  t := 3" + big,
	} {
		files := testkit.Files{"top.spin": src}
		one := testkit.Run(testkit.Dir(t, files), "-q", "top.spin")
		if one.Code != 1 || strings.Count(one.Stderr, "error") != 1 || strings.Contains(one.Stderr, "runtime memory") {
			t.Fatalf("%s: a default run: exit %d, stderr %q; want the one error", name, one.Code, one.Stderr)
		}
		p1WantList(t, files, one.Stderr, "-q")
		p1WantList(t, files, one.Stderr, "-q", "-u")
	}
	alone := testkit.Files{"top.spin": "PUB main | t\n  t := 3" + big}
	one := testkit.Run(testkit.Dir(t, alone), "-q", "top.spin")
	if one.Code != 1 || !strings.Contains(one.Stderr, "runtime memory limit") {
		t.Fatalf("a default run: exit %d, stderr %q; want the runtime memory's limit", one.Code, one.Stderr)
	}
	p1WantList(t, alone, one.Stderr, "-q")
}

// The strings of a method are a limit: with an error held already, a method
// that holds too many is not reported for it.
func TestP1MaxErrorsDoesNotReportTheStringLimitAfterAnError(t *testing.T) {
	var many strings.Builder
	for range 300 {
		many.WriteString("  t := string(\"x\")\n")
	}
	body := many.String()
	alone := testkit.Files{"top.spin": "PUB main | t\n" + body}
	one := testkit.Run(testkit.Dir(t, alone), "-q", "top.spin")
	if one.Code != 1 || !strings.Contains(one.Stderr, "Too many string constants") {
		t.Fatalf("a default run: exit %d, stderr %q; want the string limit", one.Code, one.Stderr)
	}
	p1WantList(t, alone, one.Stderr, "-q")

	failing := testkit.Files{"top.spin": "PUB main | t\n  t := %%5\n" + body}
	first := testkit.Run(testkit.Dir(t, failing), "-q", "top.spin")
	if first.Code != 1 || strings.Contains(first.Stderr, "string constants") {
		t.Fatalf("a default run: exit %d, stderr %q; want the lexical error", first.Code, first.Stderr)
	}
	p1WantList(t, failing, first.Stderr, "-q")
}

// An #include of a file that includes itself fails the preprocessor, which ends
// the compile: its error alone is reported, though a sibling object and the
// top have errors of their own.
func TestP1MaxErrorsEndsAtAFailedInclude(t *testing.T) {
	files := testkit.Files{
		"top.spin":  "OBJ\n  k : \"kid\"\n  l : \"kid2\"\n\nPUB main | t\n  t := 1 +\n",
		"kid.spin":  "#include \"inc.spin\"\nPUB go | t\n  t := 2 +\n",
		"inc.spin":  "#include \"inc.spin\"\n",
		"kid2.spin": "PUB go2 | t\n  t := 3 +\n",
	}
	one := testkit.Run(testkit.Dir(t, files), "-q", "top.spin")
	if one.Code != 1 || strings.Count(one.Stderr, "error") != 1 || !strings.Contains(one.Stderr, "inc.spin:1:error:File [inc.spin] includes itself; ") {
		t.Fatalf("a default run: exit %d, stderr %q; want the include's error", one.Code, one.Stderr)
	}
	p1WantList(t, files, one.Stderr, "-q")
}

// An error the preprocessor reports fails a P1 compile and writes no image, as
// on P2: every one in the file is told, at each limit, and no error of the
// text they leave. Under --openspin it is a message, and the compile goes on.
func TestP1PreprocessorErrorsFailTheCompile(t *testing.T) {
	const use = "\nPUB main\n  return LED\n"
	for _, tc := range []struct{ name, directives, want string }{
		{"missing includes", "#include \"pins\"\n#include \"more\"", "top.spin:1: error: Unable to open file pins\r\ntop.spin:2: error: Unable to open file more\r\n"},
		{"an include without quotes", "#include pins", "top.spin:1: error: no string found for include\r\n"},
		{"an #endif alone", "#endif", "top.spin:1: error: #endif without matching #if\r\n"},
		{"an #else alone", "#else", "top.spin:1: error: #else without matching #if\r\n"},
		{"an #if never closed", "#ifdef Q\n#else", "top.spin:5: error: Unterminated #if starting at line 1\r\n"},
		{"an #error after another", "#endif\n#error stop\n#endif", "top.spin:1: error: #endif without matching #if\r\ntop.spin:2: error: #error:  stop\r\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			files := testkit.Files{"top.spin": tc.directives + use}
			for _, args := range [][]string{{"-q"}, {"-q", "--max-errors", "0"}, {"-q", "-u"}} {
				dir := testkit.Dir(t, files)
				r := testkit.Run(dir, append(args, "top.spin")...)
				if r.Code != 1 || r.Stderr != tc.want {
					t.Errorf("%q: exit %d, stderr %q; want 1 and %q", args, r.Code, r.Stderr, tc.want)
				}
				if _, err := os.Stat(filepath.Join(dir, "top.binary")); err == nil {
					t.Errorf("%q wrote an image", args)
				}
			}
		})
	}
	dir := testkit.Dir(t, testkit.Files{"top.spin": "#include \"pins\"\nPUB main\n  repeat\n"})
	if r := testkit.Run(dir, "--openspin", "-q", "top.spin"); r.Code != 0 || r.Stderr != "top.spin:1: error: Unable to open file pins\n" {
		t.Errorf("--openspin: exit %d, stderr %q; want 0 and the message", r.Code, r.Stderr)
	}
	if _, err := os.Stat(filepath.Join(dir, "top.binary")); err != nil {
		t.Errorf("--openspin wrote no image: %v", err)
	}
}

// A live #error in an object ends the compile: the objects before it have
// reported their errors, as they are found, and nothing after it is.
func TestP1MaxErrorsEndsAtAnErrorDirective(t *testing.T) {
	files := testkit.Files{
		"top.spin": "OBJ\n  k : \"kid\"\n\nPUB main | t\n  t := %%5\n  t := 1 +\n",
		"kid.spin": "PUB go | t\n#error stop here\n  t := 2 +\n",
	}
	r := testkit.Run(testkit.Dir(t, files), "-q", "--max-errors", "0", "top.spin")
	if r.Code != 1 || !strings.Contains(r.Stderr, "kid.spin:2: error: #error:  stop here") || !strings.Contains(r.Stderr, "Invalid double-binary number") ||
		strings.Contains(r.Stderr, "Expected an expression term") {
		t.Errorf("exit %d, stderr %q; want the directive's message and the top's lexical error only", r.Code, r.Stderr)
	}
}

// A brace that is never closed ends the lexing: the lexical errors before it
// are reported in the order of the text, then its error, and nothing after.
func TestP1MaxErrorsEndsAtAnUnclosedBrace(t *testing.T) {
	files := testkit.Files{"top.spin": "PUB main | t\n  t := 1 +\n  t := %%5\n  { never closed\n  t := 3\n"}
	want := p1RewriteChain(t, files, []rewrite{replaced("%%5", "5"), replaced("{ never closed", "' closed"), stmt("t := 1 +")}, "-q")
	if n := strings.Count(want, "error"); n != 3 || !strings.Contains(want, "Expected \"}\"") {
		t.Fatalf("the chain is not the lexical error, the brace's, then the body's:\n%s", want)
	}
	one := testkit.Run(testkit.Dir(t, files), "-q", "--max-errors", "0", "top.spin")
	if one.Code != 1 || strings.Count(one.Stderr, "error") != 2 || strings.Contains(one.Stderr, "Expected an expression term") ||
		strings.Index(one.Stderr, "Invalid double-binary") > strings.Index(one.Stderr, "Expected \"}\"") {
		t.Errorf("exit %d, stderr %q; want the lexical error, then the brace's", one.Code, one.Stderr)
	}
}

// The preprocessor's messages are as they are without the option: the parent's
// warning once, the child's once, under --max-errors and under -u, with a build
// that succeeds and with one that does not.
func TestP1MaxErrorsKeepsThePreprocessorMessages(t *testing.T) {
	top := "' top\n#define BAR 1\n#define BAR 2\nOBJ\n  k : \"kid\"\n\nPUB main | t\n  k.go\n  t := 1\n"
	kid := "' kid\n#define FOO 1\n#define FOO 2\nCON\n  HAVE = 1\n\nPUB go\n"
	for name, files := range map[string]testkit.Files{
		"good": {"top.spin": top, "kid.spin": kid},
		"bad":  {"top.spin": top + "  t := 2 +\n", "kid.spin": kid},
	} {
		base := testkit.Run(testkit.Dir(t, files), "-q", "top.spin")
		if strings.Count(base.Stderr, "top.spin:3: warning") != 1 || strings.Count(base.Stderr, "kid.spin:3: warning") != 1 {
			t.Fatalf("%s: a default run: exit %d, stderr %q; want each warning once", name, base.Code, base.Stderr)
		}
		warnings := func(stderr string) string {
			var out strings.Builder
			for _, line := range strings.SplitAfter(stderr, "\n") {
				if strings.Contains(line, ": warning:") {
					out.WriteString(line)
				}
			}
			return out.String()
		}
		for _, args := range [][]string{{"--max-errors", "0"}, {"-u"}, {"-u", "--max-errors", "0"}, {"--max-errors", "2"}} {
			r := testkit.Run(testkit.Dir(t, files), append([]string{"-q"}, append(args, "top.spin")...)...)
			if r.Code != base.Code || warnings(r.Stderr) != warnings(base.Stderr) {
				t.Errorf("%s %v: exit %d, warnings %q; want exit %d and %q", name, args, r.Code, warnings(r.Stderr), base.Code, warnings(base.Stderr))
			}
		}
	}
}
