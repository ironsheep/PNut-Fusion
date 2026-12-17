package cli_test

import (
	"strings"
	"testing"

	"github.com/ironsheep/PNut-Fusion/internal/testkit"
)

// P2 programs for the lexical, barrier and limit tests.
const (
	// lexicalCON has a lexical error in each of two statements, and a CON line
	// that fails: the lexical errors come first, in the order of the text, then
	// the CON error.
	lexicalCON = "CON\n  A = 5 /\n  B = 2\n\nPUB main() | t\n  t := B\n  t := %%5\n  t := 3\n  t := %%7\n"
	// lexicalBodies has a lexical error and a body error in turn.
	lexicalBodies = "PUB main() | t\n  t := %%5\n  t := 3 +\n  t := 99999999999\n  t := nosuch\n  t := 4\n"
)

// Two lexical errors and an error of the CON block: the lexical errors come
// first, in the order of the text, then the CON error, as the references report
// them one at a time.
func TestMaxErrorsReportsLexicalErrorsFirst(t *testing.T) {
	files := testkit.Files{"top.spin2": lexicalCON}
	steps := []rewrite{replaced("%%5", "5"), replaced("%%7", "7"), replaced("5 /", "5")}
	want := rewriteChain(t, files, steps, "-q")
	if n := strings.Count(want, ":error:"); n != 3 || !strings.Contains(want, ":7:error:") || strings.Index(want, ":2:error:") < strings.Index(want, ":9:error:") {
		t.Fatalf("the chain is not lexical lines 7 and 9, then the CON line 2:\n%s", want)
	}
	wantList(t, files, want, "-q")
	wantList(t, files, want, "-q", "-u")
}

// A statement with a lexical error is not reported again, and the statements
// after it compile: the lexical errors of the whole text come first, then those
// of the bodies, which a default run finds one at a time once each is passed
// over.
func TestMaxErrorsLexicalErrorsComeBeforeBodyErrors(t *testing.T) {
	files := testkit.Files{"top.spin2": lexicalBodies}
	steps := []rewrite{stmt("t := %%5"), stmt("t := 99999999999"), stmt("t := 3 +"), stmt("t := nosuch")}
	want := rewriteChain(t, files, steps, "-q")
	if n := strings.Count(want, ":error:"); n != 4 || !strings.Contains(want, ":2:error:Invalid") || strings.Index(want, ":3:error:") < strings.Index(want, ":4:error:") {
		t.Fatalf("the chain is not lexical lines 2 and 4, then body lines 3 and 5:\n%s", want)
	}
	wantList(t, files, want, "-q")
}

// A limit is not reported once the compile holds an error: a lexical error, or
// a body error, and a program too large for the hub give the error alone. A
// limit alone is the first error, and is reported.
func TestMaxErrorsDoesNotReportAHubLimitAfterAnError(t *testing.T) {
	const big = "\nDAT\n  byte 0[600000]\n"
	for name, src := range map[string]string{
		"body":    "PUB main() | t\n  t := 2 +\n  t := 3" + big,
		"lexical": "PUB main() | t\n  t := %%5\n  t := 3" + big,
	} {
		files := testkit.Files{"top.spin2": src}
		one := testkit.Run(testkit.Dir(t, files), "-q", "top.spin2")
		if one.Code != 1 || strings.Count(one.Stderr, ":error:") != 1 || strings.Contains(one.Stderr, "hub") {
			t.Fatalf("%s: a default run: exit %d, stderr %q; want the one error", name, one.Code, one.Stderr)
		}
		wantList(t, files, one.Stderr, "-q")
		wantList(t, files, one.Stderr, "-q", "-u")
	}
	alone := testkit.Files{"top.spin2": "PUB main() | t\n  t := 3" + big}
	one := testkit.Run(testkit.Dir(t, alone), "-q", "top.spin2")
	if one.Code != 1 || !strings.Contains(one.Stderr, "exceeds 512KB hub RAM") {
		t.Fatalf("a default run: exit %d, stderr %q; want the hub's limit", one.Code, one.Stderr)
	}
	wantList(t, alone, one.Stderr, "-q")
}

// The variable space of the program is a limit too: with a lexical error ahead
// of it, only the lexical error is reported; without one, the limit is.
func TestMaxErrorsDoesNotReportTheVariableSpaceAfterAnError(t *testing.T) {
	const vars = "VAR\n  long v[$100000]\n\n"
	alone := testkit.Files{"top.spin2": vars + "PUB main() | t\n  t := 3\n"}
	one := testkit.Run(testkit.Dir(t, alone), "-q", "top.spin2")
	if one.Code != 1 || !strings.Contains(one.Stderr, "variable space") {
		t.Fatalf("a default run: exit %d, stderr %q; want the variable space's limit", one.Code, one.Stderr)
	}
	wantList(t, alone, one.Stderr, "-q")

	lexical := testkit.Files{"top.spin2": vars + "PUB main() | t\n  t := %%5\n"}
	first := testkit.Run(testkit.Dir(t, lexical), "-q", "top.spin2")
	if first.Code != 1 || !strings.Contains(first.Stderr, "Invalid double-binary number") {
		t.Fatalf("a default run: exit %d, stderr %q; want the lexical error", first.Code, first.Stderr)
	}
	wantList(t, lexical, first.Stderr, "-q")
}

// The variable space the instances of an object's children take is checked
// when the object is linked, after its methods: a body error found before it is
// the only one reported, and the limit alone is reported when nothing else is.
func TestMaxErrorsDoesNotReportTheVariableSpaceOfChildrenAfterABodyError(t *testing.T) {
	kid := "VAR\n  long v[$30000]\n\nPUB go()\n"
	top := "OBJ\n  a : \"kid\"\n  b : \"kid\"\n\nPUB main() | t\n  a.go()\n  b.go()\n"
	alone := testkit.Files{"top.spin2": top, "kid.spin2": kid}
	one := testkit.Run(testkit.Dir(t, alone), "-q", "top.spin2")
	if one.Code != 1 || !strings.Contains(one.Stderr, "variable space") {
		t.Fatalf("a default run: exit %d, stderr %q; want the variable space's limit", one.Code, one.Stderr)
	}
	wantList(t, alone, one.Stderr, "-q")

	failing := testkit.Files{"top.spin2": top + "  t := 2 +\n", "kid.spin2": kid}
	first := testkit.Run(testkit.Dir(t, failing), "-q", "top.spin2")
	if first.Code != 1 || strings.Contains(first.Stderr, "variable space") || strings.Count(first.Stderr, ":error:") != 1 {
		t.Fatalf("a default run: exit %d, stderr %q; want the body's error", first.Code, first.Stderr)
	}
	wantList(t, failing, first.Stderr, "-q")
}

// A preprocessor warning is reported as it is without the option, and a body
// error follows it.
func TestMaxErrorsKeepsAPreprocessorWarning(t *testing.T) {
	src := "#warn careful\nPUB main() | t\n  t := 1 +\n  t := 2 +\n"
	files := testkit.Files{"top.spin2": src}
	one := testkit.Run(testkit.Dir(t, files), "-q", "top.spin2")
	warning, _, ok := strings.Cut(one.Stderr, "\n")
	if one.Code != 1 || !ok || !strings.Contains(warning, ":warning:careful") {
		t.Fatalf("a default run: exit %d, stderr %q; want the warning, then an error", one.Code, one.Stderr)
	}
	// Each default run of the chain reports the warning, and its one error.
	chain := rewriteChain(t, files, []rewrite{stmt("t := 1 +"), stmt("t := 2 +")}, "-q")
	if strings.Count(chain, warning+"\n") != 2 {
		t.Fatalf("the chain does not report the warning in each run:\n%q", chain)
	}
	wantList(t, files, warning+"\n"+strings.ReplaceAll(chain, warning+"\n", ""), "-q")
}

// An include that fails ends the compile: the error of the preprocessor alone
// is reported, not the errors of the body after it.
func TestMaxErrorsEndsAtAFailedInclude(t *testing.T) {
	files := testkit.Files{"top.spin2": "#include \"missing.spin2\"\nPUB main() | t\n  t := 1 +\n  t := %%5\n"}
	one := testkit.Run(testkit.Dir(t, files), "-q", "top.spin2")
	if one.Code != 1 || strings.Count(one.Stderr, ":error:") != 1 || !strings.Contains(one.Stderr, "not found in #include") {
		t.Fatalf("a default run: exit %d, stderr %q; want the include's error", one.Code, one.Stderr)
	}
	wantList(t, files, one.Stderr, "-q")
}

// A brace that is never closed ends the compile: its error alone is reported,
// before any other, as a default run reports it.
func TestMaxErrorsEndsAtAnUnclosedBrace(t *testing.T) {
	files := testkit.Files{"top.spin2": "PUB main() | t\n  t := 1 +\n  t := %%5\n  { never closed\n  t := 3\n"}
	one := testkit.Run(testkit.Dir(t, files), "-q", "top.spin2")
	if one.Code != 1 || !strings.Contains(one.Stderr, `Expected "}"`) || strings.Count(one.Stderr, ":error:") != 1 {
		t.Fatalf("a default run: exit %d, stderr %q; want the brace's error", one.Code, one.Stderr)
	}
	wantList(t, files, one.Stderr, "-q")
}

// A string that is never closed is the last lexical error: the errors before it
// are reported, in the order of the text, and none after it.
func TestMaxErrorsEndsAtAnUnclosedString(t *testing.T) {
	files := testkit.Files{"top.spin2": "PUB main() | t\n  t := %%5\n  t := \"abc\n  t := 3 +\n  t := nosuch\n"}
	want := rewriteChain(t, testkit.Files{"top.spin2": files["top.spin2"]},
		[]rewrite{replaced("%%5", "5"), replaced("t := \"abc", "t := 1"), stmt("t := 3 +"), stmt("t := nosuch")}, "-q")
	lines := strings.SplitAfter(want, "\n")
	if len(lines) != 5 || !strings.Contains(lines[1], "terminating quote") {
		t.Fatalf("the chain is not the lexical error, the string's, then two body errors:\n%s", want)
	}
	wantList(t, files, lines[0]+lines[1], "-q")
}

// The error of a child whose file fails to lex does not stop the siblings after
// it: each is a failed object, and each reports its own errors.
func TestMaxErrorsReportsTheLexicalErrorsOfEveryObject(t *testing.T) {
	top := "OBJ\n  a : \"a\"\n  b : \"b\"\n\nPUB main()\n  a.go()\n  b.go()\n"
	files := testkit.Files{
		"top.spin2": top,
		"a.spin2":   "PUB go() | x\n  x := %%5\n  x := 1 +\n",
		"b.spin2":   "PUB go() | x\n  x := 99999999999\n",
	}
	r := testkit.Run(testkit.Dir(t, files), "-q", "--max-errors", "0", "top.spin2")
	lines := strings.SplitAfter(r.Stderr, "\n")
	if r.Code != 1 || len(lines) != 4 || !strings.Contains(lines[0], "a.spin2:2:error:Invalid double-binary") ||
		!strings.Contains(lines[1], "a.spin2:3:error:") || !strings.Contains(lines[2], "b.spin2:2:error:Constant exceeds 32 bits") {
		t.Errorf("exit %d, stderr %q; want a's two errors, then b's", r.Code, r.Stderr)
	}
}
