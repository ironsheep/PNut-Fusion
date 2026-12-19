package cli_test

import (
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"testing"

	"github.com/ironsheep/PNut-Fusion/internal/testkit"
)

// okSource is a program pnut-ts compiles without error.
const okSource = "PUB main()\n  repeat\n"

// TestLineEndings checks the line endings of both kinds of message.
// Measured on pnut-ts 1.55.13 (od -c; here as JavaScript string escapes):
//
//	pnut-ts -v ok.spin2 stdout: "pnut-ts: Verbose output is enabled\r\n
//	  pnut-ts: * Propeller Spin2/PASM2 Compiler ...\r\n ...
//	  pnut-ts: Verbose- Working with file [ok.spin2]\r\n\r\n
//	  pnut-ts: Verbose- ext dir [...]\r\n ... pnut-ts: Verbose- wkg dir [.]\r\n\r\n
//	  pnut-ts: Verbose- Node version: v22.23.2\r\n ...
//	  pnut-ts: Wrote ok.bin (6292 bytes)\r\npnut-ts: Done\r\n", exit 0
//	pnut-ts --bogus stderr: "PNut-TS: error: unknown option '--bogus'\n"
//	pnut-ts --bogus stdout: "\r\n  (See --help for available options)\n\r\n"
//
// Lines about the run end with CRLF, the commander report with LF, and
// the pointer to --help is framed by CRLFs.
func TestLineEndings(t *testing.T) {
	dir := testkit.Dir(t, testkit.Files{"ok.spin2": okSource})

	r := testkit.Invocation{Dir: dir, Version: "1.2.3"}.Run("-v", "ok.spin2")
	want := "pnuts: Verbose output is enabled\r\n" +
		bannerOut +
		"pnuts: * pnuts -v ok.spin2\r\n" +
		"pnuts: Verbose- Working with file [ok.spin2]\r\n" +
		"\r\n" +
		"pnuts: Verbose- wkg dir [.] (searched 1st for OBJ and FILE)\r\n" +
		"pnuts: Verbose- lib dir [" + filepath.Join(dir, "lib") + "] (searched 2nd for OBJ and FILE)\r\n" +
		"pnuts: Verbose- inc dir [] (searched 3rd for OBJ and FILE, 1st for #include)\r\n" +
		"pnuts: Verbose- cache dir [" + filepath.Join(dir, ".pnut-fusion-cache") + "] (object cache off)\r\n" +
		"\r\n" +
		"pnuts: Verbose- " + runtimeEmbeddedLine(t) + "\r\n" +
		"pnuts: Verbose- Go version: " + runtime.Version() + "\r\n" +
		"pnuts: Verbose- Compiling file [ok.spin2]\r\n" +
		"pnuts: Wrote ok.bin (6292 bytes)\r\n" +
		"pnuts: Done\r\n"
	if r.Stdout != want {
		t.Errorf("-v ok.spin2: stdout\n%q\nwant\n%q", r.Stdout, want)
	}
	if r.Stderr != "" || r.Code != 0 {
		t.Errorf("-v ok.spin2: exit %d, stderr %q", r.Code, r.Stderr)
	}

	r = testkit.Run(dir, "--bogus")
	if r.Stderr != "pnuts: error: unknown option '--bogus'\n" || r.Stdout != usageHint || r.Code != 1 {
		t.Errorf("--bogus: exit %d, stdout %q, stderr %q", r.Code, r.Stdout, r.Stderr)
	}
}

// runtimeEmbeddedLine is the verbose line that names the embedded runtime,
// with the versions read from the headers of the committed runtime sources.
func runtimeEmbeddedLine(t *testing.T) string {
	t.Helper()
	version := func(file string) string {
		src, err := os.ReadFile(filepath.Join("..", "p2", "ext", file))
		if err != nil {
			t.Fatal(err)
		}
		m := regexp.MustCompile(`(?m)^'\*.* - (v\d+) - \d{4}\.\d{2}\.\d{2}`).FindSubmatch(src)
		if m == nil {
			t.Fatalf("%s has no version in its header", file)
		}
		return string(m[1])
	}
	return "runtime embedded: interpreter " + version("Spin2_interpreter.spin2") +
		", debugger " + version("Spin2_debugger.spin2") + ", flash loader, clock setter"
}

// TestVerboseRuntime checks that -v names the embedded runtime, once, with
// the versions of the committed sources, in the folder block.
func TestVerboseRuntime(t *testing.T) {
	dir := testkit.Dir(t, testkit.Files{"ok.spin2": okSource})
	r := testkit.Run(dir, "-v", "-q", "ok.spin2")
	line := "pnuts: Verbose- " + runtimeEmbeddedLine(t) + "\r\n"
	if strings.Count(r.Stdout, line) != 1 {
		t.Errorf("stdout lacks %q exactly once:\n%s", line, r.Stdout)
	}
	if strings.Count(r.Stdout, "runtime embedded:") != 1 {
		t.Errorf("stdout has more than one runtime line:\n%s", r.Stdout)
	}
	// Without -v the block is not written.
	if r = testkit.Run(dir, "-q", "ok.spin2"); strings.Contains(r.Stdout, "runtime embedded") {
		t.Errorf("runtime line without -v:\n%s", r.Stdout)
	}
}

// TestVerboseFolders checks the folder lines: the working folder is the
// source's folder as typed, include folders are absolute and only those
// that exist, and the cache folder is shown whether the cache is on or off.
func TestVerboseFolders(t *testing.T) {
	dir := testkit.Dir(t, testkit.Files{"src/ok.spin2": okSource, "inc/x.spin2": okSource, "more/y.spin2": okSource})
	r := testkit.Run(dir, "-v", "-q", "-C", "--cache-dir", "cc", "-I", "inc", "missing", "more", "--", "src/ok.spin2")
	for _, line := range []string{
		"pnuts: Verbose- wkg dir [src] (searched 1st for OBJ and FILE)\r\n",
		"pnuts: Verbose- inc dir [" + filepath.Join(dir, "inc") + "," + filepath.Join(dir, "more") + "] (searched 3rd for OBJ and FILE, 1st for #include)\r\n",
		"pnuts: Verbose- cache dir [" + filepath.Join(dir, "cc") + "] (object cache on)\r\n",
	} {
		if !strings.Contains(r.Stdout, line) {
			t.Errorf("stdout lacks %q:\n%s", line, r.Stdout)
		}
	}

	// A P1 compile searches the working folder first and the source's own
	// last, and has no library folder.
	r = testkit.Run(dir, "-v", "-q", "-p1", "-I", "inc", "--", "src/ok.spin2")
	folders := "pnuts: Verbose- wkg dir [" + dir + "] (searched 1st for OBJ, FILE and #include)\r\n" +
		"pnuts: Verbose- inc dir [" + filepath.Join(dir, "inc") + "] (searched 2nd for OBJ, FILE and #include)\r\n" +
		"pnuts: Verbose- src dir [src] (searched 3rd for OBJ, FILE and #include)\r\n" +
		"pnuts: Verbose- cache dir ["
	if !strings.Contains(r.Stdout, folders) {
		t.Errorf("-p1: stdout lacks %q:\n%s", folders, r.Stdout)
	}

	// With no source, the working folder is the absolute working directory.
	// Measured on pnut-ts 1.55.13: "-v -- '' -h" (an empty file name, and
	// -h as an operand) printed the folder block with "wkg dir [<cwd>]"
	// and no echo, Done or error, and exited 0.
	r = testkit.Run(dir, "-v", "--", "", "-h")
	line := "pnuts: Verbose- wkg dir [" + dir + "] (searched 1st for OBJ and FILE)\r\n"
	if r.Code != 0 || !strings.Contains(r.Stdout, line) || r.Stderr != "" ||
		strings.Contains(r.Stdout, "Done") || strings.Contains(r.Stdout, "* pnuts") {
		t.Errorf("an empty file name and -h: exit %d, stdout %q, stderr %q", r.Code, r.Stdout, r.Stderr)
	}

	// An empty file name with nothing else is a missing file name; the
	// dump shows it. Measured: "arguments: [ '', [length]: 1 ]",
	// "options: { verbose: true, filename: '' }", ERROR- Missing filename
	// argument, Aborted!, exit 1.
	r = testkit.Run(dir, "-v", "--", "")
	if r.Code != 1 || r.Stderr != "pnuts: ERROR- Missing filename argument\r\n" ||
		!strings.Contains(r.Stdout, "arguments: [ '', [length]: 1 ]\n") ||
		!strings.Contains(r.Stdout, "options: { verbose: true, filename: '' }\n") {
		t.Errorf("an empty file name: exit %d, stdout %q, stderr %q", r.Code, r.Stdout, r.Stderr)
	}
}

// TestQuiet checks what -q suppresses: the banner, the echo of the
// command line, and Done or Aborted!. Verbose output and the DEBUG notice
// still appear. Measured on pnut-ts 1.55.13: "-q -v -- ok.spin2" printed
// "Verbose output is enabled" and every verbose line but no banner, echo
// or Done; "-d -q -- nothere.spin2" printed "Compiling with DEBUG".
func TestQuiet(t *testing.T) {
	dir := testkit.Dir(t, testkit.Files{"ok.spin2": okSource})

	r := testkit.Run(dir, "-q", "-d", "--", "nothere.spin2")
	if r.Stdout != "pnuts: Compiling with DEBUG\r\n" || r.Code != 1 ||
		r.Stderr != "pnuts: ERROR- File [nothere.spin2] does not exist or is not a .spin2 file!\r\n" {
		t.Errorf("-q -d nothere.spin2: exit %d, stdout %q, stderr %q", r.Code, r.Stdout, r.Stderr)
	}

	r = testkit.Run(dir, "-q", "-v", "--", "ok.spin2")
	if !strings.HasPrefix(r.Stdout, "pnuts: Verbose output is enabled\r\npnuts: Verbose- Working with file [ok.spin2]\r\n") ||
		strings.Contains(r.Stdout, "* Propeller") || strings.Contains(r.Stdout, "* pnuts") {
		t.Errorf("-q -v ok.spin2: stdout %q", r.Stdout)
	}

	r = testkit.Run(dir, "--", "nothere.spin2")
	if !strings.HasSuffix(r.Stdout, "pnuts: * pnuts -- nothere.spin2\r\npnuts: Aborted!\r\n") {
		t.Errorf("without -q: stdout %q", r.Stdout)
	}
	r = testkit.Run(dir, "-q", "--", "nothere.spin2")
	if r.Stdout != "" {
		t.Errorf("-q: stdout %q, want none", r.Stdout)
	}
}

// TestSymbolChecks checks the -D and -U values. Measured on pnut-ts
// 1.55.13 with `-v -D A=1 -D 1X -D "" -U b-c -- ok.spin2` (and a stale
// ok.bin present): stdout "Verbose- * Def [A=1,1X,]", "Verbose- * Undef
// [b-c]", "Verbose- Working with file [ok.spin2]", "Aborted!", "Verbose- *
// Build failed, removing ok.bin"; stderr the four errors below; exit 1.
func TestSymbolChecks(t *testing.T) {
	dir := testkit.Dir(t, testkit.Files{"ok.spin2": okSource, "ok.bin": "stale"})
	r := testkit.Run(dir, "-v", "-D", "A=1", "-D", "1X", "-D", "", "-U", "b-c", "--", "ok.spin2")
	wantErr := "pnuts: ERROR- -D A=1 is not supported; -D takes a presence-only symbol name (use -D A)\r\n" +
		"pnuts: ERROR- -D 1X is not a valid preprocessor symbol name\r\n" +
		"pnuts: ERROR- -D \"\" is not a valid preprocessor symbol name\r\n" +
		"pnuts: ERROR- -U b-c is not a valid preprocessor symbol name\r\n"
	if r.Stderr != wantErr || r.Code != 1 {
		t.Errorf("exit %d, stderr\n%q\nwant\n%q", r.Code, r.Stderr, wantErr)
	}
	wantOut := "pnuts: Verbose- * Def [A=1,1X,]\r\n" +
		"pnuts: Verbose- * Undef [b-c]\r\n" +
		"pnuts: Verbose- Working with file [ok.spin2]\r\n" +
		"pnuts: Aborted!\r\n" +
		"pnuts: Verbose- * Build failed, removing ok.bin\r\n"
	if !strings.HasSuffix(r.Stdout, wantOut) {
		t.Errorf("stdout\n%q\nwant it to end\n%q", r.Stdout, wantOut)
	}
	if _, err := os.Stat(filepath.Join(dir, "ok.bin")); err == nil {
		t.Error("the stale ok.bin survived the failed build")
	}

	r = testkit.Run(dir, "-q", "-D", "sym_2", "-U", "_x", "--", "ok.spin2")
	if r.Stderr != "" || r.Code != 0 {
		t.Errorf("valid symbols: exit %d, stderr %q", r.Code, r.Stderr)
	}
}

// TestSourceChoice checks how the source file is found among the
// arguments.
func TestSourceChoice(t *testing.T) {
	files := testkit.Files{"ok.spin2": okSource, "a.spin2": okSource, "b.spin2": okSource, "bare.spin2": okSource, "settings.json": "{}\n"}
	moreThanOne := "pnuts: ERROR- Compiling more than one .spin2 files at a time, not supported!\r\n"
	for _, tc := range []struct {
		name     string
		args     []string
		stderr   string
		stdout   string // a line stdout must hold, when not empty
		observed string
	}{
		{"a file swallowed by -D is found", []string{"-v", "-D", "A", "ok.spin2"}, "",
			"Verbose- * Def [A,ok.spin2]", "Def [A,ok.spin2], Working with file [ok.spin2], Wrote ok.bin, Done"},
		{"a file swallowed by -U is found", []string{"-v", "-U", "A", "ok.spin2"}, "",
			"Verbose- Working with file [ok.spin2]", "the same as -D"},
		{"an attached value does not swallow", []string{"-q", "-DA", "B", "ok.spin2"}, moreThanOne, "",
			"ERROR- Compiling more than one .spin2 files at a time, not supported!"},
		{"two files after a list option", []string{"-q", "-D", "X", "a.spin2", "b.spin2"}, moreThanOne, "",
			"ERROR- Compiling more than one .spin2 files at a time, not supported!"},
		{"two operands", []string{"-q", "x.spin2", "y"}, moreThanOne, "",
			"ERROR- Compiling more than one .spin2 files at a time, not supported!"},
		{"an empty first operand gives way to a Spin file", []string{"-v", "", "ok.spin2"}, "",
			"Verbose- Working with file [ok.spin2]", "the ['', file.spin2] form an editor may pass compiles"},
		{"a name without extension", []string{"-v", "--", "bare"}, "",
			"Verbose- Resolved [bare] to [bare.spin2]", "Resolved [bare] to [bare.spin2]"},
		{"a .json file is not a source", []string{"-q", "settings.json"},
			"pnuts: ERROR- Missing filename argument\r\n", "", "ERROR- Missing filename argument"},
		{"an existing file that is not .spin2", []string{"-q", "settings.json.txt"},
			"pnuts: ERROR- File [settings.json.txt] does not exist or is not a .spin2 file!\r\n", "",
			"File [...] does not exist or is not a .spin2 file!"},
		// Earlier PNut-TS releases, run as "pnut-ts -q -o ok.spin2", took
		// -o's value as the source and wrote the binary over it. PNut-TS
		// 1.55.13 reports a missing file name. The value of -o is not
		// searched for the source.
		{"-o's value is not the source", []string{"-q", "-o", "ok.spin2"},
			"pnuts: ERROR- Missing filename argument\r\n", "",
			"pnut-ts: ERROR- Missing filename argument"},
		{"-o naming the source is refused", []string{"-q", "-o", "ok.spin2", "ok.spin2"},
			"pnuts: ERROR- Output file [ok.spin2] would overwrite the source\r\n", "",
			"pnut-ts: ERROR- Output file [ok.spin2] would overwrite the source"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := testkit.Dir(t, files)
			r := testkit.Run(dir, tc.args...)
			// A run with no error compiles, and exits 0.
			wantCode := 0
			if tc.stderr != "" {
				wantCode = 1
			}
			if r.Code != wantCode || r.Stderr != tc.stderr {
				t.Errorf("Run(%q): exit %d, stderr %q, want exit %d, %q (pnut-ts: %s)", tc.args, r.Code, r.Stderr, wantCode, tc.stderr, tc.observed)
			}
			if tc.stdout != "" && !strings.Contains(r.Stdout, "pnuts: "+tc.stdout+"\r\n") {
				t.Errorf("Run(%q): stdout lacks %q:\n%s", tc.args, tc.stdout, r.Stdout)
			}
			if got, _ := os.ReadFile(filepath.Join(dir, "ok.spin2")); string(got) != okSource {
				t.Errorf("Run(%q) changed ok.spin2 to %q", tc.args, got)
			}
		})
	}
}

// An output file that is the source is refused, with nothing written, exit 1,
// and the name -o was given as it was typed. Measured on pnut-ts 1.55.13 with
// "pnut-ts -q -o NAME sub/x.spin2": the output of -o is relative to the folder
// of the source, so "x.spin2" there is the source, and so is a name that goes
// round to it.
func TestOutputNamedLikeTheSourceIsRefused(t *testing.T) {
	for _, tc := range []struct {
		name, out string
		args      []string
		source    string
	}{
		{"as typed", "x.spin2", nil, "sub/x.spin2"},
		{"with a dot folder, as typed", "./x.spin2", nil, "sub/x.spin2"},
		{"with a path that goes round, as typed", "sub/../x.spin2", nil, "sub/x.spin2"},
		{"beside the source, with -a", "x.spin2", []string{"-a"}, "x.spin2"},
		{"in the folder of the source, as typed", "./x.spin2", nil, "x.spin2"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := testkit.Dir(t, testkit.Files{"sub/x.spin2": okSource, "x.spin2": okSource})
			args := append(append([]string{"-q"}, tc.args...), "-o", tc.out, tc.source)
			r := testkit.Run(dir, args...)
			want := "pnuts: ERROR- Output file [" + tc.out + "] would overwrite the source\r\n"
			if r.Code != 1 || r.Stderr != want {
				t.Errorf("exit %d, stderr %q, want exit 1, %q", r.Code, r.Stderr, want)
			}
			for _, name := range []string{"sub/x.spin2", "x.spin2"} {
				if got, _ := os.ReadFile(filepath.Join(dir, name)); string(got) != okSource {
					t.Errorf("%s was changed to %q", name, got)
				}
			}
		})
	}
}

// TestModeLines checks the verbose lines that list the --regression,
// --log and --pass choices, in their fixed order. Measured on pnut-ts
// 1.55.13 with "--regression resolver preproc --log all preproc --pass
// con-block preprocess" (its element report aside).
func TestModeLines(t *testing.T) {
	dir := testkit.Dir(t, testkit.Files{"ok.spin2": okSource})
	r := testkit.Run(dir, "-v", "-q", "-a", "-o", "x.bin", "--regression", "resolver", "preproc",
		"--log", "all", "preproc", "--pass", "con-block", "preprocess", "--", "ok.spin2")
	want := "pnuts: Verbose output is enabled\r\n" +
		"pnuts: Verbose- Writing .binary suffix binary files\r\n" +
		"pnuts: Verbose- MODE: Regression Testing- Gen Reports:\r\n" +
		"pnuts: Verbose-   preProcessor Report\r\n" +
		"pnuts: Verbose-   resolver Report\r\n" +
		"pnuts: Verbose- MODE: Logging:\r\n" +
		"pnuts: Verbose-   Outline\r\n" +
		"pnuts: Verbose-   Distiller\r\n" +
		"pnuts: Verbose-   Elementizer\r\n" +
		"pnuts: Verbose-   Parser\r\n" +
		"pnuts: Verbose-   Compile\r\n" +
		"pnuts: Verbose-   Resolver\r\n" +
		"pnuts: Verbose-   PreProcessor\r\n" +
		"pnuts: Verbose- MODE: End after:\r\n" +
		"pnuts: Verbose-   PreProcessing\r\n" +
		"pnuts: Verbose-   ConBlocks\r\n" +
		"pnuts: Verbose- * Override output filename, now [x.bin]\r\n" +
		"pnuts: Verbose- Working with file [ok.spin2]\r\n"
	if !strings.HasPrefix(r.Stdout, want) {
		t.Errorf("stdout\n%q\nwant it to start\n%q", r.Stdout, want)
	}

	r = testkit.Run(dir, "-v", "-q", "--log", "all", "--", "ok.spin2")
	if strings.Contains(r.Stdout, "PreProcessor") {
		t.Errorf("--log all named the preprocessor:\n%s", r.Stdout)
	}
}

// TestArgumentDump checks the -v dump when no source is given: the
// operands, our own arguments and the options set, as Node's util.inspect
// writes them, with LF line endings. pnut-ts's "combArguments" also held
// Node's own two arguments, which this command does not have.
func TestArgumentDump(t *testing.T) {
	r := testkit.Run(t.TempDir(), "-v")
	want := "arguments: [ [length]: 0 ]\n" +
		"combArguments: [ '-v', [length]: 1 ]\n" +
		"options: { verbose: true, filename: undefined }\n" +
		"pnuts: Aborted!\r\n"
	if !strings.HasSuffix(r.Stdout, want) {
		t.Errorf("stdout\n%q\nwant it to end\n%q", r.Stdout, want)
	}

	r = testkit.Run(t.TempDir(), "-v", "-D", "A", "-D", "B", "--pass", "con-block", "--cache-dir=it's")
	want = "arguments: [ [length]: 0 ]\n" +
		"combArguments: [\n  '-v',\n  '-D',\n  'A',\n  '-D',\n  'B',\n  '--pass',\n  'con-block',\n  \"--cache-dir=it's\",\n  [length]: 8\n]\n" +
		"options: {\n  verbose: true,\n  Define: [ 'A', 'B', [length]: 2 ],\n  cacheDir: \"it's\",\n  pass: [ 'con-block', [length]: 1 ],\n  filename: undefined\n}\n"
	if !strings.Contains(r.Stdout, want) {
		t.Errorf("stdout\n%q\nwant it to hold\n%q", r.Stdout, want)
	}
}

// TestFailedBuildKeepsUpperCaseSource checks the cleanup after a failed
// build of an upper-case source: PNut-TS 1.55.13 run as "pnut-ts -q -l
// Bad.SPIN2" on a source with an error removes the stale outputs and keeps
// Bad.SPIN2. Here the same happens.
func TestFailedBuildKeepsUpperCaseSource(t *testing.T) {
	const bad = "CON\n  X = \n"
	dir := testkit.Dir(t, testkit.Files{"Bad.SPIN2": bad, "Bad.bin": "stale", "Bad.lst": "stale"})
	r := testkit.Run(dir, "-q", "-l", "Bad.SPIN2")
	if r.Code != 1 {
		t.Errorf("exit %d, want 1", r.Code)
	}
	if got, err := os.ReadFile(filepath.Join(dir, "Bad.SPIN2")); err != nil || string(got) != bad {
		t.Errorf("Bad.SPIN2: %q, %v; want it unchanged", got, err)
	}
	for _, name := range []string{"Bad.bin", "Bad.lst"} {
		if _, err := os.Stat(filepath.Join(dir, name)); err == nil {
			t.Errorf("%s survived the failed build", name)
		}
	}
}
