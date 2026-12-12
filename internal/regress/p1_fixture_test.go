package regress

import (
	"bytes"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/ironsheep/PNut-Fusion/internal/p1corpus"
	"github.com/ironsheep/PNut-Fusion/internal/regress/p1run"
)

// The P1 harness is proven on a corpus of its own, testdata/p1 in this
// package, written as the real manifests write theirs: three cases of
// UNUSED-tests; in CLI-tests, the eeprom forms and a top in a nested folder;
// and a PROGRAMS corpus with shared library folders and an ALIASES file. A
// canned runner answers each run as a compiler that agrees with those
// goldens would, after checking that the files the compile reads were
// staged. Every leg below runs in the same go test as the passing one.

// p1FixtureRoot is the fixture corpus, relative to this package's folder.
const p1FixtureRoot = "testdata/p1"

var p1FixtureSuites = []P1Suite{
	{Name: "UNUSED", Dir: "UNUSED-tests"},
	{Name: "CLI", Dir: "CLI-tests"},
	{Name: "PROGRAMS", Dir: "PROGRAMS", Kind: p1run.Programs},
}

// fixtureBanner is OpenSpin's banner as a build of a given day prints it.
const fixtureBanner = "Propeller Spin/PASM Compiler 'OpenSpin' (c)2012-2018 Parallax Inc. DBA Parallax Semiconductor.\n" +
	"Version 1.00.81 Compiled on Dec  7 2026 09:15:42\n"

// fixtureImage is the binary image the fixture's default and eeprom
// compiles agree on. Its header holds vbase 0x0A21 (2,593, its length) at
// 0x08 and dbase 0x0A30 (2,608) at 0x0A, all in printable bytes so the
// golden is a text file.
var fixtureImage = "P1 image!\n0\n" + strings.Repeat(strings.Repeat("0123456789", 9)[:88]+"\n", 29)

// fixtureDbase is fixtureImage's dbase.
const fixtureDbase = 0x0A30

// fixtureEeprom is the eeprom image of size bytes that OpenSpin writes for
// fixtureImage: the image, zeros, and FF FF F9 FF FF FF F9 FF ending at
// dbase. It is written out here, not derived, so the derivation is checked.
func fixtureEeprom(size int) string {
	e := make([]byte, size)
	copy(e, fixtureImage)
	copy(e[fixtureDbase-8:], []byte{0xFF, 0xFF, 0xF9, 0xFF, 0xFF, 0xFF, 0xF9, 0xFF})
	return string(e)
}

// demoNeeds is what a compile of the PROGRAMS fixture's Demo.spin reads: the
// top, both library folders on its include list, and the ALIASES spelling it
// names FullDuplexSerial by.
var demoNeeds = []string{"Demo.spin", "../lib2/Simple_Serial.spin", "../lib/fullduplexserial.spin"}

// demoRemoval is the removal block of the PROGRAMS removal leg.
const demoRemoval = "Unused Method Elimination:\nUnused Objects:\nFullDuplexSerial\nUnused Methods:\nDemo.spare\n" +
	"---------------\n    1 methods removed\n    1 objects removed\n   48 bytes saved\n--------------------------\n"

// cannedAnswer is what the canned runner gives for one command line: a
// result, and the files it writes in the working folder, by slash path. needs
// names files, relative to the working folder, that must exist for the
// compile to be answered.
type cannedAnswer struct {
	result Result
	files  map[string]string
	needs  []string
}

// fixtureAnswers answers every compile of the fixture corpus, keyed by
// cannedKey, the way a compiler that agrees with the fixture goldens would.
func fixtureAnswers() map[string]cannedAnswer {
	return map[string]cannedAnswer{
		"cognew_order_fail: -q top.spin": {
			files: map[string]string{"top.binary": fixtureImage},
		},
		"cognew_order_fail: -q -e top.spin": {
			files: map[string]string{"top.eeprom": fixtureEeprom(p1run.DefaultEepromSize)},
		},
		"cognew_order_fail: -q -u top.spin": {
			result: Result{ExitCode: 1, Stdout: []byte("top.spin(14:9) : error : Expected a subroutine name\n")},
		},
		"um_string_call: -u -v ctl.spin": {
			result: Result{
				Stdout: []byte(fixtureBanner + "Compiling...\nctl.spin\nDone.\nUnused Method Elimination:\n" +
					"Nothing removed.\n--------------------------\nProgram size is 36 bytes\n"),
				Stderr: []byte("ctl.spin:1: warning: stand-in for a preprocessor message\n"),
			},
			files: map[string]string{"ctl.binary": "stand-in program image: um_string_call, ctl.spin unused listing\n"},
		},
		"ume_verbose: -u -t top.spin": {
			result: Result{ExitCode: 1, Stdout: []byte("top.spin\n     used.spin\n     unusedobj.spin\n")},
		},
		"eeprom_forms: -q -e -M 65536 top.spin": {
			files: map[string]string{"top.eeprom": fixtureEeprom(65536)},
		},
		"eeprom_forms: -M65536 -e -q -o harness.out top.spin": {
			files: map[string]string{p1run.OutName: fixtureEeprom(65536)},
		},
		"top_in_subdir: -q -u sub/top.spin": {
			needs: []string{"sub/top.spin", "sub/child.spin"},
			files: map[string]string{"sub/top.binary": "stand-in program image: top_in_subdir, sub/top.spin quiet unused\n"},
		},
		"sub: -q -u top.spin": {
			needs: []string{"top.spin", "child.spin"},
			files: map[string]string{"top.binary": "stand-in program image: top_in_subdir, dir=sub top.spin quiet unused\n"},
		},
		"demo_pkg: -q -u -I ../lib2 -I ../lib Demo.spin": {
			needs: demoNeeds,
			files: map[string]string{"Demo.binary": "stand-in program image: demo_pkg, Demo.spin quiet unused\n"},
		},
		"demo_pkg: -u -v -I ../lib2 -I ../lib Demo.spin": {
			needs: demoNeeds,
			result: Result{Stdout: []byte(fixtureBanner + "Compiling...\nDemo.spin\n|-FullDuplexSerial.spin\n|-Simple_Serial.spin\nDone.\n" +
				demoRemoval + "Program size is 520 bytes\n\nOBJ Demo\n  $0010 spare\n--------------------------\n")},
			files: map[string]string{"Demo.binary": "stand-in program image: demo_pkg, Demo.spin unused listing\n"},
		},
	}
}

// cannedRunner stands in for a P1 compiler. It answers a command line it
// knows from answers and records every command line it is given.
type cannedRunner struct {
	answers map[string]cannedAnswer
	mu      sync.Mutex
	calls   []string
}

// cannedKey identifies a compile by the name of its working folder, the
// case's or the run's dir= folder, and its command line.
func cannedKey(dir string, args []string) string {
	return filepath.Base(dir) + ": " + strings.Join(args, " ")
}

func (c *cannedRunner) Name() string { return "canned P1 runner" }

func (c *cannedRunner) Run(dir string, args []string) Result {
	key := cannedKey(dir, args)
	c.mu.Lock()
	c.calls = append(c.calls, key)
	c.mu.Unlock()
	a, ok := c.answers[key]
	if !ok {
		return Result{ExitCode: -1, Stderr: []byte("canned runner: no answer for " + key)}
	}
	for _, need := range a.needs {
		if !fileExists(filepath.Join(dir, filepath.FromSlash(need))) {
			return Result{ExitCode: -1, Stderr: []byte("canned runner: " + need + " was not staged for " + key)}
		}
	}
	for name, content := range a.files {
		if err := os.WriteFile(filepath.Join(dir, filepath.FromSlash(name)), []byte(content), 0o644); err != nil {
			return Result{ExitCode: -1, Stderr: []byte(err.Error())}
		}
	}
	return a.result
}

// lockedWriter lets the parallel suites of runP1 write their reports to one
// buffer.
type lockedWriter struct {
	mu sync.Mutex
	b  bytes.Buffer
}

func (w *lockedWriter) Write(p []byte) (int, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.b.Write(p)
}

func (w *lockedWriter) String() string {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.b.String()
}

// unusedNoGoldenReport is what the fixture's UNUSED suite reports of its
// no-golden leg.
const unusedNoGoldenReport = "P1 UNUSED: 1 leg has no golden and is not compared with the reference:\n" +
	"  um_string_call [top.spin unused listing]: entry 4 of OPENSPIN-DEFECTS.md\n"

// TestP1FixtureCorpusPasses runs the fixture corpus through runP1: every
// judged run passes, each default compile is compiled again for its eeprom,
// the no-golden leg is never compiled, and its suite reports it with its
// entry of the committed ledger.
func TestP1FixtureCorpusPasses(t *testing.T) {
	runner := &cannedRunner{answers: fixtureAnswers()}
	var out lockedWriter
	t.Run("fixture", func(t *testing.T) {
		runP1(t, runner, p1FixtureRoot, p1FixtureSuites, p1Full, &out)
	})
	slices.Sort(runner.calls)
	if want := slices.Sorted(maps.Keys(fixtureAnswers())); !slices.Equal(runner.calls, want) {
		t.Errorf("compiled %q, want %q", runner.calls, want)
	}
	if out.String() != unusedNoGoldenReport {
		t.Errorf("report %q, want %q", out.String(), unusedNoGoldenReport)
	}
}

// TestP1FixtureOutcomeAndBinaryMode runs the fixture corpus in the
// outcome-and-binary mode with a compiler whose messages are its own: the
// default and quiet unused compiles pass on outcome and image alone, and
// every other run is reported, not compiled.
func TestP1FixtureOutcomeAndBinaryMode(t *testing.T) {
	answers := fixtureAnswers()
	a := answers["cognew_order_fail: -q -u top.spin"]
	a.result = Result{ExitCode: 2, Stdout: []byte("top.spin:14:9: error: another compiler's words\n"), Stderr: []byte("x\n")}
	answers["cognew_order_fail: -q -u top.spin"] = a
	runner := &cannedRunner{answers: answers}
	var out lockedWriter
	t.Run("fixture", func(t *testing.T) {
		runP1(t, runner, p1FixtureRoot, p1FixtureSuites, p1OutcomeAndBinary, &out)
	})
	slices.Sort(runner.calls)
	want := []string{
		"cognew_order_fail: -q -u top.spin",
		"cognew_order_fail: -q top.spin",
		"demo_pkg: -q -u -I ../lib2 -I ../lib Demo.spin",
		"sub: -q -u top.spin",
		"top_in_subdir: -q -u sub/top.spin",
	}
	if !slices.Equal(runner.calls, want) {
		t.Errorf("compiled %q, want %q", runner.calls, want)
	}
	for _, report := range []string{
		unusedNoGoldenReport + "P1 UNUSED: 2 legs are outside the outcome-and-binary mode and are not compared:\n" +
			"  um_string_call [ctl.spin unused listing]\n  ume_verbose [top.spin unused tree]\n",
		"P1 CLI: 2 legs are outside the outcome-and-binary mode and are not compared:\n" +
			"  eeprom_forms [top.spin quiet eeprom eeprom-size=65536]\n  eeprom_forms [raw: -M65536 -e -q -o {out} top.spin]\n",
		"P1 PROGRAMS: 1 leg is outside the outcome-and-binary mode and is not compared:\n" +
			"  demo_pkg [Demo.spin unused listing include=../lib2 include=../lib]\n",
	} {
		if !strings.Contains(out.String(), report) {
			t.Errorf("the report lacks %q; it is %q", report, out.String())
		}
	}

	area := filepath.Join(p1FixtureRoot, "UNUSED-tests")
	for _, tc := range []struct {
		name   string
		key    string
		change func(*cannedAnswer)
		prefix string
	}{
		{"a compile that must fail succeeds", "cognew_order_fail: -q -u top.spin",
			func(a *cannedAnswer) { a.result.ExitCode = 0 }, "cognew_order_fail/top.u.errout.GOLD: the compile must fail"},
		{"a different image", "cognew_order_fail: -q top.spin",
			func(a *cannedAnswer) { a.files = map[string]string{"top.binary": fixtureImage[:100]} },
			"cognew_order_fail/top.binary.GOLD: [top.binary](100)"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			changed := fixtureAnswers()
			a := changed[tc.key]
			tc.change(&a)
			changed[tc.key] = a
			requireProblem(t, judgeCase(t, area, p1run.Focused, "cognew_order_fail", p1OutcomeAndBinary, changed), tc.prefix)
		})
	}
}

func TestP1LegsSplitsTheNoGoldenLegs(t *testing.T) {
	area := filepath.Join(p1FixtureRoot, "UNUSED-tests")
	m, err := p1corpus.Load(area)
	if err != nil {
		t.Fatal(err)
	}
	judged, noGolden, outside := p1Legs(area, m, p1run.Focused, p1Full)
	var got []string
	for _, leg := range judged {
		got = append(got, leg.c.Name+" ["+leg.run.ID()+"]")
	}
	want := []string{
		"cognew_order_fail [top.spin quiet]",
		"cognew_order_fail [top.spin quiet unused]",
		"um_string_call [ctl.spin unused listing]",
		"ume_verbose [top.spin unused tree]",
	}
	if !slices.Equal(got, want) {
		t.Errorf("judged %q, want %q", got, want)
	}
	if len(noGolden) != 1 || noGolden[0].c.Name != "um_string_call" || noGolden[0].run.NoGolden != 4 {
		t.Errorf("no-golden legs %+v, want the um_string_call leg of entry 4 of the committed ledger", noGolden)
	}
	if len(outside) != 0 {
		t.Errorf("the full mode leaves %d legs out", len(outside))
	}
}

// stageFixtureArea copies the fixture area dir into a folder of t's, with the
// committed defect ledger beside it, and returns the copy, which a leg may
// alter.
func stageFixtureArea(t *testing.T, dir string) string {
	t.Helper()
	area := filepath.Join(t.TempDir(), dir)
	if err := os.CopyFS(area, os.DirFS(filepath.Join(p1FixtureRoot, dir))); err != nil {
		t.Fatal(err)
	}
	ledger, err := os.ReadFile(filepath.Join(repoRoot, filepath.FromSlash(TargetP1.Root), p1corpus.LedgerName))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(filepath.Dir(area), p1corpus.LedgerName), ledger, 0o644); err != nil {
		t.Fatal(err)
	}
	return area
}

// judgeCase judges every judged run of the named case of area, a corpus of
// kind, in mode, with a canned runner holding answers, and returns the
// problems.
func judgeCase(t *testing.T, area string, kind p1run.Kind, name string, mode p1Mode, answers map[string]cannedAnswer) []string {
	t.Helper()
	m, err := p1run.Load(area, kind)
	if err != nil {
		t.Fatal(err)
	}
	judged, _, _ := p1Legs(area, m, kind, mode)
	runner := &cannedRunner{answers: answers}
	var problems []string
	for _, leg := range judged {
		if leg.c.Name == name {
			problems = append(problems, leg.judge(t, runner, nil)...)
		}
	}
	return problems
}

// fixtureGoldens returns every golden of the fixture area dir as
// "<case>/<name>".
func fixtureGoldens(t *testing.T, dir string) []string {
	t.Helper()
	var goldens []string
	area := filepath.Join(p1FixtureRoot, dir)
	err := filepath.WalkDir(area, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(p, p1run.GoldSuffix) {
			return err
		}
		rel, err := filepath.Rel(area, p)
		goldens = append(goldens, filepath.ToSlash(rel))
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(goldens) == 0 {
		t.Fatalf("no golden under %s", area)
	}
	return goldens
}

// requireProblem fails t unless some problem starts with prefix, and logs
// every problem.
func requireProblem(t *testing.T, problems []string, prefix string) {
	t.Helper()
	if !slices.ContainsFunc(problems, func(p string) bool { return strings.HasPrefix(p, prefix) }) {
		t.Errorf("no problem starts with %q; got %q", prefix, problems)
		return
	}
	for _, p := range problems {
		t.Logf("caught: %s", p)
	}
}

// TestP1FixtureEachMutatedGoldenFails changes one byte of each fixture golden
// in turn, in a copy of its area: the case fails, naming the case and that
// golden, and nothing else. An unaltered copy of each case, judged first,
// passes.
func TestP1FixtureEachMutatedGoldenFails(t *testing.T) {
	for _, suite := range p1FixtureSuites {
		goldens := fixtureGoldens(t, suite.Dir)
		cases := map[string]bool{}
		for _, golden := range goldens {
			caseName, _, _ := strings.Cut(golden, "/")
			cases[caseName] = true
		}
		area := stageFixtureArea(t, suite.Dir)
		for caseName := range cases {
			if problems := judgeCase(t, area, suite.Kind, caseName, p1Full, fixtureAnswers()); len(problems) != 0 {
				t.Fatalf("the unaltered fixture case %s fails: %q", caseName, problems)
			}
		}
		for _, golden := range goldens {
			t.Run(suite.Dir+"/"+golden, func(t *testing.T) {
				area := stageFixtureArea(t, suite.Dir)
				p := filepath.Join(area, filepath.FromSlash(golden))
				data, err := os.ReadFile(p)
				if err != nil {
					t.Fatal(err)
				}
				data[len(data)/2] ^= 0x01
				if err := os.WriteFile(p, data, 0o644); err != nil {
					t.Fatal(err)
				}
				caseName, _, _ := strings.Cut(golden, "/")
				problems := judgeCase(t, area, suite.Kind, caseName, p1Full, fixtureAnswers())
				requireProblem(t, problems, golden+":")
				for _, problem := range problems {
					if !strings.HasPrefix(problem, golden+":") && !strings.HasPrefix(problem, golden+" (derived eeprom):") {
						t.Errorf("a problem that does not name %s: %s", golden, problem)
					}
				}
			})
		}
	}
}

// TestP1FixtureMissingGoldenFails removes the golden that tells a run's
// outcome: the run fails, saying it has no golden, rather than passing as a
// run that should print and write nothing. The removal leg without its
// golden must print no removal block.
func TestP1FixtureMissingGoldenFails(t *testing.T) {
	for _, tc := range []struct {
		suite          P1Suite
		golden, prefix string
	}{
		{p1FixtureSuites[0], "cognew_order_fail/top.binary.GOLD", "cognew_order_fail: the run has no golden"},
		{p1FixtureSuites[0], "ume_verbose/top.loud.u.t.exit.GOLD", "ume_verbose/top.loud.u.t.exit.GOLD: missing: the run has no golden"},
		{p1FixtureSuites[1], "eeprom_forms/top.e.M=65536.binary.GOLD", "eeprom_forms: the run has no golden"},
		{p1FixtureSuites[2], "demo_pkg/Demo.u.removed.GOLD", "demo_pkg/Demo.u.removed.GOLD (absent): stdout must hold no removal block"},
	} {
		t.Run(tc.golden, func(t *testing.T) {
			area := stageFixtureArea(t, tc.suite.Dir)
			if err := os.Remove(filepath.Join(area, filepath.FromSlash(tc.golden))); err != nil {
				t.Fatal(err)
			}
			caseName, _, _ := strings.Cut(tc.golden, "/")
			requireProblem(t, judgeCase(t, area, tc.suite.Kind, caseName, p1Full, fixtureAnswers()), tc.prefix)
		})
	}
}

// changeByte returns s with the byte at i changed.
func changeByte(s string, i int) string {
	b := []byte(s)
	b[i] ^= 0x01
	return string(b)
}

// TestP1FixtureRunnerDifferences changes one thing a compiler gives for one
// run and requires the failure it must cause, naming the case and the golden
// concerned. A different build time in the banner, and a different listing
// around a removal block, are the changes that must pass.
func TestP1FixtureRunnerDifferences(t *testing.T) {
	const rawOut = "eeprom_forms/raw.-M65536.-e.-q.-o.%7Bout%7D.top.spin.out.GOLD"
	for _, tc := range []struct {
		name   string
		suite  P1Suite
		key    string
		change func(*cannedAnswer)
		prefix string // "" means the run must pass
	}{
		{"stderr where no stderr golden exists", p1FixtureSuites[0], "cognew_order_fail: -q top.spin",
			func(a *cannedAnswer) { a.result.Stderr = []byte("top.spin:1: warning: x\n") },
			"cognew_order_fail/top.stderr.GOLD (absent): stderr must be empty"},
		{"stdout from a quiet compile that succeeds", p1FixtureSuites[0], "cognew_order_fail: -q top.spin",
			func(a *cannedAnswer) { a.result.Stdout = []byte("Done.\n") },
			"cognew_order_fail/top.errout.GOLD (absent): a compile that succeeds must print nothing"},
		{"a compile that must succeed fails", p1FixtureSuites[0], "cognew_order_fail: -q top.spin",
			func(a *cannedAnswer) { a.result.ExitCode = 1 },
			"cognew_order_fail/top.binary.GOLD: the compile must succeed"},
		{"no image from a compile that succeeds", p1FixtureSuites[0], "cognew_order_fail: -q top.spin",
			func(a *cannedAnswer) { a.files = nil },
			"cognew_order_fail/top.binary.GOLD: missing compile output"},
		{"a compile that must fail exits 0", p1FixtureSuites[0], "cognew_order_fail: -q -u top.spin",
			func(a *cannedAnswer) { a.result.ExitCode = 0 },
			"cognew_order_fail/top.u.errout.GOLD: the compile must fail with exit 1"},
		{"a failing compile writes an image", p1FixtureSuites[0], "cognew_order_fail: -q -u top.spin",
			func(a *cannedAnswer) { a.files = map[string]string{"top.binary": "x"} },
			"cognew_order_fail/top.u.errout.GOLD: a failing compile must write no output"},
		{"a report's stdout differs", p1FixtureSuites[0], "um_string_call: -u -v ctl.spin",
			func(a *cannedAnswer) {
				a.result.Stdout = bytes.Replace(a.result.Stdout, []byte("36 bytes"), []byte("40 bytes"), 1)
			},
			"um_string_call/ctl.loud.u.v.stdout.GOLD: stdout less the banner differs"},
		{"a report's stderr is missing", p1FixtureSuites[0], "um_string_call: -u -v ctl.spin",
			func(a *cannedAnswer) { a.result.Stderr = nil },
			"um_string_call/ctl.loud.u.v.stderr.GOLD: stderr differs"},
		{"another build of the reference", p1FixtureSuites[0], "um_string_call: -u -v ctl.spin",
			func(a *cannedAnswer) {
				a.result.Stdout = bytes.Replace(a.result.Stdout, []byte("Dec  7 2026 09:15:42"), []byte("Jan 12 2027 17:01:09"), 1)
			},
			""},
		{"a tree run writes an image", p1FixtureSuites[0], "ume_verbose: -u -t top.spin",
			func(a *cannedAnswer) { a.files = map[string]string{"top.binary": "x"} },
			"ume_verbose/top.loud.u.t.binary.GOLD (absent): the run must write no image"},
		{"a tree run exits 0", p1FixtureSuites[0], "ume_verbose: -u -t top.spin",
			func(a *cannedAnswer) { a.result.ExitCode = 0 },
			"ume_verbose/top.loud.u.t.exit.GOLD: exit code differs"},

		// The eeprom a default compile writes, derived from its binary golden.
		{"a default compile's eeprom has a marker byte changed", p1FixtureSuites[0], "cognew_order_fail: -q -e top.spin",
			func(a *cannedAnswer) {
				a.files = map[string]string{"top.eeprom": changeByte(fixtureEeprom(p1run.DefaultEepromSize), fixtureDbase-6)}
			},
			"cognew_order_fail/top.binary.GOLD (derived eeprom): [top.eeprom] differs from the eeprom derived from the golden: 32768 bytes against 32768, first difference at byte 2602"},
		{"a default compile's eeprom has a padding byte set", p1FixtureSuites[0], "cognew_order_fail: -q -e top.spin",
			func(a *cannedAnswer) {
				a.files = map[string]string{"top.eeprom": changeByte(fixtureEeprom(p1run.DefaultEepromSize), 30000)}
			},
			"cognew_order_fail/top.binary.GOLD (derived eeprom): [top.eeprom] differs from the eeprom derived from the golden: 32768 bytes against 32768, first difference at byte 30000"},
		{"a default compile's eeprom is the wrong size", p1FixtureSuites[0], "cognew_order_fail: -q -e top.spin",
			func(a *cannedAnswer) { a.files = map[string]string{"top.eeprom": fixtureEeprom(65536)} },
			"cognew_order_fail/top.binary.GOLD (derived eeprom): [top.eeprom] differs"},
		{"a default compile writes no eeprom", p1FixtureSuites[0], "cognew_order_fail: -q -e top.spin",
			func(a *cannedAnswer) { a.files = nil },
			"cognew_order_fail/top.binary.GOLD (derived eeprom): missing compile output [top.eeprom]"},

		// The eeprom-format run and the raw run whose output is an eeprom.
		{"an eeprom run's marker byte changed", p1FixtureSuites[1], "eeprom_forms: -q -e -M 65536 top.spin",
			func(a *cannedAnswer) {
				a.files = map[string]string{"top.eeprom": changeByte(fixtureEeprom(65536), fixtureDbase-1)}
			},
			"eeprom_forms/top.e.M=65536.binary.GOLD: [top.eeprom] differs from the eeprom derived from the golden: 65536 bytes against 65536, first difference at byte 2607"},
		{"an eeprom run's padding byte set", p1FixtureSuites[1], "eeprom_forms: -q -e -M 65536 top.spin",
			func(a *cannedAnswer) {
				a.files = map[string]string{"top.eeprom": changeByte(fixtureEeprom(65536), 65535)}
			},
			"eeprom_forms/top.e.M=65536.binary.GOLD: [top.eeprom] differs"},
		{"a raw eeprom's marker byte changed", p1FixtureSuites[1], "eeprom_forms: -M65536 -e -q -o harness.out top.spin",
			func(a *cannedAnswer) {
				a.files = map[string]string{p1run.OutName: changeByte(fixtureEeprom(65536), fixtureDbase-8)}
			},
			rawOut + ": [harness.out] differs from the eeprom derived from the golden: 65536 bytes against 65536, first difference at byte 2600"},
		{"a raw eeprom's padding byte set", p1FixtureSuites[1], "eeprom_forms: -M65536 -e -q -o harness.out top.spin",
			func(a *cannedAnswer) {
				a.files = map[string]string{p1run.OutName: changeByte(fixtureEeprom(65536), 40000)}
			},
			rawOut + ": [harness.out] differs"},
		{"a nested top's child not beside it", p1FixtureSuites[1], "top_in_subdir: -q -u sub/top.spin",
			func(a *cannedAnswer) { a.needs = []string{"sub/top.spin", "child.spin"} },
			"top_in_subdir/sub/top.u.binary.GOLD: the compile must succeed"},

		// The PROGRAMS removal leg.
		{"a byte of the removal block differs", p1FixtureSuites[2], "demo_pkg: -u -v -I ../lib2 -I ../lib Demo.spin",
			func(a *cannedAnswer) {
				a.result.Stdout = bytes.Replace(a.result.Stdout, []byte("48 bytes saved"), []byte("49 bytes saved"), 1)
			},
			"demo_pkg/Demo.u.removed.GOLD: the removal block differs: first difference at line 9"},
		{"the removal block is not closed", p1FixtureSuites[2], "demo_pkg: -u -v -I ../lib2 -I ../lib Demo.spin",
			func(a *cannedAnswer) {
				a.result.Stdout = []byte(fixtureBanner + strings.TrimSuffix(demoRemoval, "--------------------------\n"))
			},
			"demo_pkg/Demo.u.removed.GOLD: the removal block has no closing line"},
		{"the listing around the removal block differs", p1FixtureSuites[2], "demo_pkg: -u -v -I ../lib2 -I ../lib Demo.spin",
			func(a *cannedAnswer) {
				a.result.Stdout = bytes.Replace(a.result.Stdout, []byte("520 bytes"), []byte("524 bytes"), 1)
				a.result.Stdout = bytes.Replace(a.result.Stdout, []byte("|-Simple_Serial.spin"), []byte("|-Other.spin"), 1)
			},
			""},
		{"the removal leg's exit differs", p1FixtureSuites[2], "demo_pkg: -u -v -I ../lib2 -I ../lib Demo.spin",
			func(a *cannedAnswer) { a.result.ExitCode = 1 },
			"demo_pkg/Demo.loud.u.v.I=..%2Flib2.I=..%2Flib.exit.GOLD: exit code differs"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			answers := fixtureAnswers()
			a, ok := answers[tc.key]
			if !ok {
				t.Fatalf("no fixture answer for %s", tc.key)
			}
			tc.change(&a)
			answers[tc.key] = a
			caseName, _, _ := strings.Cut(tc.key, ":")
			if caseName == "sub" {
				caseName = "top_in_subdir"
			}
			problems := judgeCase(t, filepath.Join(p1FixtureRoot, tc.suite.Dir), tc.suite.Kind, caseName, p1Full, answers)
			if tc.prefix == "" {
				if len(problems) != 0 {
					t.Errorf("want a pass; got %q", problems)
				}
				return
			}
			requireProblem(t, problems, tc.prefix)
		})
	}
}

// TestP1FixtureProgramsStageTheAliasSpelling judges the PROGRAMS removal leg
// with lib/ALIASES emptied, in a copy: the spelling the program reads is not
// staged, and the compile fails.
func TestP1FixtureProgramsStageTheAliasSpelling(t *testing.T) {
	area := stageFixtureArea(t, "PROGRAMS")
	if fileExists(strings.ToUpper(filepath.Join(area, "lib", "FullDuplexSerial.spin"))) {
		t.Skip("the temp folder folds case, so every spelling reaches its file")
	}
	if err := os.WriteFile(filepath.Join(area, "lib", p1run.AliasesName), []byte("# no spellings\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	problems := judgeCase(t, area, p1run.Programs, "demo_pkg", p1Full, fixtureAnswers())
	requireProblem(t, problems, "demo_pkg/Demo.u.I=..%2Flib2.I=..%2Flib.binary.GOLD: the compile must succeed")
}

// ownCannedRunner is a canned runner that drives PNut-Fusion's compiler: it is
// sent --openspin first, and is judged on a corrected run's expected files.
type ownCannedRunner struct{ *cannedRunner }

func (ownCannedRunner) IsOwn() bool { return true }

// correctedManifest is an area with a corrected run, fix, whose stdout golden
// keeps the reference's answer and whose expected file holds the corrected
// one, and a corrected run with no golden, undefined.
const correctedManifest = `case fix
	file top.spin
	run corrects=47 top.spin listing

case undefined
	file top.spin
	run no-golden=4 corrects=4 top.spin quiet unused
`

const (
	referenceListing = "Compiling...\ntop.spin\nQ25AEA defined twice\n"
	correctedListing = "Compiling...\ntop.spin\nQ25AEA defined once\n"
)

// writeCorrectedArea writes correctedManifest's area, with the committed
// ledger beside it, changed by edit: content by slash path, nil leaving the
// file out.
func writeCorrectedArea(t *testing.T, edit map[string]*string) string {
	t.Helper()
	files := map[string]string{
		"fix/top.spin":                  "PUB main\n",
		"fix/top.loud.v.binary.GOLD":    fixtureImage,
		"fix/top.loud.v.exit.GOLD":      "0\n",
		"fix/top.loud.v.stdout.GOLD":    referenceListing,
		"fix/top.loud.v.stdout.EXPECT":  correctedListing,
		"undefined/top.spin":            "PUB main\n",
		"undefined/top.u.binary.EXPECT": fixtureImage,
	}
	for name, content := range edit {
		if content == nil {
			delete(files, name)
			continue
		}
		files[name] = *content
	}
	area := writeArea(t, correctedManifest, files)
	ledger, err := os.ReadFile(filepath.Join(repoRoot, filepath.FromSlash(TargetP1.Root), p1corpus.LedgerName))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(filepath.Dir(area), p1corpus.LedgerName), ledger, 0o644); err != nil {
		t.Fatal(err)
	}
	return area
}

// correctedAnswers answers the corrected area's runs: listing is the stdout of
// fix's listing run, and the image it and undefined's run write is fixtureImage.
// An own runner is sent --openspin first.
func correctedAnswers(own bool, listing string) map[string]cannedAnswer {
	prefix := ""
	if own {
		prefix = "--openspin "
	}
	return map[string]cannedAnswer{
		"fix: " + prefix + "-v top.spin": {result: Result{Stdout: []byte(fixtureBanner + listing)},
			files: map[string]string{"top.binary": fixtureImage}},
		"undefined: " + prefix + "-q -u top.spin": {files: map[string]string{"top.binary": fixtureImage}},
	}
}

// judgeWith judges every leg of the named case of area that runner is sent,
// PNut-Fusion's compiler also the corrected legs with no golden, and returns
// the problems.
func judgeWith(t *testing.T, area, name string, runner Runner) []string {
	t.Helper()
	m, err := p1run.Load(area, p1run.Focused)
	if err != nil {
		t.Fatal(err)
	}
	judged, noGolden, _ := p1Legs(area, m, p1run.Focused, p1Full)
	if isOwn(runner) {
		judged, _ = judgeCorrected(judged, noGolden)
	}
	var problems []string
	for _, leg := range judged {
		if leg.c.Name == name {
			problems = append(problems, leg.judge(t, runner, nil)...)
		}
	}
	return problems
}

func ptr(s string) *string { return &s }

// TestP1ExpectedFilesJudgeOurCompiler holds PNut-Fusion's compiler to a
// corrected run's expected file, where one exists, and to its goldens
// elsewhere; a reference compiler is held to the goldens and never reads an
// expected file.
func TestP1ExpectedFilesJudgeOurCompiler(t *testing.T) {
	own := func(listing string) Runner {
		return ownCannedRunner{&cannedRunner{answers: correctedAnswers(true, listing)}}
	}
	reference := func(listing string) Runner { return &cannedRunner{answers: correctedAnswers(false, listing)} }

	t.Run("the corrected answer passes", func(t *testing.T) {
		if problems := judgeWith(t, writeCorrectedArea(t, nil), "fix", own(correctedListing)); len(problems) != 0 {
			t.Errorf("problems %q", problems)
		}
	})
	t.Run("the reference's answer fails, naming the expected file", func(t *testing.T) {
		requireProblem(t, judgeWith(t, writeCorrectedArea(t, nil), "fix", own(referenceListing)),
			"fix/top.loud.v.stdout.EXPECT: stdout less the banner differs")
	})
	t.Run("a mutated expected file fails and names its file", func(t *testing.T) {
		area := writeCorrectedArea(t, map[string]*string{"fix/top.loud.v.stdout.EXPECT": ptr(changeByte(correctedListing, 20))})
		problems := judgeWith(t, area, "fix", own(correctedListing))
		requireProblem(t, problems, "fix/top.loud.v.stdout.EXPECT: stdout less the banner differs")
		for _, p := range problems {
			if !strings.HasPrefix(p, "fix/top.loud.v.stdout.EXPECT:") {
				t.Errorf("a problem that does not name the expected file: %s", p)
			}
		}
	})
	t.Run("a reference ignores the expected file and passes on the golden", func(t *testing.T) {
		area := writeCorrectedArea(t, map[string]*string{"fix/top.loud.v.stdout.EXPECT": ptr("not what anyone prints\n")})
		if problems := judgeWith(t, area, "fix", reference(referenceListing)); len(problems) != 0 {
			t.Errorf("the reference's own answer: problems %q", problems)
		}
		requireProblem(t, judgeWith(t, area, "fix", reference(correctedListing)),
			"fix/top.loud.v.stdout.GOLD: stdout less the banner differs")
	})
	t.Run("an absent file with the artifact produced fails", func(t *testing.T) {
		area := writeCorrectedArea(t, map[string]*string{"fix/top.loud.v.binary.EXPECT-ABSENT": ptr("")})
		requireProblem(t, judgeWith(t, area, "fix", own(correctedListing)),
			"fix/top.loud.v.binary.EXPECT-ABSENT (absent): the run must write no image, but top.binary exists")
		noImage := correctedAnswers(true, correctedListing)
		a := noImage["fix: --openspin -v top.spin"]
		a.files = nil
		noImage["fix: --openspin -v top.spin"] = a
		if problems := judgeWith(t, area, "fix", ownCannedRunner{&cannedRunner{answers: noImage}}); len(problems) != 0 {
			t.Errorf("no image written: problems %q", problems)
		}
	})
	t.Run("a corrected run with no golden is judged on our compiler only", func(t *testing.T) {
		area := writeCorrectedArea(t, nil)
		if problems := judgeWith(t, area, "undefined", own(correctedListing)); len(problems) != 0 {
			t.Errorf("problems %q", problems)
		}
		wrong := correctedAnswers(true, correctedListing)
		wrong["undefined: --openspin -q -u top.spin"] = cannedAnswer{result: Result{ExitCode: 1, Stdout: []byte("top.spin(1:1) : error : x\n")}}
		requireProblem(t, judgeWith(t, area, "undefined", ownCannedRunner{&cannedRunner{answers: wrong}}),
			"undefined/top.u.binary.EXPECT: the compile must succeed")

		suites := []P1Suite{{Name: "AREA", Dir: filepath.Base(area)}}
		for _, tc := range []struct {
			name   string
			runner *cannedRunner
			own    bool
		}{
			{"own", &cannedRunner{answers: correctedAnswers(true, correctedListing)}, true},
			{"reference", &cannedRunner{answers: correctedAnswers(false, referenceListing)}, false},
		} {
			var runner Runner = tc.runner
			if tc.own {
				runner = ownCannedRunner{tc.runner}
			}
			var out lockedWriter
			t.Run(tc.name, func(t *testing.T) {
				runP1(t, runner, filepath.Dir(area), suites, p1Full, &out)
			})
			sent := slices.ContainsFunc(tc.runner.calls, func(c string) bool { return strings.HasPrefix(c, "undefined:") })
			if sent != tc.own {
				t.Errorf("own %v: the corrected run with no golden was sent: %v (calls %q)", tc.own, sent, tc.runner.calls)
			}
			if reported := strings.Contains(out.String(), "undefined [top.spin quiet unused]: entry 4"); reported == tc.own {
				t.Errorf("own %v: the leg is reported as having no golden: %v (%q)", tc.own, reported, out.String())
			}
		}
	})
}

// TestP1ExpectedFilesAreHeldToTheirRuns loads the corrected area with one rule
// broken at a time: a correction with no expected file, and an expected file
// with no corrected run, each fail the load and name the file or the case.
func TestP1ExpectedFilesAreHeldToTheirRuns(t *testing.T) {
	if _, err := p1run.Load(writeCorrectedArea(t, nil), p1run.Focused); err != nil {
		t.Fatalf("the conforming area: %v", err)
	}
	for _, tc := range []struct {
		name string
		edit map[string]*string
		want string
	}{
		{"corrects= without an expected file", map[string]*string{"fix/top.loud.v.stdout.EXPECT": nil},
			"AREA-tests/fix: the run on line 3 carries corrects=47 and has no expected file"},
		{"an orphan expected file", map[string]*string{"fix/top.binary.EXPECT": ptr(fixtureImage)},
			"AREA-tests/fix/top.binary.EXPECT: expected file stands for no golden of a run of case fix"},
		{"a corrected run with no golden and no outcome", map[string]*string{"undefined/top.u.binary.EXPECT": nil, "undefined/top.u.stderr.EXPECT": ptr("x\n")},
			"AREA-tests/undefined: the run on line 7 carries no-golden=4 and corrects=4, and has no .EXPECT file for how it ends"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, err := p1run.Load(writeCorrectedArea(t, tc.edit), p1run.Focused)
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Errorf("error %v does not hold %q", err, tc.want)
			}
		})
	}
}

// TestP1RunnerFromEnv holds each setting of the two variables to what TestP1
// does with it.
func TestP1RunnerFromEnv(t *testing.T) {
	compiler := filepath.Join(t.TempDir(), "openspin")
	if err := os.WriteFile(compiler, nil, 0o755); err != nil {
		t.Fatal(err)
	}
	env := func(vars map[string]string) func(string) string {
		return func(name string) string { return vars[name] }
	}
	t.Run("unset skips", func(t *testing.T) {
		runner, skip, err := p1RunnerFromEnv(env(nil))
		if err != nil || !strings.HasPrefix(skip, p1CompilerEnv+" is not set") || runner.Path != "" {
			t.Errorf("got %+v, %q, %v; want a skip naming %s", runner, skip, err, p1CompilerEnv)
		}
	})
	t.Run("unset with require-refs fails", func(t *testing.T) {
		_, skip, err := p1RunnerFromEnv(env(map[string]string{p1RequireRefsEnv: "1"}))
		if err == nil || skip != "" || !strings.Contains(err.Error(), p1CompilerEnv) {
			t.Errorf("got %q, %v; want an error naming %s", skip, err, p1CompilerEnv)
		}
	})
	t.Run("a missing file fails", func(t *testing.T) {
		missing := filepath.Join(t.TempDir(), "absent")
		_, skip, err := p1RunnerFromEnv(env(map[string]string{p1CompilerEnv: missing}))
		if err == nil || skip != "" || !strings.Contains(err.Error(), missing) {
			t.Errorf("got %q, %v; want an error naming %s", skip, err, missing)
		}
	})
	t.Run("a folder fails", func(t *testing.T) {
		if _, _, err := p1RunnerFromEnv(env(map[string]string{p1CompilerEnv: t.TempDir()})); err == nil {
			t.Error("a folder was taken for the compiler")
		}
	})
	t.Run("a file is the runner", func(t *testing.T) {
		for _, vars := range []map[string]string{
			{p1CompilerEnv: compiler},
			{p1CompilerEnv: compiler, p1RequireRefsEnv: "1"},
		} {
			runner, skip, err := p1RunnerFromEnv(env(vars))
			if err != nil || skip != "" || runner.Path != compiler {
				t.Errorf("%v: got %+v, %q, %v; want the runner %s", vars, runner, skip, err, compiler)
			}
		}
	})
	t.Run("a relative path is made absolute", func(t *testing.T) {
		cwd, err := os.Getwd()
		if err != nil {
			t.Fatal(err)
		}
		rel, err := filepath.Rel(cwd, compiler)
		if err != nil {
			t.Fatal(err)
		}
		runner, _, err := p1RunnerFromEnv(env(map[string]string{p1CompilerEnv: rel}))
		if err != nil || runner.Path != compiler {
			t.Errorf("%s: got %+v, %v; want the absolute path %s", rel, runner, err, compiler)
		}
	})
}

// TestP1NestedTopResolvesItsChildrenThere compiles the fixture's top in a
// nested folder with the reference compiler, when p1CompilerEnv names one,
// from the case folder and from the nested folder: OpenSpin finds the child
// beside the top. Without the child, the compile fails.
func TestP1NestedTopResolvesItsChildrenThere(t *testing.T) {
	runner, skip, err := p1RunnerFromEnv(os.Getenv)
	if err != nil {
		t.Fatal(err)
	}
	if skip != "" {
		t.Skip(skip)
	}
	area := filepath.Join(p1FixtureRoot, "CLI-tests")
	m, err := p1corpus.Load(area)
	if err != nil {
		t.Fatal(err)
	}
	c, ok := m.Case("top_in_subdir")
	if !ok {
		t.Fatal("the fixture has no case top_in_subdir")
	}
	for _, run := range c.Runs {
		names, err := p1run.NamesOf(run, p1run.Focused)
		if err != nil {
			t.Fatal(err)
		}
		args, err := p1run.OpenSpinArgs(run)
		if err != nil {
			t.Fatal(err)
		}
		dst := t.TempDir()
		work, err := p1run.Stage(area, m, c, run, dst)
		if err != nil {
			t.Fatal(err)
		}
		r := runner.Run(work, args)
		if r.ExitCode != 0 || !fileExists(filepath.Join(work, filepath.FromSlash(names.Output))) {
			t.Errorf("%s: exit %d, %s written: %v\n%s%s", run.ID(), r.ExitCode, names.Output,
				fileExists(filepath.Join(work, filepath.FromSlash(names.Output))), r.Stdout, r.Stderr)
		}
		if err := os.Remove(filepath.Join(dst, c.Name, "sub", "child.spin")); err != nil {
			t.Fatal(err)
		}
		_ = os.Remove(filepath.Join(work, filepath.FromSlash(names.Output)))
		if r := runner.Run(work, args); r.ExitCode == 0 {
			t.Errorf("%s: compiled without the child\n%s", run.ID(), r.Stdout)
		}
	}
}
