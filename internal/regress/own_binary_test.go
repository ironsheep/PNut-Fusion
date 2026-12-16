package regress

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/ironsheep/PNut-Fusion/internal/p1corpus"
	"github.com/ironsheep/PNut-Fusion/internal/regress/p1run"
)

// answeringRunner stands in for a compiler that answers -V with versionOut and
// exits with code, and records every command line it is given.
type answeringRunner struct {
	versionOut string
	code       int
	mu         sync.Mutex
	calls      [][]string
}

func (*answeringRunner) Name() string { return "answering runner" }

func (a *answeringRunner) Run(_ string, args []string) Result {
	a.mu.Lock()
	a.calls = append(a.calls, slices.Clone(args))
	a.mu.Unlock()
	if len(args) == 1 && args[0] == "-V" {
		return Result{ExitCode: a.code, Stdout: []byte(a.versionOut)}
	}
	return Result{}
}

const (
	ownVersionLine   = "pnuts v0.2.0-3-gabc1234-dirty (Spin2 v41–v55)\n"
	aliasVersionLine = "pnut-fusion v0.2.0-3-gabc1234-dirty (Spin2 v41–v55)\n"
	openSpinVersionV = "Propeller Spin/PASM Compiler 'OpenSpin' (c)2012-2018 Parallax Inc. DBA Parallax Semiconductor.\nVersion 1.00.81 Compiled on Dec  7 2026 09:15:42\n"
)

// TestIdentifyTellsOurBinaryFromAReference holds what Identify makes of each
// compiler's -V.
func TestIdentifyTellsOurBinaryFromAReference(t *testing.T) {
	for _, tc := range []struct {
		name string
		out  string
		code int
		own  bool
	}{
		{"pnuts", ownVersionLine, 0, true},
		{"pnut-fusion alias", aliasVersionLine, 0, true},
		{"pnut-ts", "PNut-TS: v1.55.13\n", 0, false},
		{"OpenSpin", openSpinVersionV, 1, false},
		{"nothing", "", 0, false},
		{"pnuts failing", ownVersionLine, 1, false},
		{"a name that merely contains ours", "my pnuts v1\n", 0, false},
	} {
		runner := Identify(&answeringRunner{versionOut: tc.out, code: tc.code})
		if got := isOwn(runner); got != tc.own {
			t.Errorf("%s: own = %v, want %v", tc.name, got, tc.own)
		}
		wantDeclared := tc.own
		if got := declarationsFor(runner) != nil; got != wantDeclared {
			t.Errorf("%s: declared differences applied = %v, want %v", tc.name, got, wantDeclared)
		}
	}
	if !isOwn(InProcess{}) || declarationsFor(InProcess{}) == nil {
		t.Error("the in-process compiler is not ours")
	}
	if isOwn(External{Path: "/usr/local/bin/pnut-ts"}) {
		t.Error("an External that was not asked for -V is taken for ours")
	}
}

// TestOwnVersionCheck holds a binary's -V to the version the build stamped.
func TestOwnVersionCheck(t *testing.T) {
	for _, tc := range []struct {
		name    string
		stamped string
		out     string
		ok      bool
	}{
		{"the stamped version", "0.2.0-3-gabc1234-dirty", ownVersionLine, true},
		{"the alias", "0.2.0-3-gabc1234-dirty", aliasVersionLine, true},
		{"a release", "0.2.0", "pnuts v0.2.0 (Spin2 v41–v55)\n", true},
		{"no suffix", "0.2.0", "pnuts v0.2.0\n", true},
		{"another build", "0.2.0-3-gabc1234", ownVersionLine, false},
		{"a longer version", "0.2", "pnuts v0.2.0 (Spin2 v41–v55)\n", false},
		{"a reference", "0.2.0", "PNut-TS: v1.55.13\n", false},
		{"nothing stamped", "", ownVersionLine, false},
	} {
		err := checkOwnBinary(&answeringRunner{versionOut: tc.out}, tc.stamped)
		if (err == nil) != tc.ok {
			t.Errorf("%s: %v, want ok = %v", tc.name, err, tc.ok)
		}
	}
	err := checkOwnBinary(&answeringRunner{versionOut: ownVersionLine}, "9.9.9")
	if err == nil || !strings.Contains(err.Error(), "9.9.9") || !strings.Contains(err.Error(), "0.2.0-3-gabc1234-dirty") {
		t.Errorf("a mismatch must print both strings; got %v", err)
	}
}

// TestP1ArgvOpenSpinFirst holds every run of the P1 corpus: a run sent to our
// binary starts with --openspin, and a run sent to a reference never has it.
func TestP1ArgvOpenSpinFirst(t *testing.T) {
	own := Identified{Runner: &answeringRunner{}, Own: true}
	reference := Identified{Runner: &answeringRunner{}, Own: false}
	root := p1CorpusRoot(t)
	runs := 0
	for _, suite := range P1Suites {
		m, err := p1corpus.Load(filepath.Join(root, suite.Dir))
		if err != nil {
			t.Fatal(err)
		}
		for _, c := range m.Cases {
			for _, run := range c.Runs {
				runs++
				want, err := p1run.OpenSpinArgs(run)
				if err != nil {
					t.Fatal(err)
				}
				got, err := p1Argv(own, run)
				if err != nil || len(got) == 0 || got[0] != "--openspin" || !slices.Equal(got[1:], want) {
					t.Errorf("%s/%s [%s]: our binary is given %q, want --openspin then %q", suite.Name, c.Name, run.ID(), got, want)
				}
				got, err = p1Argv(reference, run)
				if err != nil || !slices.Equal(got, want) || slices.Contains(got, "--openspin") {
					t.Errorf("%s/%s [%s]: a reference is given %q, want %q", suite.Name, c.Name, run.ID(), got, want)
				}
			}
		}
	}
	if runs == 0 {
		t.Fatal("the P1 corpus has no run")
	}
}

// TestP1JudgeSendsOpenSpinFirst runs the CLI case with runs that name no .spin
// file through leg.judge: the compiler receives --openspin first when it is
// ours, and never when it is a reference.
func TestP1JudgeSendsOpenSpinFirst(t *testing.T) {
	area := filepath.Join(p1CorpusRoot(t), "CLI-tests")
	m, err := p1corpus.Load(area)
	if err != nil {
		t.Fatal(err)
	}
	judged, _, _ := p1Legs(area, m, p1run.Focused, p1Full)
	for _, own := range []bool{true, false} {
		rec := &answeringRunner{}
		runner := Identified{Runner: rec, Own: own}
		legs := 0
		for _, leg := range judged {
			if leg.c.Name == "basic" {
				legs++
				leg.judge(t, runner, nil)
			}
		}
		if legs < 4 {
			t.Fatalf("the basic case has %d judged runs, want 4 or more", legs)
		}
		var empty, help bool
		for _, args := range rec.calls {
			if got := len(args) > 0 && args[0] == "--openspin"; got != own {
				t.Errorf("own = %v: a run was given %q", own, args)
			}
			empty = empty || own && slices.Equal(args, []string{"--openspin"})
			help = help || own && slices.Equal(args, []string{"--openspin", "-h"})
		}
		if own && (!empty || !help) {
			t.Errorf("the runs that name no .spin file did not reach our binary behind --openspin: %q", rec.calls)
		}
	}
}

// TestP1CasesFailAgainstABinaryThatPrintsNothing runs every judged run of one
// area against a stub binary that prints nothing and writes nothing, as a
// binary that is ours (it answers -V) and as one that is not: each run fails,
// so the harness can fail before any area is listed.
func TestP1CasesFailAgainstABinaryThatPrintsNothing(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the stub binary is a shell script")
	}
	stub := func(name, body string) External {
		path := filepath.Join(t.TempDir(), name)
		if err := os.WriteFile(path, []byte("#!/bin/sh\n"+body), 0o755); err != nil {
			t.Fatal(err)
		}
		return External{Path: path}
	}
	area := filepath.Join(p1CorpusRoot(t), "CON-tests")
	m, err := p1corpus.Load(area)
	if err != nil {
		t.Fatal(err)
	}
	judged, _, _ := p1Legs(area, m, p1run.Focused, p1Full)
	if len(judged) == 0 {
		t.Fatal("no judged run in CON-tests")
	}
	for _, tc := range []struct {
		name string
		body string
		own  bool
	}{
		{"silent", "exit 0\n", false},
		{"ours, then silent", "[ \"$1\" = -V ] && echo 'pnuts v9.9.9 (Spin2 v41–v55)'\nexit 0\n", true},
	} {
		runner := Identify(stub("stub", tc.body))
		if isOwn(runner) != tc.own {
			t.Fatalf("%s: own = %v, want %v", tc.name, isOwn(runner), tc.own)
		}
		for _, leg := range judged {
			if problems := leg.judge(t, runner, nil); len(problems) == 0 {
				t.Errorf("%s: %s [%s] passed against a binary that prints nothing", tc.name, leg.c.Name, leg.run.ID())
			}
		}
	}
}

// TestP1ClassOfRuns holds the class a run is put in: -u first, whatever its
// golden, then an error golden, then a report mode, else plain; raw runs by
// their switches.
func TestP1ClassOfRuns(t *testing.T) {
	run := func(terms ...p1corpus.Term) p1corpus.Run {
		r := p1corpus.Run{Top: "top.spin"}
		for _, term := range terms {
			r.Options = append(r.Options, p1corpus.Option{Term: term})
		}
		return r
	}
	for _, tc := range []struct {
		name string
		run  p1corpus.Run
		want P1Class
	}{
		{"quiet", run(p1corpus.Quiet), P1ClassPlain},
		{"no options", run(), P1ClassPlain},
		{"eeprom", run(p1corpus.Quiet, p1corpus.Eeprom), P1ClassPlain},
		{"listing", run(p1corpus.Listing), P1ClassReport},
		{"symbols", run(p1corpus.Quiet, p1corpus.Symbols), P1ClassReport},
		{"doc", run(p1corpus.Doc), P1ClassReport},
		{"tree", run(p1corpus.Quiet, p1corpus.Tree), P1ClassReport},
		{"files", run(p1corpus.Quiet, p1corpus.Files), P1ClassReport},
		{"unused", run(p1corpus.Quiet, p1corpus.Unused), P1ClassReferenceOnly},
		{"unused listing is -u", run(p1corpus.Unused, p1corpus.Listing), P1ClassReferenceOnly},
		{"raw empty", p1corpus.Run{Raw: true}, P1ClassPlain},
		{"raw -h", p1corpus.Run{Raw: true, RawArgs: []string{"-h"}}, P1ClassPlain},
		{"raw -q -o value", p1corpus.Run{Raw: true, RawArgs: []string{"-q", "-o", "-u", "top.spin"}}, P1ClassPlain},
		{"raw -u", p1corpus.Run{Raw: true, RawArgs: []string{"-u", "top.spin"}}, P1ClassReferenceOnly},
		{"raw -v", p1corpus.Run{Raw: true, RawArgs: []string{"-v", "top.spin"}}, P1ClassReport},
		{"raw -I value -t", p1corpus.Run{Raw: true, RawArgs: []string{"-I", "-v", "-t", "top.spin"}}, P1ClassReport},
	} {
		if got := (p1Leg{run: tc.run, kind: p1run.Focused}).class(); got != tc.want {
			t.Errorf("%s: class %s, want %s", tc.name, got, tc.want)
		}
	}

	// -u wins over an error golden: the fixture's -q -u run that fails with
	// OpenSpin is the reference's alone.
	area := filepath.Join(p1FixtureRoot, "UNUSED-tests")
	m, err := p1corpus.Load(area)
	if err != nil {
		t.Fatal(err)
	}
	judged, _, _ := p1Legs(area, m, p1run.Focused, p1Full)
	got := map[string]P1Class{}
	for _, leg := range judged {
		got[leg.c.Name+" ["+leg.run.ID()+"]"] = leg.class()
	}
	want := map[string]P1Class{
		"cognew_order_fail [top.spin quiet]":        P1ClassPlain,
		"cognew_order_fail [top.spin quiet unused]": P1ClassReferenceOnly,
		"um_string_call [ctl.spin unused listing]":  P1ClassReferenceOnly,
		"ume_verbose [top.spin unused tree]":        P1ClassReferenceOnly,
	}
	for k, v := range want {
		if got[k] != v {
			t.Errorf("%s: class %q, want %q", k, got[k], v)
		}
	}
}

// elapsedTime matches the time a summary line gives, in seconds to one decimal,
// with the space before it.
var elapsedTime = regexp.MustCompile(` in [0-9]+\.[0-9]s`)

// TestP1GateRunsListedAreasAndClasses runs the fixture corpus under gates and
// holds which compiles happen and what is reported as held back and as
// reference-only: the fixture's -u runs are never compiled, whatever the gate
// lists, and are counted as reference-only, not as held back.
func TestP1GateRunsListedAreasAndClasses(t *testing.T) {
	refOnly := func(n int) string {
		return fmt.Sprintf("P1: reference-only: %d runs, sent to the reference compiler only: %s\n", n, referenceOnlyReason)
	}
	for _, tc := range []struct {
		name  string
		gate  *p1Gate
		calls []string
		out   string
	}{
		{"plain in every fixture area",
			&p1Gate{areas: []string{"UNUSED", "CLI", "PROGRAMS"}, classes: []P1Class{P1ClassPlain}},
			[]string{
				"cognew_order_fail: -q -e top.spin",
				"cognew_order_fail: -q top.spin",
				"eeprom_forms: -M65536 -e -q -o harness.out top.spin",
				"eeprom_forms: -q -e -M 65536 top.spin",
			},
			"P1: 3 runs executed on the binary; areas listed: UNUSED, CLI, PROGRAMS\n" +
				refOnly(7) +
				"P1: class report is not listed: 0 runs held back\n" +
				"P1: class error is not listed: 0 runs held back\n"},
		{"no area listed",
			&p1Gate{classes: P1Classes},
			nil,
			"P1: 0 runs executed on the binary; areas listed: none\n" + refOnly(7)},
		{"nothing listed",
			&p1Gate{},
			nil,
			"P1: 0 runs executed on the binary; areas listed: none\n" +
				refOnly(7) +
				"P1: class plain is not listed: 3 runs held back\n" +
				"P1: class report is not listed: 0 runs held back\n" +
				"P1: class error is not listed: 0 runs held back\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			runner := &cannedRunner{answers: fixtureAnswers()}
			var out lockedWriter
			t.Run("fixture", func(t *testing.T) {
				runP1Gated(t, runner, p1FixtureRoot, p1FixtureSuites, p1Full, tc.gate, nil, &out)
			})
			slices.Sort(runner.calls)
			if !slices.Equal(runner.calls, tc.calls) {
				t.Errorf("compiled %q, want %q", runner.calls, tc.calls)
			}
			// The report says how long the runs took; the test holds the
			// form of that time and not its value.
			if report := elapsedTime.ReplaceAllString(out.String(), ""); !strings.HasSuffix(report, tc.out) {
				t.Errorf("report %q does not end with %q", out.String(), tc.out)
			}
			if !elapsedTime.MatchString(out.String()) {
				t.Errorf("report %q gives no time in seconds", out.String())
			}
		})
	}
}

// TestP1GateSelection holds the gate's rule on its own: both lists must name
// the run, and a nil gate runs everything.
func TestP1GateSelection(t *testing.T) {
	g := &p1Gate{areas: []string{"CON"}, classes: []P1Class{P1ClassPlain}}
	for _, tc := range []struct {
		gate  *p1Gate
		area  string
		class P1Class
		want  bool
	}{
		{g, "CON", P1ClassPlain, true},
		{g, "CON", P1ClassError, false},
		{g, "VAR", P1ClassPlain, false},
		{nil, "VAR", P1ClassError, true},
		{&p1Gate{}, "CON", P1ClassPlain, false},
		// No list can send the reference-only class to PNut-Fusion's compiler.
		{&p1Gate{areas: []string{"CON"}, classes: []P1Class{P1ClassReferenceOnly}}, "CON", P1ClassReferenceOnly, false},
		{nil, "CON", P1ClassReferenceOnly, true},
	} {
		if got := tc.gate.admits(tc.area, tc.class); got != tc.want {
			t.Errorf("admits(%s, %s) = %v, want %v", tc.area, tc.class, got, tc.want)
		}
	}
}

// TestP1ListsNameRealAreasAndClasses holds the committed lists to areas and
// classes that exist.
func TestP1ListsNameRealAreasAndClasses(t *testing.T) {
	for _, name := range P1EnabledAreas {
		if !slices.ContainsFunc(p1run.Areas, func(a p1run.Area) bool { return a.Name == name }) {
			t.Errorf("P1EnabledAreas names %q, which is not an area", name)
		}
	}
	for _, class := range P1EnabledClasses {
		if !slices.Contains(P1Classes, class) {
			t.Errorf("P1EnabledClasses names %q, which is not a class", class)
		}
	}
}

// TestP1GateNamesWhatItHoldsBack holds the names of the areas and classes a
// gate does not list, and that the committed lists hold nothing back.
func TestP1GateNamesWhatItHoldsBack(t *testing.T) {
	if held := enabledP1Gate().unlisted(); len(held) > 0 {
		t.Errorf("the committed lists hold back %q", held)
	}
	var areas []string
	for _, a := range p1run.Areas {
		if a.Name != "OBJ" {
			areas = append(areas, a.Name)
		}
	}
	gate := &p1Gate{areas: areas, classes: []P1Class{P1ClassPlain, P1ClassReport, P1ClassError}}
	if got, want := gate.unlisted(), []string{"area OBJ"}; !slices.Equal(got, want) {
		t.Errorf("unlisted = %q, want %q", got, want)
	}
	gate.classes = []P1Class{P1ClassPlain}
	if got, want := gate.unlisted(), []string{"area OBJ", "class report", "class error"}; !slices.Equal(got, want) {
		t.Errorf("unlisted = %q, want %q", got, want)
	}
}

// TestP1ReferenceOnlyHidesNoOtherRun holds the reference-only class to the -u
// runs of the P1 corpus: every run whose options include -u is in it, and no
// other run is, so the class cannot keep a run from PNut-Fusion's compiler
// that is not an OpenSpin -u run. A run outside it is sent whenever its area
// and class are listed, and the committed lists list them all. The count of the
// class is logged.
func TestP1ReferenceOnlyHidesNoOtherRun(t *testing.T) {
	root := filepath.Join(repoRoot, filepath.FromSlash(TargetP1.Root))
	gate := enabledP1Gate()
	var referenceOnly, sent int
	for _, suite := range P1Suites {
		area := filepath.Join(root, suite.Dir)
		m, err := p1run.Load(area, suite.Kind)
		if err != nil {
			t.Fatal(err)
		}
		for _, c := range m.Cases {
			for _, run := range c.Runs {
				leg := p1Leg{area: area, kind: suite.Kind, m: m, c: c, run: run}
				asksForUnused := slices.Contains(leg.terms(), p1corpus.Unused)
				class := leg.class()
				switch {
				case asksForUnused && class != P1ClassReferenceOnly:
					t.Errorf("%s/%s [%s] asks for -u and is in class %q", suite.Name, c.Name, run.ID(), class)
				case !asksForUnused && class == P1ClassReferenceOnly:
					t.Errorf("%s/%s [%s] does not ask for -u and is reference-only", suite.Name, c.Name, run.ID())
				}
				switch {
				case class == P1ClassReferenceOnly:
					referenceOnly++
				case gate.admits(suite.Name, class):
					sent++
				default:
					t.Errorf("%s/%s [%s] (class %q) is held back by the committed lists", suite.Name, c.Name, run.ID(), class)
				}
			}
		}
	}
	t.Logf("%d reference-only runs, %d runs sent to the binary", referenceOnly, sent)
}

// TestP1CompilerSelection holds how TestP1 picks its compiler.
func TestP1CompilerSelection(t *testing.T) {
	env := func(vars map[string]string) func(string) string {
		return func(name string) string { return vars[name] }
	}
	runner, skip, err := p1Compiler(env(nil))
	if runner != nil || skip == "" || err != nil {
		t.Errorf("nothing set: %v, %q, %v; want a skip", runner, skip, err)
	}
	runner, skip, err = p1Compiler(env(map[string]string{"PNUT_FUSION_REGRESS": "1"}))
	if _, ok := runner.(InProcess); !ok || skip != "" || err != nil {
		t.Errorf("PNUT_FUSION_REGRESS: %v, %q, %v; want the in-process compiler", runner, skip, err)
	}
	if _, _, err = p1Compiler(env(map[string]string{p1RequireRefsEnv: "1", "PNUT_FUSION_REGRESS": "1"})); err == nil {
		t.Error("require-refs with no compiler named did not fail")
	}
}
