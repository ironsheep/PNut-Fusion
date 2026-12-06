package cli_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ironsheep/PNut-Fusion/internal/testkit"
)

// These cases follow PNut-TS's CLI-tests/pnut-ts-cli-preproc-if-elseif.test.ts
// and the first case of pnut-ts-cli-diagnostics.test.ts: a preprocessor
// failure prints its diagnostics and nothing else.

func TestBareIfIsDiagnosedOnItsOwnLine(t *testing.T) {
	dir := testkit.Dir(t, testkit.Files{"app_if.spin2": "" +
		"PUB main()\n" + // line 1
		"  repeat\n" + // line 2
		"\n" + // line 3
		"#if X\n" + // line 4, diagnosed here
		"PRI foo()\n" + // line 5
		"  repeat\n" + // line 6
		"#endif\n"}) // line 7
	r := testkit.Run(dir, "app_if.spin2")
	if r.Code != 1 {
		t.Errorf("exit code %d, want 1", r.Code)
	}
	for _, want := range []string{
		"app_if.spin2:4:error:",
		"#if is not a supported preprocessor directive",
		"#ifdef",
		"#ifndef",
	} {
		if !strings.Contains(r.Stderr, want) {
			t.Errorf("stderr lacks %q:\n%s", want, r.Stderr)
		}
	}
}

func TestBareElseifIsDiagnosedOnItsOwnLine(t *testing.T) {
	dir := testkit.Dir(t, testkit.Files{"app_elseif.spin2": "" +
		"PUB main()\n" + // line 1
		"  foo()\n" + // line 2
		"  repeat\n" + // line 3
		"\n" + // line 4
		"#ifdef SOMETHING\n" + // line 5
		"PRI foo()\n" + // line 6
		"  repeat\n" + // line 7
		"#elseif X\n" + // line 8, diagnosed here
		"PRI foo()\n" + // line 9
		"  repeat\n" + // line 10
		"#endif\n"}) // line 11
	r := testkit.Run(dir, "app_elseif.spin2")
	if r.Code != 1 {
		t.Errorf("exit code %d, want 1", r.Code)
	}
	for _, want := range []string{
		"app_elseif.spin2:8:error:",
		"#elseif is not a supported preprocessor directive",
		"#elseifdef",
		"#elseifndef",
	} {
		if !strings.Contains(r.Stderr, want) {
			t.Errorf("stderr lacks %q:\n%s", want, r.Stderr)
		}
	}
	// Taken as a bare #else it would have said nothing at all.
	if r.Stderr == "" {
		t.Error("nothing was reported")
	}
}

// The supported spellings compile cleanly: #ifdef / #elseifdef / #else /
// #endif with -D SYM, and #ifndef / #elseifndef.
func TestSupportedConditionalsCompile(t *testing.T) {
	dir := testkit.Dir(t, testkit.Files{
		"app_ok.spin2": "" +
			"PUB main()\n" +
			"  onlyDefinedWhenSymIsSet()\n" +
			"  repeat\n" +
			"\n" +
			"#ifdef SYM\n" +
			"PRI onlyDefinedWhenSymIsSet()\n" +
			"  repeat\n" +
			"#elseifdef OTHER\n" +
			"PRI onlyDefinedWhenSymIsSet()\n" +
			"  repeat\n" +
			"#else\n" +
			"PRI onlyDefinedWhenSymIsSet()\n" +
			"  repeat\n" +
			"#endif\n",
		"app_ok2.spin2": "" +
			"PUB main()\n" +
			"  onlyDefinedWhenSymIsSet()\n" +
			"  repeat\n" +
			"\n" +
			"#ifndef SYM\n" +
			"PRI onlyDefinedWhenSymIsSet()\n" +
			"  repeat\n" +
			"#elseifndef OTHER\n" +
			"PRI onlyDefinedWhenSymIsSet()\n" +
			"  repeat\n" +
			"#endif\n",
	})
	for _, args := range [][]string{{"-D", "SYM", "--", "app_ok.spin2"}, {"--", "app_ok2.spin2"}} {
		r := testkit.Run(dir, args...)
		if r.Code != 0 || strings.Contains(r.Stderr, "is not a supported preprocessor directive") {
			t.Errorf("%q: exit %d, stderr %q", args, r.Code, r.Stderr)
		}
	}
}

// '#else' and '#endif' match only as whole words: '#elsewhere, A, B' starts
// a CON enumeration at the constant ELSEWHERE, and is no '#else' followed
// by text.
func TestEnumerationNamedLikeADirective(t *testing.T) {
	dir := testkit.Dir(t, testkit.Files{"app_enum.spin2": "" +
		"CON\n" +
		"  elsewhere = 5\n" +
		"  endifx = 9\n" +
		"#elsewhere, alpha, beta\n" +
		"#endifx, gamma\n" +
		"\n" +
		"PUB main() | v\n" +
		"  v := alpha + beta + gamma\n" +
		"#ifdef NOPE\n" +
		"  v := 0\n" +
		"#else ' a comment after the directive\n" +
		"  v := 1\n" +
		"#endif' and one with no space\n"})
	r := testkit.Run(dir, "--", "app_enum.spin2")
	if r.Code != 0 || strings.Contains(r.Stderr, "Must be preceeded by") {
		t.Errorf("exit %d, stderr %q", r.Code, r.Stderr)
	}
}

func TestPreprocessorFailurePrintsItsDiagnosticsOnceAndNotTheSummary(t *testing.T) {
	dir := testkit.Dir(t, testkit.Files{
		"stray.spin2":   "#endif\n" + diagnosticsSource,
		"stopped.spin2": "#error stop here\n" + diagnosticsSource,
	})
	stray := testkit.Run(dir, "-q", "stray.spin2")
	if stray.Code != 1 {
		t.Errorf("stray: exit code %d, want 1", stray.Code)
	}
	if want := "stray.spin2:1:error:Must be preceeded by #IFDEF or #IFNDEF"; !strings.Contains(stray.Stderr, want) {
		t.Errorf("stray: stderr lacks %q:\n%s", want, stray.Stderr)
	}
	if strings.Contains(output(stray), "Preprocessing failed") {
		t.Errorf("stray: the summary was printed:\n%s", output(stray))
	}

	stopped := testkit.Run(dir, "-q", "stopped.spin2")
	if stopped.Code != 1 {
		t.Errorf("stopped: exit code %d, want 1", stopped.Code)
	}
	if want := "stopped.spin2:1:error:stop here"; !strings.Contains(stopped.Stderr, want) {
		t.Errorf("stopped: stderr lacks %q:\n%s", want, stopped.Stderr)
	}
	if strings.Contains(output(stopped), "Preprocessing stopped") {
		t.Errorf("stopped: the summary was printed:\n%s", output(stopped))
	}
	// Each is one line: the diagnostic, ending as the rest of the output.
	if want := "stray.spin2:1:error:Must be preceeded by #IFDEF or #IFNDEF\r\n"; stray.Stderr != want || stray.Stdout != "" {
		t.Errorf("stray: stdout %q, stderr %q, want nothing and %q", stray.Stdout, stray.Stderr, want)
	}
}

// A run that ends at the preprocessor does not say Aborted, and a run that
// ends after it, being asked to, says Done.
func TestPassPreprocessEndsAfterThePreprocessor(t *testing.T) {
	dir := testkit.Dir(t, testkit.Files{"ok.spin2": okSource, "bad.spin2": "#endif\n"})
	r := testkit.Run(dir, "--pass", "preprocess", "--", "ok.spin2")
	if r.Code != 0 || strings.Contains(output(r), "not implemented") || !strings.HasSuffix(r.Stdout, "pnut-fusion: Done\r\n") {
		t.Errorf("exit %d, output:\n%s", r.Code, output(r))
	}
	r = testkit.Run(dir, "-q", "--pass", "preprocess", "--", "ok.spin2")
	if r.Code != 0 || output(r) != "" {
		t.Errorf("-q: exit %d, output:\n%s", r.Code, output(r))
	}
	r = testkit.Run(dir, "--pass", "preprocess", "--", "bad.spin2")
	if r.Code != 1 || strings.Contains(r.Stdout, "Aborted") || strings.Contains(r.Stdout, "Done") {
		t.Errorf("failing: exit %d, stdout:\n%s", r.Code, r.Stdout)
	}
}

func TestIntermediateSourceAndReportsForEveryFile(t *testing.T) {
	dir := testkit.Dir(t, testkit.Files{
		"sub/top.spin2": "#define N 3\n#include \"../inc/one\"\nx = N\n",
		"inc/one.spin2": "#include \"two\"\n",
		"inc/two.spin2": "y = 2\n",
	})
	r := testkit.Run(dir, "-q", "-i", "--regression", "preproc", "--pass", "preprocess", "-I", "inc", "--", "sub/top.spin2")
	if r.Code != 0 {
		t.Fatalf("exit %d\n%s", r.Code, output(r))
	}
	read := func(name string) string {
		b, err := os.ReadFile(filepath.Join(dir, filepath.FromSlash(name)))
		if err != nil {
			t.Errorf("%s was not written: %v", name, err)
		}
		return string(b)
	}
	// The source's own files are next to it, and each included file's next to
	// where it was found, so with -I inc the included ones are in inc.
	if got, want := read("sub/top__pre.spin2"), "' #define N 3\n"+"' #include \"../inc/one\"\n"+
		"' #include \"two\"\n"+"y = 2\n"+"\n"+"\n"+"' x = N\n"+"x = 3\n"+"\n"; got != want {
		t.Errorf("sub/top__pre.spin2 = %q, want %q", got, want)
	}
	if got, want := read("inc/two__pre.spin2"), "y = 2\n\n"; got != want {
		t.Errorf("inc/two__pre.spin2 = %q, want %q", got, want)
	}
	if got := read("inc/one__pre.spin2"); !strings.HasPrefix(got, "' #include \"two\"\ny = 2\n") {
		t.Errorf("inc/one__pre.spin2 = %q", got)
	}
	for _, name := range []string{"sub/top.pre", "inc/one.pre", "inc/two.pre"} {
		report := read(name)
		if !strings.HasPrefix(report, "' Report for regression testing\n' Run: 03/04/2026\n#\n"+"' ---------------------------------------\n[000] ") ||
			!strings.HasSuffix(report, "\n' ---------------------------------------\n") {
			t.Errorf("%s = %q", name, report)
		}
	}
	// Without the options no report is written.
	other := testkit.Dir(t, testkit.Files{"ok.spin2": okSource})
	testkit.Run(other, "-q", "--pass", "preprocess", "--", "ok.spin2")
	for _, name := range []string{"ok.pre", "ok__pre.spin2"} {
		if _, err := os.Stat(filepath.Join(other, name)); err == nil {
			t.Errorf("%s was written without being asked for", name)
		}
	}
}

// A run that fails in the preprocessor leaves the reports of the files that
// had completed, and none for the file that failed.
func TestFailedRunKeepsTheReportsOfFilesThatCompleted(t *testing.T) {
	dir := testkit.Dir(t, testkit.Files{
		"top.spin2":  "#include \"good\"\n#include \"bad\"\n",
		"good.spin2": "x = 1\n",
		"bad.spin2":  "#endif\n",
	})
	r := testkit.Run(dir, "-q", "-i", "--regression", "preproc", "--pass", "preprocess", "--", "top.spin2")
	if r.Code != 1 || r.Stderr != "bad.spin2:1:error:Must be preceeded by #IFDEF or #IFNDEF\r\n" {
		t.Fatalf("exit %d, stderr %q", r.Code, r.Stderr)
	}
	for name, want := range map[string]bool{"good.pre": true, "good__pre.spin2": true, "bad.pre": false, "top.pre": false, "top__pre.spin2": false} {
		if _, err := os.Stat(filepath.Join(dir, name)); (err == nil) != want {
			t.Errorf("%s exists = %v, want %v", name, err == nil, want)
		}
	}
}

// What the predefined symbols are, from the command's own values.
func TestPredefinedSymbolsComeFromTheCommand(t *testing.T) {
	dir := testkit.Dir(t, testkit.Files{"p.spin2": "__VERSION__ __FILE__ __DATE__ __TIME__\n#ifdef __DEBUG__\ndbg\n#endif\n#ifdef __PNUT_FUSION__\nfusion\n#endif\n"})
	run := func(args ...string) string {
		r := testkit.Invocation{Dir: dir, Version: "9.8.7"}.Run(append(args, "-q", "-i", "--pass", "preprocess", "--", "p.spin2")...)
		if r.Code != 0 {
			t.Fatalf("exit %d\n%s", r.Code, output(r))
		}
		b, err := os.ReadFile(filepath.Join(dir, "p__pre.spin2"))
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	const head = "' __VERSION__ __FILE__ __DATE__ __TIME__\n9.8.7 p.spin2 2026-03-04 05:06\n' #ifdef __DEBUG__\n"
	if got, want := run(), head+"' #endif\n' #ifdef __PNUT_FUSION__\nfusion\n' #endif\n\n"; got != want {
		t.Errorf("without -d:\n%q\nwant\n%q", got, want)
	}
	if got, want := run("-d"), head+"dbg\n' #endif\n' #ifdef __PNUT_FUSION__\nfusion\n' #endif\n\n"; got != want {
		t.Errorf("with -d:\n%q\nwant\n%q", got, want)
	}
}

// readPre returns the preprocessed text the run of -i left for the file.
func readPre(t *testing.T, dir, name string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(dir, name))
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// A predefined name inside a longer word of a string is not substituted.
//
// Measured on pnut-ts 1.55.13: for byte "v__VERSION__x",0 the compile
// succeeds and the preprocessed text holds the line as written.
func TestAPredefinedNameInsideAStringWordIsLeftAlone(t *testing.T) {
	dir := testkit.Dir(t, testkit.Files{"top.spin2": "DAT\n  byte \"v__VERSION__x\",0\nPUB main()\n"})
	r := testkit.Run(dir, "-q", "-i", "-l", "--", "top.spin2")
	if r.Code != 0 || r.Stderr != "" {
		t.Fatalf("exit %d, stderr %q", r.Code, r.Stderr)
	}
	if pre := readPre(t, dir, "top__pre.spin2"); !strings.Contains(pre, "\n  byte \"v__VERSION__x\",0\n") {
		t.Errorf("the preprocessed text does not hold the line as written:\n%s", pre)
	}
}

// A value that holds quotes, substituted inside a string, ends the string
// early: "say MSG" with MSG as "hi" is the strings "say " and "", and the
// empty one is refused.
//
// Measured on pnut-ts 1.55.13: the preprocessed text holds byte "say "hi"",0
// and the compile ends with "top.spin2:3:error:Empty string (m021)".
func TestAQuotedValueSubstitutedInsideAStringLeavesAnEmptyString(t *testing.T) {
	dir := testkit.Dir(t, testkit.Files{"top.spin2": "#define MSG \"hi\"\nDAT\n  byte \"say MSG\",0\nPUB main()\n"})
	r := testkit.Run(dir, "-q", "-i", "-l", "--", "top.spin2")
	if r.Code != 1 || r.Stderr != "top.spin2:3:error:Empty string (m021)\r\n" {
		t.Errorf("exit %d, stderr %q", r.Code, r.Stderr)
	}
	if pre := readPre(t, dir, "top__pre.spin2"); !strings.Contains(pre, "\n  byte \"say \"hi\"\",0\n") {
		t.Errorf("the preprocessed text does not hold the substituted line:\n%s", pre)
	}
}

// The command-line symbols reach the preprocessor, upper-cased by the
// command, and a file's export reaches the objects read after it, but not the
// files it includes.
func TestDefineUndefineAndExportReachThePreprocessor(t *testing.T) {
	dir := testkit.Dir(t, testkit.Files{
		"top.spin2":   "#ifdef FROM_D\nCON D_SEEN = 1\n#endif\n#pragma exportdef LATER\n#pragma exportdef BLOCKED\n#include \"inc\"\nOBJ\n  o : \"child\"\nPUB main()\n",
		"inc.spin2":   "#ifdef LATER\nCON INCLUDE_SAW_LATER = 1\n#endif\n",
		"child.spin2": "#ifdef LATER\nCON LATER_SEEN = 1\n#endif\n#ifdef BLOCKED\nCON BLOCKED_SEEN = 1\n#endif\nPUB p()\n",
	})
	r := testkit.Run(dir, "-q", "-i", "-D", "from_d", "-U", "blocked", "--", "top.spin2")
	if r.Code != 0 {
		t.Fatalf("exit %d\n%s", r.Code, output(r))
	}
	read := func(name string) string {
		b, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	top, child := read("top__pre.spin2"), read("child__pre.spin2")
	for _, want := range []string{
		"' NOTE: FROM_D provided on command line using -D FROM_D\nCON D_SEEN = 1\n",
		"' NOTE: #pragma exportdef BLOCKED prevented by command line \"-U BLOCKED\"\n",
		"' #include \"inc\"\n' #ifdef LATER\n' #endif\n",
	} {
		if !strings.Contains(top, want) {
			t.Errorf("top__pre.spin2 lacks %q:\n%s", want, top)
		}
	}
	if want := "' NOTE: LATER provided by #pragma exportdef LATER\nCON LATER_SEEN = 1\n"; !strings.Contains(child, want) {
		t.Errorf("child__pre.spin2 lacks %q:\n%s", want, child)
	}
	if strings.Contains(child, "BLOCKED_SEEN = 1") {
		t.Errorf("a symbol blocked with -U was exported:\n%s", child)
	}
}

// How pnut-ts 1.55.13 reads the encodings, as the intermediate
// source it writes for each. A byte order mark of UTF-8 or of UTF-16 in either
// order is dropped, and the {Spin2_v46} tag under it is read. A NUL that no
// mark or UTF-16 text explains stops the run, at the line it is on.
func TestEncodingsAsPNutTSReadsThem(t *testing.T) {
	const src = "{Spin2_v46}\nPUB main()\n  repeat\n"
	utf16 := func(units []rune, order func(rune) []byte) string {
		var b []byte
		for _, u := range units {
			b = append(b, order(u)...)
		}
		return string(b)
	}
	le := func(u rune) []byte { return []byte{byte(u), byte(u >> 8)} }
	be := func(u rune) []byte { return []byte{byte(u >> 8), byte(u)} }

	var plain []rune
	for _, c := range src {
		plain = append(plain, c)
	}
	const want = "PUB main()\n  repeat\n\n"

	for _, tc := range []struct {
		name, content, want string
	}{
		// bom.spin2: the byte order mark of UTF-8, which is dropped.
		{"bom", "\xEF\xBB\xBF" + src, want},
		// be.spin2: FE FF then the text in big-endian units.
		{"be", "\xFE\xFF" + utf16(plain, be), want},
		// le.spin2: UTF-16LE with no byte order mark is read as it is meant.
		{"le", utf16(plain, le), want},
		// A byte order mark in front is dropped.
		{"lebom", "\xFF\xFE" + utf16(plain, le), want},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := testkit.Dir(t, testkit.Files{tc.name + ".spin2": tc.content})
			r := testkit.Run(dir, "-q", "-i", "--pass", "preprocess", "--", tc.name+".spin2")
			if r.Code != 0 {
				t.Fatalf("exit %d\n%s", r.Code, output(r))
			}
			b, err := os.ReadFile(filepath.Join(dir, tc.name+"__pre.spin2"))
			if err != nil {
				t.Fatal(err)
			}
			if string(b) != tc.want {
				t.Errorf("intermediate source = %q, want %q", b, tc.want)
			}
		})
	}
}

// A stray NUL in an 8-bit source is reported at its own line, and the run
// writes nothing for the file.
func TestAStrayNULStopsTheRun(t *testing.T) {
	dir := testkit.Dir(t, testkit.Files{"nul.spin2": "{Spin2_v46}\nPUB main()\n  repeat\n\x00"})
	r := testkit.Run(dir, "-q", "-i", "--pass", "preprocess", "--", "nul.spin2")
	if r.Code != 1 || r.Stderr != "nul.spin2:4:error:File contains NUL bytes at line 4\r\n" {
		t.Errorf("exit %d, stderr %q", r.Code, r.Stderr)
	}
	if _, err := os.Stat(filepath.Join(dir, "nul__pre.spin2")); err == nil {
		t.Error("an intermediate source was written for the file that failed")
	}
}
