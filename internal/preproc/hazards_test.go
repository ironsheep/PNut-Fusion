package preproc_test

import (
	"strings"
	"testing"
	"time"

	"github.com/ironsheep/PNut-Fusion/internal/preproc"
	"github.com/ironsheep/PNut-Fusion/internal/source"
	"github.com/ironsheep/PNut-Fusion/internal/testkit"
	"github.com/ironsheep/PNut-Fusion/internal/trace"
)

// The expected output of these tests is what pnut-ts wrote for the same text
// (1.55.12, and 1.55.13 where the behaviour changed in it), read from the
// report it writes with --regression preproc (each line "[index] number:
// text"), so they say what the preprocessor does and not what it is thought
// to do.

// bodyCase is a text and the preprocessor report lines it gives.
type bodyCase struct {
	name string
	text string
	want []string
}

func checkBodies(t *testing.T, cases []bodyCase) {
	t.Helper()
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			o := runText(t, tc.text)
			if o.Err != nil {
				t.Fatalf("failed: %v\n%s", o.Err, strings.Join(diagnostics(o.Result), "\n"))
			}
			wantLines(t, "report", body(t, o.Doc), tc.want)
			wantLines(t, "diagnostics", diagnostics(o.Result), nil)
		})
	}
}

// 1: substitution replaces a whole word, in any case, in one pass: a symbol
// is looked up by the whole name, so part of a longer name is never replaced.
func TestSubstitutionIsWholeWordAnyCaseSinglePass(t *testing.T) {
	checkBodies(t, []bodyCase{
		{"part of a longer name is left alone", "#define ONE 5\nNONE_X\nONEONE = ONE\none_lc\n", []string{
			"[000] 1: ' #define ONE 5",
			"[001] 2: NONE_X",
			"[002] 3: ' ONEONE = ONE",
			"[003] 3: ONEONE = 5",
			"[004] 4: one_lc",
			"[005] 5: ",
		}},
		{"the word in any case", "#define ONE 5\nNONE_X one ONE One\n", []string{
			"[000] 1: ' #define ONE 5",
			"[001] 2: ' NONE_X one ONE One",
			"[002] 2: NONE_X 5 5 5",
			"[003] 3: ",
		}},
		{"a longer name is looked up whole", "#define AB 1\n#define ABC 2\nABC AB ABCD\n", []string{
			"[000] 1: ' #define AB 1",
			"[001] 2: ' #define ABC 2",
			"[002] 3: ' ABC AB ABCD",
			"[003] 3: 2 1 ABCD",
			"[004] 4: ",
		}},
		{"the order of definition does not matter", "#define ABC 2\n#define AB 1\nABCD\n", []string{
			"[000] 1: ' #define ABC 2",
			"[001] 2: ' #define AB 1",
			"[002] 3: ABCD",
			"[003] 4: ",
		}},
		{"a number is passed over whole", "#define R 1\nr = $R + %R + 1_R + 0..R + o.R + 1.5e-3 + r.r\n", []string{
			"[000] 1: ' #define R 1",
			"[001] 2: ' r = $R + %R + 1_R + 0..R + o.R + 1.5e-3 + r.r",
			"[002] 2: 1 = $R + %R + 1_R + 0..1 + o.R + 1.5e-3 + 1.r",
			"[003] 3: ",
		}},
		{"the text put in is not searched again", "#define A B\n#define B C\nA\nB\n", []string{
			"[000] 1: ' #define A B",
			"[001] 2: ' #define B C",
			"[002] 3: ' A",
			"[003] 3: B",
			"[004] 4: ' B",
			"[005] 4: C",
			"[006] 5: ",
		}},
		{"a symbol removed and defined again", "#define AB 1\n#define ABC 2\n#undef AB\n#define AB 3\nABCD\n", []string{
			"[000] 1: ' #define AB 1",
			"[001] 2: ' #define ABC 2",
			"[002] 3: ' #undef AB",
			"[003] 4: ' #define AB 3",
			"[004] 5: ABCD",
			"[005] 6: ",
		}},
		{"a name defined in lower case is replaced in any case", "#define lower 9\nLOWER lower2\n", []string{
			"[000] 1: ' #define lower 9",
			"[001] 2: ' LOWER lower2",
			"[002] 2: 9 lower2",
			"[003] 3: ",
		}},
		{"a name with a dot is never matched", "#define A.B 7\nA.B AXB\n", []string{
			"[000] 1: ' #define A.B 7",
			"[001] 2: A.B AXB",
			"[002] 3: ",
		}},
		{"a doc comment is left as written", "#define ONE 5\n{{ ONE doc }}\n", []string{
			"[000] 1: ' #define ONE 5",
			"[001] 2: {{ ONE doc }}",
			"[002] 3: ",
		}},
		{"a name in a string is replaced as a whole word", "#define ONE 5\nx = \"Press one key\" + ONE\n", []string{
			"[000] 1: ' #define ONE 5",
			"[001] 2: ' x = \"Press one key\" + ONE",
			"[002] 2: x = \"Press 5 key\" + 5",
			"[003] 3: ",
		}},
		{"a bare define is 1 in a string", "#define FLAG\nx = \"flag\"\n", []string{
			"[000] 1: ' #define FLAG",
			"[001] 2: ' x = \"flag\"",
			"[002] 2: x = \"1\"",
			"[003] 3: ",
		}},
		{"a quoted value keeps its quotes in a string", "#define Q \"q.txt\"\nx = Q \"Q\"\n", []string{
			"[000] 1: ' #define Q \"q.txt\"",
			"[001] 2: ' x = Q \"Q\"",
			"[002] 2: x = \"q.txt\" \"\"q.txt\"\"",
			"[003] 3: ",
		}},
		{"a sharp s in a name is upper-cased to two letters", "#define \xDF 7\nA = SS\n", []string{
			"[000] 1: ' #define \U000000DF 7",
			"[001] 2: ' A = SS",
			"[002] 2: A = 7",
			"[003] 3: ",
		}},
	})
}

// 2: a #define with no text stands for 1.
func TestBareDefineStandsForOne(t *testing.T) {
	checkBodies(t, []bodyCase{
		{"no text", "#define BARE\nB = BARE\n", []string{
			"[000] 1: ' #define BARE",
			"[001] 2: ' B = BARE",
			"[002] 2: B = 1",
			"[003] 3: ",
		}},
		{"only a comment", "#define X ' c\nv = X\n", []string{
			"[000] 1: ' #define X ' c",
			"[001] 2: ' v = X",
			"[002] 2: v = 1",
			"[003] 3: ",
		}},
	})
}

// 3: a symbol from -D exists before the file's own #define of it, which gives
// it that value from its line on, with nothing said.
func TestCommandLineDefineTakesTheFilesValue(t *testing.T) {
	o := runText(t, "#define SYMBOL value\ns = SYMBOL\n", defines("SYMBOL"))
	wantLines(t, "report", body(t, o.Doc), []string{
		"[000] 1: ' #define SYMBOL value",
		"[001] 2: ' s = SYMBOL",
		"[002] 2: s = value",
		"[003] 3: ",
	})
	if len(o.Diagnostics) != 0 {
		t.Errorf("diagnostics %v, want none", diagnostics(o.Result))
	}
}

// 4: a line that changes is written twice, as a comment of what was written
// and then as it became, with trailing space removed from the second only;
// directives and comment lines are not changed.
func TestSubstitutedLineEmitsTheOriginalFirst(t *testing.T) {
	checkBodies(t, []bodyCase{
		{"trailing space", "#define ONE 5\nx = ONE   \ny = z   \n", []string{
			"[000] 1: ' #define ONE 5",
			"[001] 2: ' x = ONE   ",
			"[002] 2: x = 5",
			"[003] 3: y = z   ",
			"[004] 4: ",
		}},
		{"directives and comment lines", "#define ONE 5\n#ifdef ONE\n' ONE\n#endif\n", []string{
			"[000] 1: ' #define ONE 5",
			"[001] 2: ' #ifdef ONE",
			"[002] 3: ' ONE",
			"[003] 4: ' #endif",
			"[004] 5: ",
		}},
		{"an indented comment line and a tab", "#define ONE 5\n  ' ONE   \n  ONE\t\n", []string{
			"[000] 1: ' #define ONE 5",
			"[001] 2:   ' ONE   ",
			"[002] 3: '   ONE\t",
			"[003] 3:   5",
			"[004] 4: ",
		}},
		{"a value with a comment, quotes and spacing", "#define V 1 + 2  ' trailing\n#define W \"a'b\" { c }\n#define S   spaced   words  \nV W S\n", []string{
			"[000] 1: ' #define V 1 + 2  ' trailing",
			"[001] 2: ' #define W \"a'b\" { c }",
			"[002] 3: ' #define S   spaced   words  ",
			"[003] 4: ' V W S",
			"[004] 4: 1 + 2 \"a'b\" spaced   words",
			"[005] 5: ",
		}},
		{"a tab ends the symbol", "#define T\t9\nT\n", []string{
			"[000] 1: ' #define T\t9",
			"[001] 2: ' T",
			"[002] 2: 9",
			"[003] 3: ",
		}},
		{"a no-break space does not end the symbol, which then has no value", "#define N\xA0 7\nN\n", []string{
			"[000] 1: ' #define N\U000000A0 7",
			"[001] 2: N",
			"[002] 3: ",
		}},
	})
}

// 5: lines a directive adds are written even where the directive itself is
// not.
func TestInsertedLinesAreAppendedWhenTheLineIsSkipped(t *testing.T) {
	// The #ifndef inside the side that does not emit is dropped, and the note
	// that A came from the command line is not.
	o := runText(t, "#ifdef NOPE\n#ifndef A\n#endif\n#endif\n", defines("A"))
	wantLines(t, "report", body(t, o.Doc), []string{
		"[000] 1: ' #ifdef NOPE",
		"[001] 2: ' NOTE: A provided on command line using -D A",
		"[002] 4: ' #endif",
		"[003] 5: ",
	})
}

// 6: an #ifdef or #elseifdef line is always written; an #ifndef, #else or
// #endif line only where the side it begins is one that emits.
func TestConditionalLinesAreKeptBySide(t *testing.T) {
	checkBodies(t, []bodyCase{
		{"inside a side that does not emit", "#ifdef NOPE\n#ifdef DEEP\na\n#endif\n#ifndef DEEP\nb\n#else\nc\n#endif\n#endif\nd\n", []string{
			"[000] 1: ' #ifdef NOPE",
			"[001] 2: ' #ifdef DEEP",
			"[002] 10: ' #endif",
			"[003] 11: d",
			"[004] 12: ",
		}},
		{"an #ifndef that emits, whose #else does not", "#ifndef NOPE\nx\n#else\ny\n#endif\n", []string{
			"[000] 1: ' #ifndef NOPE",
			"[001] 2: x",
			"[002] 5: ' #endif",
			"[003] 6: ",
		}},
		{"an #ifdef that does not emit, whose #else does", "#ifdef NOPE\nx\n#else\ny\n#endif\n", []string{
			"[000] 1: ' #ifdef NOPE",
			"[001] 3: ' #else",
			"[002] 4: y",
			"[003] 5: ' #endif",
			"[004] 6: ",
		}},
	})
}

// 7: once a conditional has taken a branch, or opened where nothing is
// emitted, no later branch of it emits; and conditionals nest without limit.
func TestStickySkipAndNoNestingLimit(t *testing.T) {
	checkBodies(t, []bodyCase{
		{"an #elseifdef after a branch taken", "#ifdef __P2__\na\n#elseifdef __P2__\nb\n#elseifdef NOPE\nc\n#else\nd\n#endif\n", []string{
			"[000] 1: ' #ifdef __P2__",
			"[001] 2: a",
			"[002] 3: ' #elseifdef __P2__",
			"[003] 5: ' #elseifdef NOPE",
			"[004] 9: ' #endif",
			"[005] 10: ",
		}},
	})

	const depth = 40
	text := strings.Repeat("#ifdef __P2__\n", depth) + "x\n" + strings.Repeat("#endif\n", depth)
	o := runText(t, text)
	if o.Err != nil {
		t.Fatalf("%d nested conditionals failed: %v\n%v", depth, o.Err, diagnostics(o.Result))
	}
	found := false
	for _, line := range o.Doc.Lines {
		found = found || line.Text == "x"
	}
	if !found {
		t.Errorf("the line inside %d conditionals was not emitted", depth)
	}
}

// 8: a #define or #undef where nothing is emitted does nothing, and says
// nothing.
func TestDeadBranchDefineAndUndefAreIgnored(t *testing.T) {
	checkBodies(t, []bodyCase{
		{"define and undef", "#ifdef NOPE\n#define Q 1\n#undef __P2__\n#endif\nQ\n", []string{
			"[000] 1: ' #ifdef NOPE",
			"[001] 4: ' #endif",
			"[002] 5: Q",
			"[003] 6: ",
		}},
		{"error and warn", "#ifdef NOPE\n#error dead\n#warn dead\n#endif\n", []string{
			"[000] 1: ' #ifdef NOPE",
			"[001] 4: ' #endif",
			"[002] 5: ",
		}},
		{"a name that is not a directive's", "#ifdef NOPE\n#elsewhere\n#endif\n", []string{
			"[000] 1: ' #ifdef NOPE",
			"[001] 3: ' #endif",
			"[002] 4: ",
		}},
	})
}

// 9: a directive inside a { or {{ comment is never run, wherever the comment
// was opened: in column 0, after indentation or after code. A comment opened
// in code or after indentation is passed on as written, with every line it
// covers, since a statement can continue through it.
func TestDirectivesInsideBraceCommentsAreNotRun(t *testing.T) {
	checkBodies(t, []bodyCase{
		{"an indented brace", "  { open\n#define IN\n}\nIN\n", []string{
			"[000] 1:   { open",
			"[001] 2: #define IN",
			"[002] 3: }",
			"[003] 4: IN",
			"[004] 5: ",
		}},
		{"a column 0 brace", "{ open\n#define IN\n}\nIN\n", []string{
			"[000] 4: IN",
			"[001] 5: ",
		}},
		{"a column 0 doc comment", "{{ doc\n#define IN\n}}\nIN\n", []string{
			"[000] 1: {{ doc",
			"[001] 2: #define IN",
			"[002] 3: }}",
			"[003] 4: IN",
			"[004] 5: ",
		}},
		{"a brace opened in code, closed on a later line", "CON X = 1 { open\n#define INSIDE\n}\n#ifdef INSIDE\ni = 1\n#endif\n", []string{
			"[000] 1: CON X = 1 { open",
			"[001] 2: #define INSIDE",
			"[002] 3: }",
			"[003] 4: ' #ifdef INSIDE",
			"[004] 6: ' #endif",
			"[005] 7: ",
		}},
	})
}

// 10: a line that starts with { has its comments blanked and its end
// trimmed, and is dropped if nothing is left.
func TestColumnZeroBraceLinesAreBlankedTrimmedAndDropped(t *testing.T) {
	checkBodies(t, []bodyCase{
		{"text after a comment, and a comment alone", "{ c } PUB x()\n{ only }\n{ a }{ b } y   \n", []string{
			"[000] 1:       PUB x()",
			"[001] 3:            y",
			"[002] 4: ",
		}},
		{"a comment closed in the middle of a later line", "x = 1\n{ open\n  inside\n} tail\nz\n", []string{
			"[000] 1: x = 1",
			"[001] 4:   tail",
			"[002] 5: z",
			"[003] 6: ",
		}},
		{"a doc comment inside a comment, and a stray brace", "{ a {{ b }} c } tail\n{{ x }} y\n{ q\n}} z\n", []string{
			"[000] 1:                 tail",
			"[001] 2: {{ x }} y",
			"[002] 4:  } z",
			"[003] 5: ",
		}},
		{"braces in quotes and after a tick", "{ \"}\" } z\n{ ' } y\n", []string{
			"[000] 1:     \" } z",
			"[001] 2:       y",
			"[002] 3: ",
		}},
		{"a line that is only a version tag, with no line end", "{Spin2_v55}", nil},
		{"a doc comment closed in the middle of a line", "{{ open\n  text }} after\nPUB x()\n", []string{
			"[000] 1: {{ open",
			"[001] 2:   text }} after",
			"[002] 3: PUB x()",
			"[003] 4: ",
		}},
	})
}

// 12: a symbol a file exports is one the files read after it see, as objects,
// and exporting it again is noted as already done. A file it includes is part
// of it, and no more sees the export than the file itself does.
func TestExportedSymbolsAreNotSeenByTheIncludes(t *testing.T) {
	o := run(t, testkit.Files{
		"ex.spin2":  "#pragma exportdef ZED\n#include \"exi\"\n",
		"exi.spin2": "#ifdef ZED\nq\n#endif\n#pragma exportdef ZED\n",
	}, "ex.spin2")
	wantLines(t, "report", body(t, o.Doc), []string{
		"[000] 1: ' #pragma exportdef ZED",
		"[001] 2: ' #include \"exi\"",
		"[002] 1: ' #ifdef ZED",
		"[003] 3: ' #endif",
		"[004] 4: ' #pragma exportdef ZED",
		"[005] 4: ' NOTE: #pragma exportdef ZED IGNORED, already exported",
		"[006] 5: ",
		"[007] 3: ",
	})
	if want := []string{"ZED"}; strings.Join(o.Exports, ",") != strings.Join(want, ",") {
		t.Errorf("Exports = %v, want %v", o.Exports, want)
	}
}

// 12, continued: what #pragma exportdef does and does not do.
func TestPragmaExportdef(t *testing.T) {
	t.Run("not in the file that exports it, and any case of the keyword", func(t *testing.T) {
		o := runText(t, "#pragma ExportDef zed\n#ifdef ZED\n#endif\n")
		wantLines(t, "report", body(t, o.Doc), []string{
			"[000] 1: ' #pragma ExportDef zed",
			"[001] 2: ' #ifdef ZED",
			"[002] 3: ' #endif",
			"[003] 4: ",
		})
		if len(o.Exports) != 1 || o.Exports[0] != "ZED" {
			t.Errorf("Exports = %v, want [ZED]", o.Exports)
		}
	})
	t.Run("prevented by -U", func(t *testing.T) {
		o := runText(t, "#pragma exportdef ZED\n", undefines("ZED"))
		wantLines(t, "report", body(t, o.Doc), []string{
			"[000] 1: ' #pragma exportdef ZED",
			"[001] 1: ' NOTE: #pragma exportdef ZED prevented by command line \"-U ZED\"",
			"[002] 2: ",
		})
		if len(o.Exports) != 0 {
			t.Errorf("Exports = %v, want none", o.Exports)
		}
	})
	t.Run("where nothing is emitted, silent unless already defined", func(t *testing.T) {
		o := runText(t, "#ifdef NOPE\n#pragma exportdef ZED\n#endif\n")
		wantLines(t, "report", body(t, o.Doc), []string{
			"[000] 1: ' #ifdef NOPE",
			"[001] 3: ' #endif",
			"[002] 4: ",
		})
		if len(o.Exports) != 0 {
			t.Errorf("a pragma where nothing is emitted exported %v", o.Exports)
		}
		o = runText(t, "#ifdef NOPE\n#pragma exportdef ZED\n#endif\n", defines("ZED"))
		wantLines(t, "report with -D", body(t, o.Doc), []string{
			"[000] 1: ' #ifdef NOPE",
			"[001] 2: ' NOTE: #pragma exportdef ZED IGNORED, already defined by \"-D ZED\" on command line",
			"[002] 3: ' #endif",
			"[003] 4: ",
		})
	})
	t.Run("-D symbols are given as the command line's", func(t *testing.T) {
		o := runText(t, "#ifdef ZED\nq\n#endif\n", defines("ZED"))
		wantLines(t, "report", body(t, o.Doc), []string{
			"[000] 1: ' #ifdef ZED",
			"[001] 1: ' NOTE: ZED provided on command line using -D ZED",
			"[002] 2: q",
			"[003] 3: ' #endif",
			"[004] 4: ",
		})
	})
	t.Run("exports of earlier files are given back through Exported", func(t *testing.T) {
		// A child object of the file that exported ZED, as pnut-ts reads it.
		o := runText(t, "#ifdef ZED\nq\n#endif\n#pragma exportdef ZED\n", func(e *preproc.Env) { e.Exported = []string{"ZED"} })
		wantLines(t, "report", body(t, o.Doc), []string{
			"[000] 1: ' #ifdef ZED",
			"[001] 1: ' NOTE: ZED provided by #pragma exportdef ZED",
			"[002] 2: q",
			"[003] 3: ' #endif",
			"[004] 4: ' #pragma exportdef ZED",
			"[005] 4: ' NOTE: #pragma exportdef ZED IGNORED, already exported",
			"[006] 5: ",
		})
		if len(o.Exports) != 0 {
			t.Errorf("Exports = %v, want none: the symbol was exported already", o.Exports)
		}
	})
}

// 14: whitespace is JavaScript's, which has U+FEFF and not U+0085. A line of
// either is a blank line or a code line accordingly, which decides whether
// the header, and the version tag in it, goes on.
func TestJSTrimNotGoTrimSpace(t *testing.T) {
	tag := "' {Spin2_v99}"
	t.Run("a next-line character is code, so the header has ended", func(t *testing.T) {
		o := preprocessLines(t, []string{"\U00000085", tag})
		if o.Err != nil {
			t.Fatalf("a tag after a code line was read: %v %v", o.Err, diagnostics(o.Result))
		}
		if got := o.Doc.Version; got != 41 {
			t.Errorf("Version = %d, want 41", got)
		}
	})
	t.Run("a byte order mark is whitespace, so the header goes on", func(t *testing.T) {
		o := preprocessLines(t, []string{"\U0000FEFF", tag})
		want := []string{"t.spin2:2:error:Highest selectable Spin2 version is v55"}
		wantLines(t, "diagnostics", diagnostics(o.Result), want)
	})
	t.Run("a no-break space is whitespace", func(t *testing.T) {
		o := preprocessLines(t, []string{"\U000000A0", tag})
		want := []string{"t.spin2:2:error:Highest selectable Spin2 version is v55"}
		wantLines(t, "diagnostics", diagnostics(o.Result), want)
	})
}

// preprocessLines preprocesses lines given directly as the file t.spin2.
func preprocessLines(t *testing.T, lines []string) outcome {
	t.Helper()
	dir := t.TempDir()
	reg := &source.Registry{}
	env := preproc.Env{File: "t.spin2", Tree: source.Tree{Root: dir}, Registry: reg}
	return outcome{Result: preproc.Run(lines, env), Dir: dir, Reg: reg}
}

// 15: the message of #error and #warn cannot contain a line break, which a
// stray carriage return in a file of CRLF lines is, so such a line is not
// either directive: it is left as it is, as if it began a CON enumeration.
func TestErrorAndWarnMissAStrayCarriageReturn(t *testing.T) {
	for _, directive := range []string{"#error", "#warn"} {
		o := preprocessLines(t, []string{directive + " x\ry", "z"})
		if o.Err != nil || len(o.Diagnostics) != 0 {
			t.Errorf("%s: %v %v", directive, o.Err, diagnostics(o.Result))
			continue
		}
		wantLines(t, directive, body(t, o.Doc), []string{
			"[000] 1: " + directive + " x\ry",
			"[001] 2: z",
		})
	}
	// Without the carriage return each is a directive.
	if o := preprocessLines(t, []string{"#error x y"}); o.Err == nil {
		t.Error("#error without a stray carriage return did not stop the run")
	}
}

// The messages #error and #warn give: the text trimmed, with one pair of
// matching quotes taken off.
func TestDirectiveMessages(t *testing.T) {
	o := runText(t, "#warn \"quoted\"\n#warn 'single'\n#warn  mixed\"\n#warn   \n")
	wantLines(t, "diagnostics", diagnostics(o.Result), []string{
		"t.spin2:1:warning:quoted",
		"t.spin2:2:warning:single",
		"t.spin2:3:warning:mixed\"",
		"t.spin2:4:warning:",
	})
	wantLines(t, "report", body(t, o.Doc), []string{
		"[000] 1: ' #warn \"quoted\"",
		"[001] 2: ' #warn 'single'",
		"[002] 3: ' #warn  mixed\"",
		"[003] 4: ' #warn   ",
		"[004] 5: ",
	})
	if o.Err != nil {
		t.Errorf("warnings failed the run: %v", o.Err)
	}
	o = runText(t, "#error \"stop here\"\n")
	wantLines(t, "diagnostics", diagnostics(o.Result), []string{"t.spin2:1:error:stop here"})
}

// With the preprocessor traced, each #include says where its file was found,
// or that it was not.
func TestIncludeIsTraced(t *testing.T) {
	var out strings.Builder
	o := run(t, testkit.Files{
		"top.spin2":  "#include \"here\"\n#include \"gone\"\n",
		"here.spin2": "x\n",
	}, "top.spin2", func(e *preproc.Env) { e.Trace = trace.New(&out, trace.PreProcessor) })
	if o.Err == nil {
		t.Error("an #include of a file that is not there did not fail the run")
	}
	for _, want := range []string{
		"preproc: top.spin2:1: #include [here.spin2] found at here.spin2\r\n",
		"preproc: top.spin2:2: #include [gone.spin2] not found\r\n",
	} {
		if got := out.String(); !strings.Contains(got, want) {
			t.Errorf("trace\n%q\nwant it to hold\n%q", got, want)
		}
	}
}

// A traced #include of a name that two files spell alike says why it has no file.
func TestIncludeOfAnAmbiguousNameIsTraced(t *testing.T) {
	var out strings.Builder
	run(t, testkit.Files{
		"top.spin2": "#include \"two\"\n",
		"Two.spin2": "x\n",
		"tWO.spin2": "y\n",
	}, "top.spin2", func(e *preproc.Env) { e.Trace = trace.New(&out, trace.PreProcessor) })
	if got := out.String(); !strings.Contains(got, "preproc: top.spin2:1: #include [two.spin2] ") || strings.Contains(got, "found at") || strings.Contains(got, "not found") {
		t.Errorf("trace %q, want the ambiguity of the name", got)
	}
}

// 16: file names follow Node's path module: an extension is what path.extname
// finds, so a name that is all extension has none.
func TestIncludeNameFollowsNodePath(t *testing.T) {
	for _, tc := range []struct {
		name, text string
		want       []string
	}{
		{"a name starting with a dot has no extension", "#include \".hidden\"\n",
			[]string{"t.spin2:1:error:File [.hidden.spin2] not found in #include (m630)"}},
		{"another extension", "#include \"a.b\"\n",
			[]string{"t.spin2:1:error:Filetype [.b] NOT supported, must be .spin2"}},
		{"a bare dot at the end is an extension", "#include \"x.\"\n",
			[]string{"t.spin2:1:error:Filetype [.] NOT supported, must be .spin2"}},
		{"the name runs to the last quote", "#include \"a\" \"b\"\n",
			[]string{"t.spin2:1:error:File [a\" \"b.spin2] not found in #include (m630)"}},
		{"a later #include on the line is found when the first has no quote", "#include foo #include \"q.spin2\"\n",
			[]string{"t.spin2:1:error:File [q.spin2] not found in #include (m630)"}},
		{"no quotes", "#include foo\n",
			[]string{"t.spin2:1:error:Unable to get filename from #include ... (missing quotes?)"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			o := runText(t, tc.text)
			wantLines(t, "diagnostics", diagnostics(o.Result), tc.want)
		})
	}

	t.Run("names are joined and normalised", func(t *testing.T) {
		o := run(t, testkit.Files{
			"sd.spin2":    "#include \"sub/x\"\n#include \"sub/../y\"\n",
			"sub/x.spin2": "inx\n",
			"y.spin2":     "iny\n",
		}, "sd.spin2")
		wantLines(t, "report", body(t, o.Doc), []string{
			"[000] 1: ' #include \"sub/x\"",
			"[001] 1: inx",
			"[002] 2: ",
			"[003] 2: ' #include \"sub/../y\"",
			"[004] 1: iny",
			"[005] 2: ",
			"[006] 3: ",
		})
		var names []string
		for _, d := range o.Docs {
			names = append(names, d.Spec())
		}
		wantLines(t, "documents", names, []string{"sub/x.spin2", "y.spin2", "sd.spin2"})
	})
	t.Run("a folder named like a file cannot be read", func(t *testing.T) {
		// pnut-ts: dd.spin2:1:error:Unable to read file: EISDIR: illegal operation on a directory, read
		o := run(t, testkit.Files{"dn.spin2": "#include \"dd.spin2\"\nz\n", "dd.spin2/keep.txt": "x"}, "dn.spin2")
		wantLines(t, "diagnostics", diagnostics(o.Result), []string{
			"dd.spin2:1:error:Unable to read file: EISDIR: illegal operation on a directory, read",
		})
		if o.Err == nil || o.Err.Error() != "Preprocessing failed for [dn.spin2]" {
			t.Errorf("Err = %v", o.Err)
		}
	})
}

// 17: a file included twice is preprocessed afresh at each #include, and each
// time comes in as its own document.
func TestIncludedFileIsPreprocessedAtEachPlace(t *testing.T) {
	o := run(t, testkit.Files{
		"it.spin2":  "#include \"iti\"\n#include \"iti.spin2\"\nx\n",
		"iti.spin2": "a\n#define Z 1\n",
	}, "it.spin2")
	wantLines(t, "report", body(t, o.Doc), []string{
		"[000] 1: ' #include \"iti\"",
		"[001] 1: a",
		"[002] 2: ' #define Z 1",
		"[003] 3: ",
		"[004] 2: ' #include \"iti.spin2\"",
		"[005] 1: a",
		"[006] 2: ' #define Z 1",
		"[007] 3: ",
		"[008] 3: x",
		"[009] 4: ",
	})
	if len(o.Docs) != 3 {
		t.Errorf("%d documents were made, want 3 (the included file at each place, then the file)", len(o.Docs))
	}
	if o.Docs[0] == o.Docs[1] || o.Docs[0].ID == o.Docs[1].ID {
		t.Error("the two places the file is included share a document")
	}
}

// 18: __DATE__ and __TIME__ are those of the moment the top file's
// preprocessing began, which the files it includes share, and __FILE__ is each
// file's own name.
func TestDateTimeAreTheTopFilesAndFileIsPerDocument(t *testing.T) {
	tick := testkit.FixedTime
	clock := func(e *preproc.Env) {
		e.Clock = func() time.Time {
			now := tick
			tick = tick.Add(time.Hour + 2*time.Minute) // each reading is later
			return now
		}
	}
	o := run(t, testkit.Files{
		"fn.spin2":  "__FILE__ __DATE__ __TIME__ __VERSION__ __P2__\n#include \"fni\"\n",
		"fni.spin2": "__FILE__ __DATE__ __TIME__\n",
	}, "fn.spin2", clock)
	wantLines(t, "report", body(t, o.Doc), []string{
		"[000] 1: ' __FILE__ __DATE__ __TIME__ __VERSION__ __P2__",
		"[001] 1: fn.spin2 2026-03-04 05:06 1.2.3 __P2__",
		"[002] 2: ' #include \"fni\"",
		"[003] 1: ' __FILE__ __DATE__ __TIME__",
		"[004] 1: fni.spin2 2026-03-04 05:06",
		"[005] 2: ",
		"[006] 3: ",
	})
}

// The symbols every file has.
func TestPredefinedSymbols(t *testing.T) {
	text := "#ifdef __PNUT_FUSION__\na\n#endif\n#ifdef __PNUT_TS__\nb\n#endif\n#ifdef __propeller__\nc\n#endif\n" +
		"#ifdef __PROPELLER2__\nd\n#endif\n#ifdef __DEBUG__\ne\n#endif\n#ifdef __VERSION__\nf\n#endif\n"
	emitted := func(o outcome) string {
		var kept []string
		for _, l := range o.Doc.Lines {
			if len(l.Text) == 1 {
				kept = append(kept, l.Text)
			}
		}
		return strings.Join(kept, "")
	}
	if got := emitted(runText(t, text)); got != "abcdf" {
		t.Errorf("without -d, the symbols present are %q, want abcdf", got)
	}
	if got := emitted(runText(t, text, func(e *preproc.Env) { e.Debug = true })); got != "abcdef" {
		t.Errorf("with -d, the symbols present are %q, want abcdef", got)
	}
	if got := emitted(runText(t, text, func(e *preproc.Env) { e.Version = "" })); got != "abcd" {
		t.Errorf("with no version, the symbols present are %q, want abcd", got)
	}
	// A predefined symbol stays when it is removed, with a warning, and a
	// symbol that is not there is a warning too.
	o := runText(t, "#undef\n#undef ZZ\n#undef __FILE__\n#undef __PNUT_FUSION__\n#define Q 1\n#undef q\nQ\n")
	wantLines(t, "diagnostics", diagnostics(o.Result), []string{
		"t.spin2:1:error:Expected a preprocessor symbol",
		"t.spin2:2:warning:#undef symbol [ZZ] not found",
		"t.spin2:3:warning:cannot undefine built-in symbol [__FILE__]",
		"t.spin2:4:warning:cannot undefine built-in symbol [__PNUT_FUSION__]",
	})
}

// 19: the version a file selects is read from its header comments alone, and
// a later tag that is allowed replaces an earlier one.
func TestVersionTagIsReadFromTheHeaderOnly(t *testing.T) {
	for _, tc := range []struct {
		name    string
		text    string
		version int
		diags   []string
	}{
		{"none", "PUB x()\n", 41, nil},
		{"the last allowed tag wins", "{Spin2_v50}\n{Spin2_v43}\nPUB x()\n", 43, nil},
		{"a tag after code is a comment", "PUB x()\n' {Spin2_v99}\n", 41, nil},
		{"a tag in a doc comment line", "{{ {Spin2_v50} }}\nPUB x()\n", 50, nil},
		{"a tag in a comment closed on the line, any case", "{ {SPIN2_V52} }\nPUB x()\n", 52, nil},
		{"a tick line comment before the code", "' {Spin2_v47}\nPUB x()\n", 47, nil},
		{"too high", "{Spin2_v99}\n", 0, []string{"t.spin2:1:error:Highest selectable Spin2 version is v55"}},
		{"too low", "{Spin2_v40}\n{Spin2_v99}\n", 0, []string{"t.spin2:1:error:Lowest selectable Spin2 version is v41"}},
		{"v44 is named", "{Spin2_v44}\n", 0, []string{"t.spin2:1:error:{Spin2_v44} is no longer supported due to changes in data structures beginning in v45"}},
		{"three digits are no tag", "{Spin2_v500}\nPUB x()\n", 41, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			o := runText(t, tc.text)
			wantLines(t, "diagnostics", diagnostics(o.Result), tc.diags)
			if tc.diags == nil && o.Doc.Version != tc.version {
				t.Errorf("Version = %d, want %d", o.Doc.Version, tc.version)
			}
			if (tc.diags != nil) != (o.Err != nil) {
				t.Errorf("Err = %v with diagnostics %v", o.Err, tc.diags)
			}
		})
	}
}

// Whatever the file ends in, its lines are the same.
func TestLineEndingsAndEmptyFiles(t *testing.T) {
	for _, tc := range []struct {
		name, text string
		want       []string
	}{
		{"CRLF with a stray LF", "a\r\nb\nc\r\n#define X 1\r\nX\r\n", []string{
			"[000] 1: a", "[001] 2: b", "c", "[002] 3: ' #define X 1", "[003] 4: ' X", "[004] 4: 1", "[005] 5: ",
		}},
		{"CR only", "a\r#define X 1\rX\r", []string{
			"[000] 1: a", "[001] 2: ' #define X 1", "[002] 3: ' X", "[003] 3: 1", "[004] 4: ",
		}},
		{"LF with a stray CR", "a\rb\n#define X 1\nX\n", []string{
			"[000] 1: a\rb", "[001] 2: ' #define X 1", "[002] 3: ' X", "[003] 3: 1", "[004] 4: ",
		}},
		{"empty", "", []string{"[000] 1: "}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			o := runText(t, tc.text)
			wantLines(t, "report", body(t, o.Doc), tc.want)
		})
	}
}

// Mistakes the preprocessor reports without ending the pass.
func TestMistakesAreReportedInSourceOrder(t *testing.T) {
	for _, tc := range []struct {
		name, text string
		want       []string
	}{
		{"a # that is nothing", "#\n# 5\n#(\n#-\n#5\n#_x\n#foo bar\n", []string{
			"t.spin2:1:error:Undefined symbol",
			"t.spin2:2:error:Undefined symbol",
			"t.spin2:3:error:Undefined symbol",
			"t.spin2:4:error:Undefined symbol",
		}},
		{"#if and #elseif", "#if X\n#elseif Y\n#else\n#endif\n", []string{
			"t.spin2:1:error:#if is not a supported preprocessor directive \U00002014 use #ifdef or #ifndef",
			"t.spin2:2:error:#elseif is not a supported preprocessor directive \U00002014 use #elseifdef or #elseifndef",
			"t.spin2:3:error:Must be preceeded by #IFDEF or #IFNDEF",
			"t.spin2:4:error:Must be preceeded by #IFDEF or #IFNDEF",
		}},
		{"conditionals with nothing open", "#elseifdef A\n#else\n#endif\n", []string{
			"t.spin2:1:error:Must be preceeded by #IFDEF or #IFNDEF",
			"t.spin2:2:error:Must be preceeded by #IFDEF or #IFNDEF",
			"t.spin2:3:error:Must be preceeded by #IFDEF or #IFNDEF",
		}},
		{"a macro with arguments, even where nothing is emitted", "#define SQ(x) x*x\n#ifdef NOPE\n#define F(x) 1\n#endif\n", []string{
			"t.spin2:1:error:Expected end of line",
			"t.spin2:3:error:Expected end of line",
		}},
		{"a brace comment left open", "x\n{ open\n  y\n", []string{`t.spin2:4:error:Expected "}"`}},
		{"a conditional left open", "#ifdef A\nx\n", []string{"t.spin2:3:error:Expected #ENDIF"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			o := runText(t, tc.text)
			wantLines(t, "diagnostics", diagnostics(o.Result), tc.want)
			if o.Err == nil || o.Doc != nil {
				t.Errorf("Err = %v, Doc = %v: want the run to fail", o.Err, o.Doc)
			}
		})
	}
}

// Anything after the symbol on an #ifdef is not looked at, and the keyword is
// in any case, as the symbol is where it is used.
func TestIfdefIgnoresWhatFollowsTheSymbol(t *testing.T) {
	o := runText(t, "#ifdef A B\nx\n#endif\n#Define lc 1\nlc LC\n")
	wantLines(t, "report", body(t, o.Doc), []string{
		"[000] 1: ' #ifdef A B",
		"[001] 3: ' #endif",
		"[002] 4: ' #Define lc 1",
		"[003] 5: ' lc LC",
		"[004] 5: 1 1",
		"[005] 6: ",
	})
}
