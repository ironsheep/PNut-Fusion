package regress

import (
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/ironsheep/PNut-Fusion/internal/p1corpus"
	"github.com/ironsheep/PNut-Fusion/internal/regress/p1run"
	"github.com/ironsheep/PNut-Fusion/internal/regress/spinc"
)

// The spinc detector is proven on the P1 fixture corpus (p1_fixture_test.go).
// A canned runner answers each run as a spinc that disagrees with the fixture
// goldens in the ways below, after checking that the files the compile reads
// were staged.

// spincRejection is what spinc prints and returns for a source it rejects.
var spincRejection = Result{
	ExitCode: 1,
	Stdout:   []byte("Spin Tools Compiler - Version 0.58.1\n\nCompiling...\ntop.spin: 14:9 : error : spinc's own words\n"),
}

// spincAccepted is what spinc prints and returns for a source it compiles.
var spincAccepted = Result{Stdout: []byte("Compiling...\ntop.spin\nProgram size is 40 bytes\nDone.\n")}

// spincFixtureAnswers answers the five legs of the fixture corpus that spinc
// can carry out:
//
//   - the default compile of cognew_order_fail, which OpenSpin compiles:
//     spinc rejects it;
//   - its unused compile, which OpenSpin rejects: spinc rejects it too;
//   - the unused compile of the top in the nested folder: a longer image;
//   - the same compile from the nested folder: a changed byte;
//   - the unused compile of the demo package, with its include folders: the
//     same image.
func spincFixtureAnswers() map[string]cannedAnswer {
	nested := "stand-in program image: top_in_subdir, sub/top.spin quiet unused\n"
	same := "stand-in program image: top_in_subdir, dir=sub top.spin quiet unused\n"
	return map[string]cannedAnswer{
		"cognew_order_fail: -b -o top top.spin":    {result: spincRejection},
		"cognew_order_fail: -b -u -o top top.spin": {result: spincRejection},
		"top_in_subdir: -b -u -o sub/top sub/top.spin": {
			result: spincAccepted,
			needs:  []string{"sub/top.spin", "sub/child.spin"},
			files:  map[string]string{"sub/top.binary": nested + "padding\n"},
		},
		"sub: -b -u -o top top.spin": {
			result: spincAccepted,
			needs:  []string{"top.spin", "child.spin"},
			files:  map[string]string{"top.binary": changeByte(same, 10)},
		},
		"demo_pkg: -b -u -L ../lib2 -L ../lib -o Demo Demo.spin": {
			result: spincAccepted,
			needs:  demoNeeds,
			files:  map[string]string{"Demo.binary": "stand-in program image: demo_pkg, Demo.spin quiet unused\n"},
		},
	}
}

// spincFixtureObservations are the observations the fixture answers give,
// in the order of their cases and legs, each with the start of its detail.
var spincFixtureObservations = []struct {
	caseName, leg string
	kind          spinc.Kind
	detail        string
}{
	{"CLI-tests/top_in_subdir/sub/top.spin", "unused", spinc.SpincLarger, "spinc against OpenSpin: 73 bytes against 65"},
	{"CLI-tests/top_in_subdir/sub/top.spin", "unused dir=sub", spinc.ImageSameSize, "spinc against OpenSpin: 69 bytes against 69, first difference at byte 10"},
	{"PROGRAMS/demo_pkg/Demo.spin", "unused", "", ""},
	{"UNUSED-tests/cognew_order_fail/top.spin", "default", spinc.SpincRejects, "top.spin: 14:9 : error : spinc's own words"},
	{"UNUSED-tests/cognew_order_fail/top.spin", "unused", "", ""},
}

// runSpincFixture runs the fixture corpus through runP1Spinc with a canned
// runner holding answers and returns the run, the runner and the report the
// suites wrote.
func runSpincFixture(t *testing.T, answers map[string]cannedAnswer) (*spincRun, *cannedRunner, string) {
	t.Helper()
	runner := &cannedRunner{answers: answers}
	var run spincRun
	var out lockedWriter
	t.Run("fixture", func(t *testing.T) {
		runP1Spinc(t, runner, p1FixtureRoot, p1FixtureSuites, &run, &out)
	})
	return &run, runner, out.String()
}

// TestP1SpincFixtureObservations runs the fixture corpus with a canned spinc:
// exactly the five legs spinc can carry out are compiled, each is observed
// with the kind the answers give it, a leg both reject agrees, and every leg
// spinc cannot carry out is reported, not compiled.
func TestP1SpincFixtureObservations(t *testing.T) {
	run, runner, report := runSpincFixture(t, spincFixtureAnswers())
	if len(run.faults) != 0 {
		t.Errorf("faults %q", run.faults)
	}
	slices.Sort(runner.calls)
	if want := slices.Sorted(maps.Keys(spincFixtureAnswers())); !slices.Equal(runner.calls, want) {
		t.Errorf("compiled %q, want %q", runner.calls, want)
	}
	obs, notes, notCompared := run.results()
	slices.SortFunc(obs, func(a, b spinc.Observation) int {
		return strings.Compare(a.Case+"\x00"+a.Leg, b.Case+"\x00"+b.Leg)
	})
	if len(obs) != len(spincFixtureObservations) {
		t.Fatalf("observed %d legs, want %d: %+v", len(obs), len(spincFixtureObservations), obs)
	}
	for i, want := range spincFixtureObservations {
		got := obs[i]
		if got.Case != want.caseName || got.Leg != want.leg || got.Kind != want.kind || !strings.HasPrefix(got.Detail, want.detail) {
			t.Errorf("observation %d is %+v, want %s [%s] %q %q...", i, got, want.caseName, want.leg, want.kind, want.detail)
		}
	}
	for _, want := range []string{
		"P1 UNUSED: 3 legs are not compared with spinc: 1 with no golden, 2 outside the spinc outcome-and-binary mode\n",
		"P1 CLI: 2 legs are not compared with spinc: 0 with no golden, 2 outside the spinc outcome-and-binary mode\n",
		"P1 PROGRAMS: 1 leg is not compared with spinc: 0 with no golden, 1 outside the spinc outcome-and-binary mode\n",
	} {
		if !strings.Contains(report, want) {
			t.Errorf("the report lacks %q; it is %q", want, report)
		}
	}
	if len(notes) != 2 || notes[1] != "legs not compared with spinc: 6" {
		t.Errorf("notes %q, want 6 legs not compared with spinc", notes)
	}
	wantLeft := []string{
		"not compared (no golden): UNUSED-tests/um_string_call/top.spin [top.spin unused listing]",
		"not compared (outside the mode): CLI-tests/eeprom_forms [raw: -M65536 -e -q -o {out} top.spin]",
		"not compared (outside the mode): CLI-tests/eeprom_forms/top.spin [top.spin quiet eeprom eeprom-size=65536]",
		"not compared (outside the mode): PROGRAMS/demo_pkg/Demo.spin [Demo.spin unused listing include=../lib2 include=../lib]",
		"not compared (outside the mode): UNUSED-tests/um_string_call/ctl.spin [ctl.spin unused listing]",
		"not compared (outside the mode): UNUSED-tests/ume_verbose/top.spin [top.spin unused tree]",
	}
	if !slices.Equal(notCompared, wantLeft) {
		t.Errorf("not compared %q, want %q", notCompared, wantLeft)
	}
	list := spinc.FormatObserved(obs, notes, notCompared)
	if !strings.HasSuffix(list, "# "+wantLeft[len(wantLeft)-1]+"\n") || strings.Count(list, "\n# not compared (") != 6 {
		t.Errorf("the list does not end with the six legs not compared:\n%s", list)
	}
}

// TestP1SpincFixtureBaseline holds the fixture observations to baselines: the
// one that lists exactly the disagreements passes, and each change to it that
// the detector exists to catch is reported by the case and the leg.
func TestP1SpincFixtureBaseline(t *testing.T) {
	run, _, _ := runSpincFixture(t, spincFixtureAnswers())
	obs, _, _ := run.results()
	const exact = "# the disagreements of the canned spinc\n" +
		"CLI-tests/top_in_subdir/sub/top.spin\tunused\tU-STUB\n" +
		"CLI-tests/top_in_subdir/sub/top.spin\tunused dir=sub\tPI\n" +
		"UNUSED-tests/cognew_order_fail/top.spin\tdefault\tREJ-ATAT\n"
	parse := func(text string) []spinc.Entry {
		entries, err := spinc.ParseBaseline("scratch", strings.NewReader(text))
		if err != nil {
			t.Fatal(err)
		}
		return entries
	}
	if problems := spinc.Compare(parse(exact), obs); len(problems) != 0 {
		t.Fatalf("the exact baseline has problems: %q", problems)
	}
	for _, tc := range []struct {
		name, from, to, want string
	}{
		{"a case moved to a class that cannot show its kind",
			"cognew_order_fail/top.spin\tdefault\tREJ-ATAT", "cognew_order_fail/top.spin\tdefault\tU-STUB",
			"UNUSED-tests/cognew_order_fail/top.spin [default]: in the baseline as U-STUB, which does not admit spinc-rejects"},
		{"a case moved from an image class to a rejection class",
			"top.spin\tunused dir=sub\tPI", "top.spin\tunused dir=sub\tREJ-BOM",
			"CLI-tests/top_in_subdir/sub/top.spin [unused dir=sub]: in the baseline as REJ-BOM, which does not admit image-differs-same-size"},
		{"a disagreement the baseline lacks",
			"CLI-tests/top_in_subdir/sub/top.spin\tunused\tU-STUB\n", "",
			"CLI-tests/top_in_subdir/sub/top.spin [unused]: new disagreement, image-differs-spinc-larger: spinc against OpenSpin: 73 bytes against 65"},
		{"a leg listed that now agrees",
			"UNUSED-tests/cognew_order_fail/top.spin\tdefault\tREJ-ATAT\n",
			"UNUSED-tests/cognew_order_fail/top.spin\tdefault\tREJ-ATAT\nPROGRAMS/demo_pkg/Demo.spin\tunused\tPI\n",
			"PROGRAMS/demo_pkg/Demo.spin [unused]: in the baseline as PI but now agrees with OpenSpin"},
		{"a leg listed that is not judged",
			"UNUSED-tests/cognew_order_fail/top.spin\tdefault\tREJ-ATAT\n",
			"UNUSED-tests/cognew_order_fail/top.spin\tdefault\tREJ-ATAT\nPROGRAMS/gone/Top.spin\tdefault\tPI\n",
			"PROGRAMS/gone/Top.spin [default]: in the baseline as PI but not judged in this run"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if !strings.Contains(exact, tc.from) {
				t.Fatalf("the exact baseline lacks %q", tc.from)
			}
			scratch := strings.Replace(exact, tc.from, tc.to, 1)
			problems := spinc.Compare(parse(scratch), obs)
			if len(problems) != 1 || !strings.HasPrefix(problems[0], tc.want) {
				t.Errorf("problems %q, want one starting %q", problems, tc.want)
			}
		})
	}
}

// observeFixtureLeg observes the default compile of cognew_order_fail with
// the tool's one answer, and returns the observation and the error.
func observeFixtureLeg(t *testing.T, answer cannedAnswer) (spinc.Observation, error) {
	t.Helper()
	area := filepath.Join(p1FixtureRoot, "UNUSED-tests")
	m, err := p1corpus.Load(area)
	if err != nil {
		t.Fatal(err)
	}
	judged, _, _ := p1Legs(area, m, p1run.Focused, p1SpincOutcome)
	for _, leg := range judged {
		if leg.c.Name == "cognew_order_fail" && !leg.run.Has(p1corpus.Unused) {
			tool := &cannedRunner{answers: map[string]cannedAnswer{"cognew_order_fail: -b -o top top.spin": answer}}
			return leg.observeSpinc(tool, t.TempDir())
		}
	}
	t.Fatal("the fixture has no default compile of cognew_order_fail")
	return spinc.Observation{}, nil
}

// TestP1SpincToolFaultsAreNotFindings runs a leg whose tool does not behave as
// a compiler: each way is an error, never a rejection, so no list can pass by
// every case being "rejected" by a tool that was never a compiler.
func TestP1SpincToolFaultsAreNotFindings(t *testing.T) {
	image := map[string]string{"top.binary": fixtureImage}
	for _, tc := range []struct {
		name   string
		answer cannedAnswer
		want   string
	}{
		{"a tool that does not start", cannedAnswer{result: Result{ExitCode: -1, Stderr: []byte("fork/exec: no such file")}},
			"the tool did not behave as a compiler"},
		{"an exit 1 with no output", cannedAnswer{result: Result{ExitCode: 1}},
			"exit 1 with no diagnostic line, so not a rejected source"},
		{"an exit 1 with only the banner", cannedAnswer{result: Result{ExitCode: 1, Stdout: []byte("Spin Tools Compiler - Version 0.58.1\n")}},
			"exit 1 with no diagnostic line"},
		{"an exit 0 that writes no image", cannedAnswer{result: Result{}},
			"exit 0 but no image was written at top.binary"},
		{"a rejection that writes an image", cannedAnswer{result: spincRejection, files: image},
			"rejected the source but wrote top.binary"},
		{"another exit code", cannedAnswer{result: Result{ExitCode: 139, Stderr: []byte("Segmentation fault")}},
			"the tool did not behave as a compiler"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			o, err := observeFixtureLeg(t, tc.answer)
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("got %+v, %v; want an error holding %q", o, err, tc.want)
			}
			if o.Disagrees() {
				t.Errorf("a fault produced the finding %+v", o)
			}
			if !strings.Contains(err.Error(), "spinc -b -o top top.spin") {
				t.Errorf("the error does not name the command: %v", err)
			}
		})
	}
	for _, tc := range []struct {
		name, stdout, want string
	}{
		{"an exception after Compiling...", "Spin Tools Compiler - Version 0.58.1\n\nCompiling...\njava.lang.ArrayIndexOutOfBoundsException: Index 0 out of bounds for length 0\n\tat x.y(Z.java:36)\n",
			"java.lang.ArrayIndexOutOfBoundsException: Index 0 out of bounds for length 0"},
		{"only a warning after Compiling...", "Spin Tools Compiler - Version 0.58.1\n\nCompiling...\ntop.spin: 4:4 : warning : method \"_free\" is not used\n",
			"spinc exited 1 with no diagnostic and no exception"},
	} {
		t.Run(tc.name+" is spinc-fails, not a rejection", func(t *testing.T) {
			o, err := observeFixtureLeg(t, cannedAnswer{result: Result{ExitCode: 1, Stdout: []byte(tc.stdout)}})
			if err != nil {
				t.Fatal(err)
			}
			if o.Kind != spinc.SpincFails || o.Detail != tc.want {
				t.Errorf("got %+v; want kind %s, detail %q", o, spinc.SpincFails, tc.want)
			}
		})
	}
	t.Run("an exit 1 after Compiling... that writes an image is a fault", func(t *testing.T) {
		o, err := observeFixtureLeg(t, cannedAnswer{result: Result{ExitCode: 1, Stdout: []byte("Compiling...\n")}, files: image})
		if err == nil || o.Disagrees() {
			t.Errorf("got %+v, %v; want a fault", o, err)
		}
	})
	t.Run("a compile that agrees is not a fault", func(t *testing.T) {
		o, err := observeFixtureLeg(t, cannedAnswer{result: spincAccepted, files: image})
		if err != nil || o.Disagrees() {
			t.Errorf("got %+v, %v; want agreement", o, err)
		}
	})
}

// TestP1SpincLegWithoutGoldenIsAnError requires a leg with neither golden to
// be an error: nothing says what OpenSpin did, so there is nothing to
// disagree with.
func TestP1SpincLegWithoutGoldenIsAnError(t *testing.T) {
	area := stageFixtureArea(t, "UNUSED-tests")
	for _, name := range []string{"top.binary.GOLD"} {
		if err := os.Remove(filepath.Join(area, "cognew_order_fail", name)); err != nil {
			t.Fatal(err)
		}
	}
	m, err := p1corpus.Load(area)
	if err != nil {
		t.Fatal(err)
	}
	judged, _, _ := p1Legs(area, m, p1run.Focused, p1SpincOutcome)
	for _, leg := range judged {
		if leg.c.Name != "cognew_order_fail" || leg.run.Has(p1corpus.Unused) {
			continue
		}
		tool := &cannedRunner{answers: spincFixtureAnswers()}
		o, err := leg.observeSpinc(tool, t.TempDir())
		if err == nil || !strings.Contains(err.Error(), "the run has no golden: neither top.binary.GOLD nor top.errout.GOLD exists") {
			t.Errorf("got %+v, %v; want a no-golden error", o, err)
		}
		return
	}
	t.Fatal("no default compile of cognew_order_fail")
}

// TestP1SpincNestedTopWritesWhereOpenSpinWould compiles the fixture's top in
// a nested folder with the real spinc, when p1SpincEnv names one, from the
// case folder and from the nested folder: each compile succeeds and writes
// the image at the file the golden names are built for.
func TestP1SpincNestedTopWritesWhereOpenSpinWould(t *testing.T) {
	tool, skip, err := p1SpincFromEnv(os.Getenv)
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
		args, err := p1run.SpincArgs(run)
		if err != nil {
			t.Fatal(err)
		}
		work, err := p1run.Stage(area, m, c, run, t.TempDir())
		if err != nil {
			t.Fatal(err)
		}
		r := tool.Run(work, args)
		if _, compiled, err := spincOutcome(r, filepath.Join(work, filepath.FromSlash(names.Output))); err != nil || !compiled {
			t.Errorf("%s: compiled %v, %v", run.ID(), compiled, err)
		}
	}
}

func TestCheckSpincLevel(t *testing.T) {
	banner := Result{ExitCode: 1, Stdout: []byte("Spin Tools Compiler - Version 0.58.1\nCopyright (c) 2021-26 ...\n\nusage: spinc [options]\n")}
	if err := checkSpincLevel(banner); err != nil {
		t.Errorf("the usage screen of the pinned release: %v", err)
	}
	for _, tc := range []struct {
		name string
		r    Result
	}{
		{"a tool that exits 1 at once with no output", Result{ExitCode: 1}},
		{"a tool that exits 0 with no output", Result{}},
		{"a tool that does not start", Result{ExitCode: -1, Stderr: []byte("no such file")}},
		{"another release", Result{ExitCode: 1, Stdout: []byte("Spin Tools Compiler - Version 0.59.0\n")}},
		{"the banner with exit 0", Result{Stdout: banner.Stdout}},
	} {
		if err := checkSpincLevel(tc.r); err == nil {
			t.Errorf("%s was accepted as spinc 0.58.1", tc.name)
		}
	}
}

func TestP1SpincFromEnv(t *testing.T) {
	tool := filepath.Join(t.TempDir(), "spinc")
	if err := os.WriteFile(tool, nil, 0o755); err != nil {
		t.Fatal(err)
	}
	env := func(vars map[string]string) func(string) string {
		return func(name string) string { return vars[name] }
	}
	if _, skip, err := p1SpincFromEnv(env(nil)); err != nil || !strings.HasPrefix(skip, p1SpincEnv+" is not set") {
		t.Errorf("unset: skip %q, error %v", skip, err)
	}
	if _, _, err := p1SpincFromEnv(env(map[string]string{p1RequireRefsEnv: "1"})); err == nil || !strings.Contains(err.Error(), p1SpincEnv) {
		t.Errorf("unset and required: error %v, want one naming %s", err, p1SpincEnv)
	}
	missing := filepath.Join(t.TempDir(), "absent-spinc")
	if _, _, err := p1SpincFromEnv(env(map[string]string{p1SpincEnv: missing})); err == nil || !strings.Contains(err.Error(), missing) {
		t.Errorf("a missing file: error %v, want one naming %s", err, missing)
	}
	if r, skip, err := p1SpincFromEnv(env(map[string]string{p1SpincEnv: tool})); err != nil || skip != "" || r.Path != tool {
		t.Errorf("a file: %+v, %q, %v", r, skip, err)
	}
}
