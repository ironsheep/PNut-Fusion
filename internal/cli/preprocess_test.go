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

// The command-line symbols reach the preprocessor, upper-cased by the
// command, and a file's export reaches the files read after it.
func TestDefineUndefineAndExportReachThePreprocessor(t *testing.T) {
	dir := testkit.Dir(t, testkit.Files{
		"top.spin2": "#ifdef FROM_D\nd\n#endif\n#pragma exportdef LATER\n#pragma exportdef BLOCKED\n#include \"inc\"\n",
		"inc.spin2": "#ifdef LATER\nlater\n#endif\n#ifdef BLOCKED\nblocked\n#endif\n",
	})
	r := testkit.Run(dir, "-q", "-i", "-D", "from_d", "-U", "blocked", "--pass", "preprocess", "--", "top.spin2")
	if r.Code != 0 {
		t.Fatalf("exit %d\n%s", r.Code, output(r))
	}
	b, err := os.ReadFile(filepath.Join(dir, "top__pre.spin2"))
	if err != nil {
		t.Fatal(err)
	}
	got := string(b)
	for _, want := range []string{
		"' NOTE: FROM_D provided on command line using -D FROM_D\nd\n",
		"' NOTE: #pragma EXPORTDEF BLOCKED prevented by command line \"-U BLOCKED\"\n",
		"' NOTE: LATER provided on command line using -D LATER\nlater\n",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("top__pre.spin2 lacks %q:\n%s", want, got)
		}
	}
	if strings.Contains(got, "\nblocked\n") {
		t.Errorf("a symbol blocked with -U was exported:\n%s", got)
	}
}

// S6 and S7: how pnut-ts 1.55.12 reads the encodings it does not recognise,
// as the intermediate source it writes for each (bytes shown in hex), kept
// until its owner rules. Later stages then fail on the first line of the
// first three with "<file>:1:error:Unrecognized character".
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
	// nul.spin2: 33 bytes, one of them a NUL; read as UTF-16LE, the odd
	// byte dropped, one line of characters that are not Spin.
	nulWant := string([]rune{0x537B, 0x6970, 0x326E, 0x765F, 0x3634, 0x0A7D, 0x5550, 0x2042, 0x616D, 0x6E69, 0x2928, 0x200A, 0x7220, 0x7065, 0x6165, 0x0A74}) + "\n"
	// be.spin2: FE FF then the text in big-endian units, read little-endian.
	beWant := string([]rune{0xFFFE, 0x7B00, 0x5300, 0x7000, 0x6900, 0x6E00, 0x3200, 0x5F00, 0x7600, 0x3400, 0x3600, 0x7D00, 0x0A00,
		0x5000, 0x5500, 0x4200, 0x2000, 0x6D00, 0x6100, 0x6900, 0x6E00, 0x2800, 0x2900, 0x0A00,
		0x2000, 0x2000, 0x7200, 0x6500, 0x7000, 0x6500, 0x6100, 0x7400, 0x0A00}) + "\n"

	for _, tc := range []struct {
		name, content, want string
	}{
		// bom.spin2: the byte order mark of UTF-8 is three characters, and
		// they make the first line code, so the {Spin2_v46} tag is not read.
		// pnut-ts wrote c3 af c2 bb c2 bf 7b 53 70 69 6e 32 5f 76 34 36 7d 0a ...
		{"bom", "\xEF\xBB\xBF" + src, "\U000000EF\U000000BB\U000000BF{Spin2_v46}\nPUB main()\n  repeat\n\n"},
		{"nul", src + "\x00", nulWant},
		{"be", "\xFE\xFF" + utf16(plain, be), beWant},
		// le.spin2: UTF-16LE with no byte order mark is read as it is meant.
		{"le", utf16(plain, le), "PUB main()\n  repeat\n\n"},
		// A byte order mark in front is dropped.
		{"lebom", "\xFF\xFE" + utf16(plain, le), "PUB main()\n  repeat\n\n"},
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
