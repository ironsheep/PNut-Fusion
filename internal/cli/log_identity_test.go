package cli_test

import (
	"bytes"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/ironsheep/PNut-Fusion/internal/testkit"
)

// These cases follow PNut-TS's CLI-tests/pnut-ts-cli-log-regression-identity.test.ts:
// the developer options --log, --regression and -v only report on a compile,
// and must never change it. Each fixture is compiled with no developer option
// and then once per --log choice, once per --regression choice, once with both
// --regression choices together, and once with -v. Every run must exit 0 and
// leave .bin, .obj, .lst and .map files byte-identical to the compile without
// the option. What the log or report says is not examined here.
//
// --regression has two choices, not PNut-TS's three: the elementizer report
// is not offered.

var (
	logChoices        = []string{"all", "outline", "compiler", "elementizer", "parser", "distiller", "preproc", "resolver"}
	regressionChoices = []string{"resolver", "preproc"}
	outputExtensions  = []string{".bin", ".obj", ".lst", ".map"}
	// baseOptions ask for every output the identity compares.
	baseOptions = []string{"-l", "-O", "-m"}
)

// logFixture is a corpus file that is compiled with the developer options,
// and the files its program pulls in.
type logFixture struct {
	dir  string // under testdata/p2
	main string
	// companions are the object files the main file names.
	companions []string
}

var logFixtures = []logFixture{
	{"CON-tests", "Snippet_001.spin2", nil},
	{"DAT-PASM-tests", "blink_pasm.spin2", nil},
	{"SPIN-tests", "spin_test1.spin2", nil},
	{"SPIN-tests", "spin_test4_parent.spin2", []string{"spin_test4_child.spin2"}},
	{"OBJ-tests", "spin_test10.spin2", []string{"spin_test10_child.spin2"}},
	{"DBG-tests", "debug_test_001.spin2", nil},
	{"PREPROC-tests", "ppokDefineMulti.spin2", nil},
	{"PREPROC-tests", "condCode.spin2", nil},
}

// stage copies the fixture's files into a folder of their own.
func (f logFixture) stage(t *testing.T) string {
	return testkit.StageFiles(t, "p2/"+f.dir, append([]string{f.main}, f.companions...)...)
}

// outputSet is the bytes of the outputs a compile left, by extension.
type outputSet map[string][]byte

var generatedLine = regexp.MustCompile(`(?m)^Generated: .*$`)

// compileCollect compiles the fixture in dir with the base options and extra,
// after removing every output an earlier compile left, and returns the run and
// what it left.
func compileCollect(t *testing.T, dir, main string, extra ...string) (testkit.Result, outputSet) {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		if slices.Contains(outputExtensions, filepath.Ext(e.Name())) {
			if err := os.Remove(filepath.Join(dir, e.Name())); err != nil {
				t.Fatal(err)
			}
		}
	}
	args := slices.Concat([]string{main}, baseOptions, extra)
	r := testkit.Run(dir, args...)
	out := outputSet{}
	base := strings.TrimSuffix(main, ".spin2")
	for _, ext := range outputExtensions {
		data, err := os.ReadFile(filepath.Join(dir, base+ext))
		if err != nil {
			continue
		}
		if ext == ".map" {
			// The header carries the compile time, the one field two compiles may differ in.
			data = generatedLine.ReplaceAll(data, []byte("Generated: <masked>"))
		}
		out[ext] = data
	}
	return r, out
}

// identicalOutputs requires got to hold the same files as want, byte for byte.
func identicalOutputs(t *testing.T, got, want outputSet) {
	t.Helper()
	for _, ext := range outputExtensions {
		g, gok := got[ext]
		w, wok := want[ext]
		switch {
		case gok != wok:
			t.Errorf("%s: written %t, reference compile wrote it %t", ext, gok, wok)
		case !bytes.Equal(g, w):
			t.Errorf("%s differs from the reference compile (%d bytes against %d)", ext, len(g), len(w))
		}
	}
}

// identityRun is an option set a fixture is compiled with besides the
// reference compile.
type identityRun struct {
	name  string
	extra []string
	// ref is the options of the compile the outputs are compared with; nil
	// for the compile with the base options alone.
	ref []string
}

// identityRuns are the 14 option sets each fixture is compiled with.
func identityRuns() []identityRun {
	var runs []identityRun
	add := func(name string, ref []string, extra ...string) {
		runs = append(runs, identityRun{name, extra, ref})
	}
	for _, c := range logChoices {
		add("--log "+c, nil, "--log", c)
	}
	for _, c := range regressionChoices {
		add("--regression "+c, nil, "--regression", c)
	}
	add("--regression "+strings.Join(regressionChoices, " "), nil, append([]string{"--regression"}, regressionChoices...)...)
	add("-v", nil, "-v")
	add("--log all with -d", []string{"-d"}, "-d", "--log", "all")
	return runs
}

// Developer options leave the outputs unchanged: for every fixture the
// reference compile succeeds and writes all four outputs, and each option set
// leaves them identical.
func TestLogRegressionIdentity(t *testing.T) {
	for _, f := range logFixtures {
		t.Run(f.main, func(t *testing.T) {
			dir := f.stage(t)
			r, ref := compileCollect(t, dir, f.main)
			if r.Code != 0 {
				t.Fatalf("reference compile: exit %d\n%s", r.Code, output(r))
			}
			if len(ref) != len(outputExtensions) {
				t.Fatalf("reference compile wrote %d of %d outputs", len(ref), len(outputExtensions))
			}
			for _, run := range identityRuns() {
				t.Run(run.name, func(t *testing.T) {
					reference := ref
					if run.ref != nil {
						var rr testkit.Result
						rr, reference = compileCollect(t, dir, f.main, run.ref...)
						if rr.Code != 0 {
							t.Fatalf("reference compile %v: exit %d\n%s", run.ref, rr.Code, output(rr))
						}
					}
					got, outputs := compileCollect(t, dir, f.main, run.extra...)
					if got.Code != 0 {
						t.Fatalf("exit %d\n%s", got.Code, output(got))
					}
					identicalOutputs(t, outputs, reference)
				})
			}
		})
	}
}

// areaTags are the words the trace lines of each area begin with, by --log
// choice. "compiler" is the choice for the Compile area.
var areaTags = map[string]string{
	"outline": "outline", "distiller": "distiller", "elementizer": "elementizer",
	"parser": "parser", "compiler": "compile", "resolver": "resolver", "preproc": "preproc",
}

// traceLines returns the trace lines of stdout by tag.
func traceLines(stdout string) map[string][]string {
	lines := map[string][]string{}
	for _, line := range strings.Split(stdout, "\r\n") {
		tag, _, ok := strings.Cut(line, ": ")
		if !ok {
			continue
		}
		for _, t := range areaTags {
			if tag == t {
				lines[tag] = append(lines[tag], line)
			}
		}
	}
	return lines
}

// Every area writes at least one line on every fixture, an area writes only
// when it is asked for, and the lines are the only thing --log adds.
func TestLogAreasTraceEachFixture(t *testing.T) {
	for _, f := range logFixtures {
		t.Run(f.main, func(t *testing.T) {
			dir := f.stage(t)
			quiet := testkit.Run(dir, append([]string{f.main, "-q"}, baseOptions...)...)
			if quiet.Code != 0 || len(traceLines(quiet.Stdout)) != 0 {
				t.Fatalf("without --log: exit %d, trace lines %v", quiet.Code, traceLines(quiet.Stdout))
			}
			for choice, tag := range areaTags {
				r := testkit.Run(dir, append([]string{f.main, "-q"}, append(baseOptions, "--log", choice)...)...)
				if r.Code != 0 {
					t.Fatalf("--log %s: exit %d\n%s", choice, r.Code, output(r))
				}
				got := traceLines(r.Stdout)
				if len(got[tag]) == 0 {
					t.Errorf("--log %s wrote no %s line", choice, tag)
				}
				for other := range got {
					if other != tag {
						t.Errorf("--log %s wrote %s lines", choice, other)
					}
				}
			}
		})
	}
}

// "all" switches on every area but the preprocessor's, and no more.
func TestLogAllLeavesOutThePreprocessor(t *testing.T) {
	f := logFixtures[4]
	r := testkit.Run(f.stage(t), append([]string{f.main, "-q"}, append(baseOptions, "--log", "all")...)...)
	if r.Code != 0 {
		t.Fatalf("exit %d\n%s", r.Code, output(r))
	}
	got := traceLines(r.Stdout)
	for _, tag := range areaTags {
		switch {
		case tag == "preproc" && len(got[tag]) != 0:
			t.Errorf("--log all wrote %d preproc lines", len(got[tag]))
		case tag != "preproc" && len(got[tag]) == 0:
			t.Errorf("--log all wrote no %s line", tag)
		}
	}
}

// An area or report name the option table does not list is rejected as
// pnut-ts v1.55.13 rejects it, run as `pnut-ts Snippet_001.spin2 --log bogus`:
// the error on stderr, then on stdout a CRLF, the pointer to --help and a CRLF.
// The program's name is the only difference.
func TestUnknownChoiceIsRejected(t *testing.T) {
	const pointer = "\r\n  (See --help for available options)\n\r\n"
	for _, tc := range []struct {
		args []string
		want string
	}{
		{[]string{"Snippet_001.spin2", "--log", "bogus"},
			"pnut-fusion: error: option '--log <objectName...>' argument 'bogus' is invalid. " +
				"Allowed choices are all, outline, compiler, elementizer, parser, distiller, preproc, resolver.\n"},
		{[]string{"Snippet_001.spin2", "--log", "all", "bogus"},
			"pnut-fusion: error: option '--log <objectName...>' argument 'bogus' is invalid. " +
				"Allowed choices are all, outline, compiler, elementizer, parser, distiller, preproc, resolver.\n"},
		{[]string{"Snippet_001.spin2", "--regression", "element"},
			"pnut-fusion: error: option '--regression <testName...>' argument 'element' is invalid. " +
				"Allowed choices are resolver, preproc.\n"},
	} {
		t.Run(strings.Join(tc.args[1:], " "), func(t *testing.T) {
			r := testkit.Run(t.TempDir(), tc.args...)
			if r.Code != 1 || r.Stderr != tc.want || r.Stdout != pointer {
				t.Errorf("exit %d, stderr %q, stdout %q\nwant stderr %q, stdout %q", r.Code, r.Stderr, r.Stdout, tc.want, pointer)
			}
		})
	}
}

// The log goes to stdout in the framing of the command's other lines, and
// nothing to stderr.
func TestLogFraming(t *testing.T) {
	f := logFixtures[4]
	r := testkit.Run(f.stage(t), append([]string{f.main}, append(baseOptions, "--log", "all", "preproc")...)...)
	if r.Stderr != "" {
		t.Errorf("stderr: %q", r.Stderr)
	}
	if strings.Contains(strings.ReplaceAll(r.Stdout, "\r\n", ""), "\n") {
		t.Errorf("a line of stdout ends with a bare line feed:\n%q", r.Stdout)
	}
	if !strings.Contains(r.Stdout, "\r\nparser: ") && !strings.HasPrefix(r.Stdout, "parser: ") {
		t.Errorf("no parser line in\n%q", r.Stdout)
	}
	if strings.Contains(strings.ToLower(r.Stdout), "pnut-ts") {
		t.Error("the log names PNut-TS")
	}
}
