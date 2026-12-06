package preproc_test

import (
	"testing"

	"github.com/ironsheep/PNut-Fusion/internal/testkit"
)

// Each test gives the text it was measured with and the output pnut-ts
// 1.55.13 wrote for it with "--pass preprocess --regression preproc": the
// lines of the .pre report, and what went to stderr.

// B1: a symbol is replaced in any case. After "#define foo 7", FOO and foo
// both become 7.
func TestPartB1SubstitutionIsCaseInsensitive(t *testing.T) {
	// b1.spin2 = "#define foo 7\nx = FOO\ny = foo\n"
	o := runText(t, "#define foo 7\nx = FOO\ny = foo\n")
	wantLines(t, "report", body(t, o.Doc), []string{
		"[000] 1: ' #define foo 7",
		"[001] 2: ' x = FOO",
		"[002] 2: x = 7",
		"[003] 3: ' y = foo",
		"[004] 3: y = 7",
		"[005] 4: ",
	})
}

// B2: the symbol is replaced where it stands as a whole word, in code and in
// strings; part of a longer name is not replaced, and of two names that begin
// at one place the one that is the whole word is.
func TestPartB2SubstitutionIsByWholeWord(t *testing.T) {
	// b2.spin2 = "#define ONE 5\n#define AB 1\n#define ABC 2\na = NONE_X\nb = ONEONE = ONE\nc = ABCD\nd = \"ONE\"\n"
	o := runText(t, "#define ONE 5\n#define AB 1\n#define ABC 2\na = NONE_X\nb = ONEONE = ONE\nc = ABCD\nd = \"ONE\"\n")
	wantLines(t, "report", body(t, o.Doc), []string{
		"[000] 1: ' #define ONE 5",
		"[001] 2: ' #define AB 1",
		"[002] 3: ' #define ABC 2",
		"[003] 4: a = NONE_X",
		"[004] 5: ' b = ONEONE = ONE",
		"[005] 5: b = ONEONE = 5",
		"[006] 6: c = ABCD",
		"[007] 7: ' d = \"ONE\"",
		"[008] 7: d = \"5\"",
		"[009] 8: ",
	})
}

// B3: a #define with no text is not "not expected to replace text": it
// replaces the name with 1.
func TestPartB3BareDefineReplacesWithOne(t *testing.T) {
	// b3.spin2 = "#define BAR\nb = BAR\n"
	o := runText(t, "#define BAR\nb = BAR\n")
	wantLines(t, "report", body(t, o.Doc), []string{
		"[000] 1: ' #define BAR",
		"[001] 2: ' b = BAR",
		"[002] 2: b = 1",
		"[003] 3: ",
	})
}

// B4: -D makes the symbol exist, with no text, and a later
// "#define SYMBOL value" gives it that value from that line on, without a
// diagnostic.
func TestPartB4CommandLineDefineIsPresenceOnlyAndTakesTheFilesValue(t *testing.T) {
	// b4.spin2 = "#ifdef SYMBOL\ni = 1\n#endif\n#define SYMBOL value\ns = SYMBOL\n", run with -D SYMBOL
	o := runText(t, "#ifdef SYMBOL\ni = 1\n#endif\n#define SYMBOL value\ns = SYMBOL\n", defines("SYMBOL"))
	wantLines(t, "report", body(t, o.Doc), []string{
		"[000] 1: ' #ifdef SYMBOL",
		"[001] 1: ' NOTE: SYMBOL provided on command line using -D SYMBOL",
		"[002] 2: i = 1",
		"[003] 3: ' #endif",
		"[004] 4: ' #define SYMBOL value",
		"[005] 5: ' s = SYMBOL",
		"[006] 5: s = value",
		"[007] 6: ",
	})
	wantLines(t, "diagnostics", diagnostics(o.Result), nil)
}

// B5: an included file is typed into the includer: what either defines the
// other sees from then on, in text and in #ifdef.
func TestPartB5IncludedFileSharesTheDefines(t *testing.T) {
	// b5.spin2 = "#define TOPSYM 1\n#include \"b5inc.spin2\"\nt = TOPSYM\nu = INCSYM\n#ifdef INCSYM\nv = 1\n#endif\n"
	// b5inc.spin2 = "#define INCSYM 2\nw = TOPSYM\n#ifdef TOPSYM\nz = 1\n#endif\n"
	o := run(t, testkit.Files{
		"b5.spin2":    "#define TOPSYM 1\n#include \"b5inc.spin2\"\nt = TOPSYM\nu = INCSYM\n#ifdef INCSYM\nv = 1\n#endif\n",
		"b5inc.spin2": "#define INCSYM 2\nw = TOPSYM\n#ifdef TOPSYM\nz = 1\n#endif\n",
	}, "b5.spin2")
	wantLines(t, "report", body(t, o.Doc), []string{
		"[000] 1: ' #define TOPSYM 1",
		"[001] 2: ' #include \"b5inc.spin2\"",
		"[002] 1: ' #define INCSYM 2",
		"[003] 2: ' w = TOPSYM",
		"[004] 2: w = 1",
		"[005] 3: ' #ifdef TOPSYM",
		"[006] 4: z = 1",
		"[007] 5: ' #endif",
		"[008] 6: ",
		"[009] 3: ' t = TOPSYM",
		"[010] 3: t = 1",
		"[011] 4: ' u = INCSYM",
		"[012] 4: u = 2",
		"[013] 5: ' #ifdef INCSYM",
		"[014] 6: v = 1",
		"[015] 7: ' #endif",
		"[016] 8: ",
	})
	wantLines(t, "diagnostics", diagnostics(o.Result), nil)
}

// B6: "every preprocessor error in a file is reported from a single build" is
// so but for #error, which stops at once; an error in an included file does
// not stop the includer, and the version error is reported after the others.
func TestPartB6SomeErrorsStopTheRun(t *testing.T) {
	t.Run("#error stops at once", func(t *testing.T) {
		// b6a.spin2 = "#endif\n#error first stop\n#endif\nx = 1\n"; pnut-ts wrote
		//   b6a.spin2:1:error:Must be preceeded by #IFDEF or #IFNDEF
		//   b6a.spin2:2:error:first stop
		o := run(t, testkit.Files{"b6a.spin2": "#endif\n#error first stop\n#endif\nx = 1\n"}, "b6a.spin2")
		wantLines(t, "diagnostics", diagnostics(o.Result), []string{
			"b6a.spin2:1:error:Must be preceeded by #IFDEF or #IFNDEF",
			"b6a.spin2:2:error:first stop",
		})
		if o.Err == nil || o.Err.Error() != "Preprocessing stopped by #error in [b6a.spin2]" {
			t.Errorf("Err = %v", o.Err)
		}
	})
	t.Run("an error in an included file does not stop the includer", func(t *testing.T) {
		// b6b.spin2 = "{Spin2_v99}\n#include \"b6binc.spin2\"\n#endif\nx = 1\n",
		// b6binc.spin2 = "x = 2\n#else\ny = 3\n"; pnut-ts wrote
		//   b6binc.spin2:2:error:Must be preceeded by #IFDEF or #IFNDEF
		//   b6b.spin2:3:error:Must be preceeded by #IFDEF or #IFNDEF
		//   b6b.spin2:1:error:Highest selectable Spin2 version is v55
		o := run(t, testkit.Files{
			"b6b.spin2":    "{Spin2_v99}\n#include \"b6binc.spin2\"\n#endif\nx = 1\n",
			"b6binc.spin2": "x = 2\n#else\ny = 3\n",
		}, "b6b.spin2")
		wantLines(t, "diagnostics", diagnostics(o.Result), []string{
			"b6binc.spin2:2:error:Must be preceeded by #IFDEF or #IFNDEF",
			"b6b.spin2:3:error:Must be preceeded by #IFDEF or #IFNDEF",
			"b6b.spin2:1:error:Highest selectable Spin2 version is v55",
		})
		if o.Err == nil || o.Err.Error() != "Preprocessing failed for [b6b.spin2]" {
			t.Errorf("Err = %v", o.Err)
		}
	})
	t.Run("the version error is reported after the others", func(t *testing.T) {
		// b6c.spin2 = "{Spin2_v99}\n#endif\n#ifdef A\nx = 1\n"; pnut-ts wrote
		//   b6c.spin2:2:error:Must be preceeded by #IFDEF or #IFNDEF
		//   b6c.spin2:1:error:Highest selectable Spin2 version is v55
		//   b6c.spin2:5:error:Expected #ENDIF
		o := run(t, testkit.Files{"b6c.spin2": "{Spin2_v99}\n#endif\n#ifdef A\nx = 1\n"}, "b6c.spin2")
		wantLines(t, "diagnostics", diagnostics(o.Result), []string{
			"b6c.spin2:2:error:Must be preceeded by #IFDEF or #IFNDEF",
			"b6c.spin2:1:error:Highest selectable Spin2 version is v55",
			"b6c.spin2:5:error:Expected #ENDIF",
		})
	})
}

// B8: a directive inside a brace comment is not run, wherever the comment
// begins: the lines it covers are comment text.
func TestPartB8DirectiveInsideAMidLineBraceCommentIsNotRun(t *testing.T) {
	// b8.spin2 = "CON X = 1 { open\n#define INSIDE\n}\n#ifdef INSIDE\ni = 1\n#endif\n"
	o := runText(t, "CON X = 1 { open\n#define INSIDE\n}\n#ifdef INSIDE\ni = 1\n#endif\n")
	wantLines(t, "report", body(t, o.Doc), []string{
		"[000] 1: CON X = 1 { open",
		"[001] 2: #define INSIDE",
		"[002] 3: }",
		"[003] 4: ' #ifdef INSIDE",
		"[004] 6: ' #endif",
		"[005] 7: ",
	})
}

// B9: the second #pragma exportdef of a symbol is "IGNORED, already
// exported", since no -D was given: the first exported it.
func TestPartB9SecondExportdefIsAlreadyExported(t *testing.T) {
	// b9.spin2 = "#pragma exportdef ZED\n#pragma exportdef ZED\n#ifdef ZED\nz = 1\n#endif\n"
	o := runText(t, "#pragma exportdef ZED\n#pragma exportdef ZED\n#ifdef ZED\nz = 1\n#endif\n")
	wantLines(t, "report", body(t, o.Doc), []string{
		"[000] 1: ' #pragma exportdef ZED",
		"[001] 2: ' #pragma exportdef ZED",
		"[002] 2: ' NOTE: #pragma exportdef ZED IGNORED, already exported",
		"[003] 3: ' #ifdef ZED",
		"[004] 5: ' #endif",
		"[005] 6: ",
	})
}

// S6 and S7 are in the source package: the encodings decide what the lines
// are before the preprocessor sees them.

// How a run ends: with an error naming the file when a fatal diagnostic was
// reported or an #error stopped it, and with none otherwise. The messages
// are the ones PNut-TS throws; they are not printed.
func TestRunEndsWithTheSummaryErrorOfPNutTS(t *testing.T) {
	const minimal = "PUB main()\n  repeat\n"

	t.Run("a source with fatal diagnostics ends with an error naming the file", func(t *testing.T) {
		o := run(t, testkit.Files{"bad.spin2": "#endif\n" + minimal}, "bad.spin2")
		if o.Err == nil || o.Err.Error() != "Preprocessing failed for [bad.spin2]" {
			t.Errorf("Err = %v, want Preprocessing failed for [bad.spin2]", o.Err)
		}
		if o.Doc != nil {
			t.Error("a failed run returned a document")
		}
	})
	t.Run("#error stops the pass at once with its own error", func(t *testing.T) {
		o := run(t, testkit.Files{"halt.spin2": "#error stop here\n" + minimal}, "halt.spin2")
		if o.Err == nil || o.Err.Error() != "Preprocessing stopped by #error in [halt.spin2]" {
			t.Errorf("Err = %v, want Preprocessing stopped by #error in [halt.spin2]", o.Err)
		}
	})
	t.Run("a clean source ends with no error", func(t *testing.T) {
		o := run(t, testkit.Files{"good.spin2": minimal}, "good.spin2")
		if o.Err != nil || o.Doc == nil {
			t.Errorf("Err = %v, Doc = %v", o.Err, o.Doc)
		}
	})
}
