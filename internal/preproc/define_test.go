package preproc_test

import (
	"errors"
	"strconv"
	"strings"
	"testing"

	"github.com/ironsheep/PNut-Fusion/internal/preproc"
	"github.com/ironsheep/PNut-Fusion/internal/testkit"
)

// The expected output of these tests is what pnut-ts 1.55.13 wrote for the same
// text with "--regression preproc": the lines of the .pre report, and what it
// said on stderr.

// A #define of a symbol that exists takes the new value from its line on. A
// different value is a warning that names both; the same value, a bare define
// meaning 1 among them, is silent.
func TestRedefinitionUsesTheNewValueFromItsLine(t *testing.T) {
	t.Run("a different value", func(t *testing.T) {
		o := runText(t, "#define X 1\na = X\n#define X 2\nb = X\n#define X 2\nc = X\n")
		wantLines(t, "report", body(t, o.Doc), []string{
			"[000] 1: ' #define X 1",
			"[001] 2: ' a = X",
			"[002] 2: a = 1",
			"[003] 3: ' #define X 2",
			"[004] 4: ' b = X",
			"[005] 4: b = 2",
			"[006] 5: ' #define X 2",
			"[007] 6: ' c = X",
			"[008] 6: c = 2",
			"[009] 7: ",
		})
		wantLines(t, "diagnostics", diagnostics(o.Result), []string{
			"t.spin2:3:warning:#define [X] redefined: [1] replaced by [2]",
		})
		if o.Err != nil {
			t.Errorf("a warning failed the run: %v", o.Err)
		}
	})
	t.Run("the same value, and a bare define that is 1", func(t *testing.T) {
		o := runText(t, "#define X 1\n#define X\n#define Y 1\n#define Y 1\n")
		wantLines(t, "diagnostics", diagnostics(o.Result), nil)
	})
	t.Run("a symbol from -D takes the file's value, silently", func(t *testing.T) {
		o := runText(t, "#define SYM 9\ns = SYM\n", defines("SYM"))
		wantLines(t, "report", body(t, o.Doc), []string{
			"[000] 1: ' #define SYM 9",
			"[001] 2: ' s = SYM",
			"[002] 2: s = 9",
			"[003] 3: ",
		})
		wantLines(t, "diagnostics", diagnostics(o.Result), nil)
	})
	t.Run("a predefined symbol keeps its value", func(t *testing.T) {
		o := runText(t, "#define __FILE__ 3\n__FILE__\n")
		wantLines(t, "report", body(t, o.Doc), []string{
			"[000] 1: ' #define __FILE__ 3",
			"[001] 2: ' __FILE__",
			"[002] 2: t.spin2",
			"[003] 3: ",
		})
		wantLines(t, "diagnostics", diagnostics(o.Result), []string{
			"t.spin2:1:warning:#define [__FILE__] redefines a built-in symbol; built-in kept",
		})
	})
	t.Run("where nothing is emitted, nothing changes", func(t *testing.T) {
		o := runText(t, "#define X 1\n#ifdef NOPE\n#define X 2\n#endif\nX\n")
		wantLines(t, "diagnostics", diagnostics(o.Result), nil)
		if got := body(t, o.Doc); got[len(got)-2] != "[004] 5: 1" {
			t.Errorf("X became %q, want 1", got[len(got)-2])
		}
	})
}

// Every predefined symbol is defined at the top file's first line, with
// __VERSION__ when the compile reports a version and __DEBUG__ under DEBUG,
// and -U removes none of them. The record of the file's tests says so too.
func TestBuiltinsAreDefinedAtTheFirstLine(t *testing.T) {
	names := []string{"__propeller__", "__P2__", "__propeller2__", "__PNUT_TS__", "__PNUT_FUSION__",
		"__DATE__", "__FILE__", "__TIME__", "__VERSION__", "__DEBUG__"}
	var text strings.Builder
	for i, name := range names {
		text.WriteString("#ifdef " + name + "\nyes" + strconv.Itoa(i) + "\n#endif\n")
	}
	debug := func(e *preproc.Env) { e.Debug = true }
	o := runText(t, text.String(), debug, undefines(names...), record)
	report := strings.Join(body(t, o.Doc), "\n")
	for i, name := range names {
		if !strings.Contains(report, ": yes"+strconv.Itoa(i)+"\n") {
			t.Errorf("%s is not defined at the first line", name)
		}
	}
	tests := o.Doc.Activity.Tests
	if len(tests) != len(names) {
		t.Fatalf("%d tests recorded, want %d: %v", len(tests), len(names), tests)
	}
	for i, test := range tests {
		if test.Name != strings.ToUpper(names[i]) || !test.Defined {
			t.Errorf("test %d = %+v, want %s defined", i, test, names[i])
		}
	}
}

// An #include is text in its includer: the includer's defines are seen inside
// it, and what it defines is seen after it.
func TestIncludeSharesTheDefinesBothWays(t *testing.T) {
	t.Run("a define after an include", func(t *testing.T) {
		o := run(t, testkit.Files{
			"top.spin2": "#define A 1\n#include \"inc\"\n#define B 2\nx = A B C\n",
			"inc.spin2": "y = A B C\n#define C 3\n",
		}, "top.spin2")
		wantLines(t, "report", body(t, o.Doc), []string{
			"[000] 1: ' #define A 1",
			"[001] 2: ' #include \"inc\"",
			"[002] 1: ' y = A B C",
			"[003] 1: y = 1 B C",
			"[004] 2: ' #define C 3",
			"[005] 3: ",
			"[006] 3: ' #define B 2",
			"[007] 4: ' x = A B C",
			"[008] 4: x = 1 2 3",
			"[009] 5: ",
		})
		wantLines(t, "diagnostics", diagnostics(o.Result), nil)
	})
	t.Run("an #undef in an include removes the symbol after it", func(t *testing.T) {
		o := run(t, testkit.Files{
			"top.spin2": "#define A 1\n#include \"u\"\nx = A\n",
			"u.spin2":   "#undef A\n",
		}, "top.spin2")
		wantLines(t, "report", body(t, o.Doc), []string{
			"[000] 1: ' #define A 1",
			"[001] 2: ' #include \"u\"",
			"[002] 1: ' #undef A",
			"[003] 2: ",
			"[004] 3: x = A",
			"[005] 4: ",
		})
	})
	t.Run("a conditional of an include is its own", func(t *testing.T) {
		o := run(t, testkit.Files{
			"top.spin2": "#ifdef NOPE\n#include \"inc\"\n#endif\nPUB main()\n",
			"inc.spin2": "#endif\n",
		}, "top.spin2")
		if o.Err != nil {
			t.Errorf("an include in a side that does not emit was read: %v %v", o.Err, diagnostics(o.Result))
		}
		o = run(t, testkit.Files{
			"top.spin2": "#ifdef __P2__\n#include \"inc\"\nPUB main()\n",
			"inc.spin2": "#endif\n",
		}, "top.spin2")
		wantLines(t, "diagnostics", diagnostics(o.Result), []string{
			"inc.spin2:1:error:Must be preceeded by #IFDEF or #IFNDEF",
			"top.spin2:4:error:Expected #ENDIF",
		})
	})
	t.Run("the date, the time and the version are the top file's", func(t *testing.T) {
		o := run(t, testkit.Files{
			"top.spin2": "__DATE__ __TIME__ __VERSION__\n#include \"inc\"\n",
			"inc.spin2": "__DATE__ __TIME__ __VERSION__\n",
		}, "top.spin2")
		// The second line of each report is the substituted one.
		text := func(line string) string { _, v, _ := strings.Cut(line, ": "); return v }
		top, inc := text(body(t, o.Doc)[1]), text(body(t, o.Docs[0])[1])
		if top != inc || !strings.HasSuffix(top, " 1.2.3") {
			t.Errorf("the top file reads %q and its include %q", top, inc)
		}
	})
}

// An #error ends the whole run, wherever it is; any other error in an included
// file ends only that file, and the includer is read to its end.
func TestErrorDirectiveInAnIncludeEndsTheRun(t *testing.T) {
	o := run(t, testkit.Files{
		"top.spin2": "#include \"e\"\n#endif\n",
		"e.spin2":   "#error stop\n",
	}, "top.spin2")
	wantLines(t, "diagnostics", diagnostics(o.Result), []string{"e.spin2:1:error:stop"})
	if o.Err == nil || o.Err.Error() != "Preprocessing stopped by #error in [e.spin2]" {
		t.Errorf("Err = %v", o.Err)
	}
	if e, ok := errors.AsType[*preproc.Error](o.Err); !ok || !e.Stopped {
		t.Errorf("Err = %#v, want one that says an #error stopped the run", o.Err)
	}
}

// An #error ends the pass where it stands, so a second one is never read.
//
// Measured on pnut-ts 1.55.13: "pnut-ts -q top.spin2" for two #error lines
// prints only "top.spin2:2:error:first" (the file's name differs here), and
// exits 1.
func TestOnlyTheFirstOfTwoErrorDirectivesIsReported(t *testing.T) {
	o := runText(t, "CON X = 1\n#error first\nCON Y = 2\n#error second\nPUB main()\n")
	wantLines(t, "diagnostics", diagnostics(o.Result), []string{"t.spin2:2:error:first"})
	if e, ok := errors.AsType[*preproc.Error](o.Err); !ok || !e.Stopped {
		t.Errorf("Err = %#v, want one that says an #error stopped the run", o.Err)
	}
}

// A comment is not code: a doc comment or a comment closed on the line is
// passed on as written wherever it stands, and no define reaches into one.
func TestCommentsAreLeftAsWritten(t *testing.T) {
	checkBodies(t, []bodyCase{
		{"a doc comment before code on one line, and a comment after the first column", "1 {{d}}+2+4\nx {c} y\n  a {{ doc\n more }} b\n", []string{
			"[000] 1: 1 {{d}}+2+4",
			"[001] 2: x {c} y",
			"[002] 3:   a {{ doc",
			"[003] 4:  more }} b",
			"[004] 5: ",
		}},
		{"a name in a comment is not replaced", "#define ONE 5\nx = ONE { ONE } ONE ' ONE\n", []string{
			"[000] 1: ' #define ONE 5",
			"[001] 2: ' x = ONE { ONE } ONE ' ONE",
			"[002] 2: x = 5 { ONE } 5 ' ONE",
			"[003] 3: ",
		}},
	})
}
