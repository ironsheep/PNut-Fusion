package regress

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/ironsheep/PNut-Fusion/internal/p1corpus"
	"github.com/ironsheep/PNut-Fusion/internal/regress/p1run"
)

// The variables that configure TestP1.
const (
	// p1CompilerEnv names the P1 compiler TestP1 judges. Unset, TestP1
	// skips.
	p1CompilerEnv = "PNUT_FUSION_P1_COMPILER"
	// p1RequireRefsEnv, set to 1, makes an unset p1CompilerEnv a failure,
	// for a gate that must not pass by skipping.
	p1RequireRefsEnv = "PNUT_FUSION_P1_REQUIRE_REFS"
	// p1CorpusEnv names the corpus root TestP1 reads, in place of
	// TargetP1.Root in the repository: a copy of it that a golden capture was
	// written into.
	p1CorpusEnv = "PNUT_FUSION_P1_CORPUS"
)

// ownOpenSpinSwitch is the first argument of every P1 run sent to
// PNut-Fusion's compiler: the manifests are written in OpenSpin's letters.
const ownOpenSpinSwitch = "--openspin"

// p1Argv is the command line that carries out run on runner: OpenSpin's
// arguments (p1run.OpenSpinArgs), with --openspin first for PNut-Fusion's
// compiler and never for a reference.
func p1Argv(runner Runner, run p1corpus.Run) ([]string, error) {
	args, err := p1run.OpenSpinArgs(run)
	if err != nil {
		return nil, err
	}
	if isOwn(runner) {
		return append([]string{ownOpenSpinSwitch}, args...), nil
	}
	return args, nil
}

// TestP1 judges the P1 corpus (P1Suites under TargetP1.Root, or under the
// folder p1CorpusEnv names) against the compiler p1CompilerEnv names, told
// from its own -V. A reference (OpenSpin) must first report the level the
// corpus's REFERENCE names and is sent every run. PNut-Fusion's binary must
// report the version the build stamped into it and is sent the runs whose area
// is in P1EnabledAreas and whose class is in P1EnabledClasses, each with
// --openspin first; the others are counted as held back, and a list that holds
// any back fails the test, since the compiler is then judged on part of the
// corpus. Each run it is sent
// has its line-table leg (checkLines), whose summary is printed at the end.
// The same runs are then sent again on the unified command line
// (runP1Unified). With p1CompilerEnv
// unset and PNUT_FUSION_REGRESS set, the in-process compiler is judged the
// same way.
func TestP1(t *testing.T) {
	runner, skip, err := p1Compiler(os.Getenv)
	if err != nil {
		t.Fatal(err)
	}
	if skip != "" {
		t.Skip(skip)
	}
	root := p1CorpusRoot(t)
	if !isOwn(runner) {
		requireP1ReferenceLevel(t, runner, filepath.Join(root, "REFERENCE"))
		runP1(t, runner, root, P1Suites, p1Full, os.Stdout)
		return
	}
	// The unified leg reads no line table, so the in-process compiler runs it
	// as the command runs.
	unified := runner
	if p, inProcess := runner.(InProcess); inProcess {
		p.Bare = true
		unified = p
	} else {
		requireOwnVersion(t, runner)
	}
	if held := enabledP1Gate().unlisted(); len(held) > 0 {
		t.Errorf("P1EnabledAreas and P1EnabledClasses hold back %s; PNut-Fusion is judged on every area and class", strings.Join(held, ", "))
	}
	var lines lineLeg
	var cache cacheLeg
	var archives archiveLeg
	t.Cleanup(func() {
		fmt.Print(lines.report(TargetP1.Name, "runs"))
		fmt.Print(cache.report(TargetP1.Name))
		fmt.Print(archives.report(TargetP1.Name))
	})
	own := &ownLegs{lines: &lines, cache: &cache, language: language.begin(t, runner)}
	var dcr dcrUnusedLegs
	runP1Gated(t, runner, root, P1Suites, p1Full, enabledP1Gate(), own, os.Stdout)
	runP1Unified(t, unified, root, P1Suites, enabledP1Gate(), os.Stdout, &dcr)
	runArchiveLeg(t, unified, archivePrograms["P1"], &archives)
	runDCRUnusedLegs(t, runner, unified, dcrUnusedBuilds(t), own, &archives, &dcr)
	t.Cleanup(func() {
		if strings.Contains(flagValue("test.run"), "/") {
			return // a subtest is selected, so the legs did not all run
		}
		for _, problem := range unusedClassProblems(&lines, &cache, &archives, &dcr) {
			t.Error(problem)
		}
	})
}

// p1Compiler returns the compiler TestP1 judges: the one p1CompilerEnv names,
// identified by its -V, else the in-process compiler when
// PNUT_FUSION_REGRESS is set, else the reason to skip (or the error
// p1RunnerFromEnv gives when p1RequireRefsEnv is 1).
func p1Compiler(getenv func(string) string) (runner Runner, skip string, err error) {
	external, skip, err := p1RunnerFromEnv(getenv)
	switch {
	case err != nil:
		return nil, "", err
	case skip == "":
		return Identify(external), "", nil
	case getenv("PNUT_FUSION_REGRESS") != "":
		return InProcess{}, "", nil
	}
	return nil, skip, nil
}

// p1CorpusRoot returns the corpus root the P1 tests read: TargetP1.Root in
// the repository, or the folder p1CorpusEnv names.
func p1CorpusRoot(t testing.TB) string {
	t.Helper()
	root := filepath.Join(repoRoot, filepath.FromSlash(TargetP1.Root))
	if env := os.Getenv(p1CorpusEnv); env != "" {
		var err error
		if root, err = filepath.Abs(env); err != nil {
			t.Fatalf("%s=%s: %v", p1CorpusEnv, env, err)
		}
	}
	return root
}

// p1RunnerFromEnv returns the compiler the variables getenv reads name, as
// an absolute path, since every run has its own working folder. With
// p1CompilerEnv unset it returns the reason to skip instead, or an error
// when p1RequireRefsEnv is 1. A path that is not a file is an error.
func p1RunnerFromEnv(getenv func(string) string) (runner External, skip string, err error) {
	return externalFromEnv(getenv, p1CompilerEnv, "the P1 compiler to judge",
		p1CompilerEnv+" is not set: TestP1 judges an external P1 compiler at the corpus's REFERENCE level")
}

// externalFromEnv returns the executable the variable name names, as an
// absolute path. With the variable unset it returns the reason to skip,
// notSet, or an error naming what the gate needs when p1RequireRefsEnv is 1. A
// path that is not a file is an error.
func externalFromEnv(getenv func(string) string, name, what, notSet string) (tool External, skip string, err error) {
	path := getenv(name)
	if path == "" {
		if getenv(p1RequireRefsEnv) == "1" {
			return External{}, "", fmt.Errorf("%s=1 requires %s, %s", p1RequireRefsEnv, name, what)
		}
		return External{}, notSet, nil
	}
	abs, err := filepath.Abs(path)
	if err != nil {
		return External{}, "", fmt.Errorf("%s=%s: %w", name, path, err)
	}
	info, err := os.Stat(abs)
	if err != nil {
		return External{}, "", fmt.Errorf("%s=%s: %w", name, path, err)
	}
	if info.IsDir() {
		return External{}, "", fmt.Errorf("%s=%s is a folder, not a compiler", name, path)
	}
	return External{Path: abs}, "", nil
}

// runP1 judges every run of every case of suites, the area directories under
// root, against runner, OpenSpin's command line, comparing what mode
// compares: a subtest per suite, per case and per run, named by the run as
// the manifest writes it (Run.ID). Each run is staged on its own, so the
// runs of one case never see each other's output. A leg whose run names a
// no-golden marker (an entry of the committed ledger), or that mode does not
// compare, is not a subtest; each suite writes to w how many such legs it has,
// and which they are.
func runP1(t *testing.T, runner Runner, root string, suites []P1Suite, mode p1Mode, w io.Writer) {
	t.Helper()
	runP1Gated(t, runner, root, suites, mode, nil, nil, w)
}

// runP1Gated is runP1 for the runs gate admits: a leg whose area or class is
// not listed is not a subtest, and is counted; when all the suites are done,
// w gets how many runs executed and how many each unlisted class held back. A
// nil gate admits every run and prints no count. Each run it judges also has
// the legs own names (see ownLegs); a nil own runs none. PNut-Fusion's compiler
// is also judged on the no-golden legs that carry corrects=, against their
// expected files.
func runP1Gated(t *testing.T, runner Runner, root string, suites []P1Suite, mode p1Mode, gate *p1Gate, own *ownLegs, w io.Writer) {
	t.Helper()
	tally := &p1Tally{}
	if gate != nil {
		t.Cleanup(func() { _, _ = io.WriteString(w, tally.report(gate)) })
	}
	for _, suite := range suites {
		t.Run(suite.Name, func(t *testing.T) {
			t.Parallel()
			tally.begin()
			area := filepath.Join(root, suite.Dir)
			m, err := p1run.Load(area, suite.Kind)
			if err != nil {
				t.Fatal(err)
			}
			judged, noGolden, outsideMode := p1Legs(area, m, suite.Kind, mode)
			if isOwn(runner) {
				judged, noGolden = judgeCorrected(judged, noGolden)
			}
			reportUnjudged(w, suite.Name, mode, noGolden, outsideMode)
			judged = tally.admit(gate, suite.Name, judged)
			byCase := map[string][]p1Leg{}
			for _, leg := range judged {
				byCase[leg.c.Name] = append(byCase[leg.c.Name], leg)
			}
			for _, c := range m.Cases {
				legs := byCase[c.Name]
				if len(legs) == 0 {
					continue // no run of the case is judged
				}
				t.Run(c.Name, func(t *testing.T) {
					for _, leg := range legs {
						t.Run(leg.run.ID(), func(t *testing.T) {
							t.Parallel()
							j := leg.judgement(t, runner, own)
							if own != nil {
								own.language.addP1(suite.Name+"/"+c.Name, j)
							}
							for _, problem := range j.problems {
								t.Error(problem)
							}
						})
					}
				})
			}
		})
	}
}

// judgeCorrected moves the no-golden legs whose run carries corrects= to the
// judged legs: PNut-Fusion's compiler is judged on their expected files. A
// reference is never sent them.
func judgeCorrected(judged, noGolden []p1Leg) (stillJudged, stillNoGolden []p1Leg) {
	for _, leg := range noGolden {
		if leg.run.Corrected() {
			judged = append(judged, leg)
		} else {
			stillNoGolden = append(stillNoGolden, leg)
		}
	}
	return judged, stillNoGolden
}

// reportUnjudged writes, in one write, how many legs of the suite have no
// golden, with each one's case, run and entry of the committed ledger, and how
// many mode does not compare, with each one's case and run. A suite with
// neither writes nothing.
func reportUnjudged(w io.Writer, suite string, mode p1Mode, noGolden, outsideMode []p1Leg) {
	var b strings.Builder
	if len(noGolden) > 0 {
		fmt.Fprintf(&b, "%s %s: %s no golden and %s not compared with the reference:\n",
			TargetP1.Name, suite, legsHave(len(noGolden)), isAre(len(noGolden)))
		for _, leg := range noGolden {
			fmt.Fprintf(&b, "  %s [%s]: entry %d of "+p1corpus.LedgerName+"\n", leg.c.Name, leg.run.ID(), leg.run.NoGolden)
		}
	}
	if len(outsideMode) > 0 {
		n := len(outsideMode)
		fmt.Fprintf(&b, "%s %s: %d %s %s outside the %s mode and %s not compared:\n",
			TargetP1.Name, suite, n, legNoun(n), isAre(n), mode, isAre(n))
		for _, leg := range outsideMode {
			fmt.Fprintf(&b, "  %s [%s]\n", leg.c.Name, leg.run.ID())
		}
	}
	if b.Len() > 0 {
		_, _ = io.WriteString(w, b.String())
	}
}

func legNoun(n int) string {
	if n == 1 {
		return "leg"
	}
	return "legs"
}

func legsHave(n int) string {
	if n == 1 {
		return "1 leg has"
	}
	return strconv.Itoa(n) + " legs have"
}

func isAre(n int) string {
	if n == 1 {
		return "is"
	}
	return "are"
}

// judge is the problems of the leg's judgement against its goldens alone.
func (l p1Leg) judge(t testing.TB, runner Runner) []string {
	t.Helper()
	return l.judgement(t, runner, nil).problems
}

// judgement stages the leg in a folder of t's, runs it with runner and compares
// it with its goldens, each difference naming the case and the golden. When
// legs is not nil, it then runs the run's line-table leg (checkLines) and its
// object cache leg (checkCache), each counted in legs. The compile that is
// compared is the one the language record of legs is of.
func (l p1Leg) judgement(t testing.TB, runner Runner, legs *ownLegs) *p1Judgement {
	t.Helper()
	j := &p1Judgement{leg: l, runner: runner}
	names, err := p1run.NamesOf(l.run, l.kind)
	if err != nil {
		j.fail("", "%v", err)
		return j
	}
	args, err := p1Argv(runner, l.run)
	if err != nil {
		j.fail("", "%v", err)
		return j
	}
	work, err := p1run.Stage(l.area, l.m, l.c, l.run, t.TempDir())
	if err != nil {
		j.fail("", "%v", err)
		return j
	}
	compared := runner
	if legs != nil {
		compared = legs.language.recording(runner)
	}
	j.names, j.work, j.result = names, work, compared.Run(work, args)
	if isOwn(runner) {
		j.result.Stderr = p1run.OwnStderr(j.result.Stderr)
	}
	if l.mode == p1OutcomeAndBinary {
		j.compareOutcome()
	} else {
		j.compare()
	}
	if legs != nil {
		j.checkLines(legs.lines)
		j.checkCache(t, legs.cache)
	}
	return j
}

// ownLegs are the legs a run of PNut-Fusion's compiler has besides its
// comparison with the goldens, and the language record its names go to, nil when
// there is none.
type ownLegs struct {
	lines    *lineLeg
	cache    *cacheLeg
	language *languageRun
}

// p1Judgement is one leg's run and its comparison with its goldens.
type p1Judgement struct {
	leg      p1Leg
	runner   Runner
	names    p1run.Names
	work     string // the run's working folder in its staging copy
	result   Result
	problems []string
	// compared says that the image the run writes was compared with a golden.
	compared bool
	// refused is the error of a run that must fail, as the text it was compared
	// with has it.
	refused *listError
	// trees counts the object trees the unified leg held to a map.
	trees treeCount
}

// fail records a difference. golden names the golden it concerns, "" for the
// run as a whole; where the run is judged against an expected file in the
// golden's place, the difference names that file instead.
func (j *p1Judgement) fail(golden, format string, args ...any) {
	label := j.leg.c.Name
	if golden != "" {
		label += "/" + j.judgedName(golden)
	}
	j.problems = append(j.problems, label+": "+fmt.Sprintf(format, args...))
}

// judgedName rewrites a label that begins with a golden name to begin with
// the name of the expected file the run is judged against in its place, when
// there is one (expectPath).
func (j *p1Judgement) judgedName(label string) string {
	i := strings.Index(label, p1run.GoldSuffix)
	if i < 0 {
		return label
	}
	name, rest := label[:i+len(p1run.GoldSuffix)], label[i+len(p1run.GoldSuffix):]
	switch _, absent, expected := j.leg.expectPath(name, isOwn(j.runner)); {
	case absent:
		return p1run.AbsentName(name) + rest
	case expected:
		return p1run.ExpectName(name) + rest
	}
	return label
}

func (j *p1Judgement) diagnostics() string {
	return fmt.Sprintf("exit %d\n--- stdout ---\n%s--- stderr ---\n%s", j.result.ExitCode, j.result.Stdout, j.result.Stderr)
}

// goldPath is where the file the golden name is judged by lies in the corpus:
// the golden, or for PNut-Fusion's compiler on a corrected run the expected
// file in its place (p1Leg.expectPath).
func (j *p1Judgement) goldPath(name string) string {
	path, _, _ := j.leg.expectPath(name, isOwn(j.runner))
	return path
}

// gold reads what the golden name says the run must produce: the golden, or
// the expected file in its place (p1Leg.expectPath). A golden that does not
// exist, an artifact an .EXPECT-ABSENT file says is not produced, or a run
// with no golden of that kind (name ""), reports false.
func (j *p1Judgement) gold(name string) ([]byte, bool) {
	data, ok, err := j.leg.read(name, isOwn(j.runner))
	if err != nil {
		j.fail(name, "%v", err)
	}
	return data, ok
}

// compare holds the run to its goldens by the rules p1run.Names states.
func (j *p1Judgement) compare() {
	n, r := j.names, j.result
	j.compareStream(n.Stderr, "stderr", r.Stderr)
	if n.Report() {
		exit, ok := j.gold(n.Exit)
		if !ok {
			j.fail(n.Exit, "missing: the run has no golden\n%s", j.diagnostics())
			return
		}
		if d := textDifference([]byte(strconv.Itoa(r.ExitCode)+"\n"), exit); d != "" {
			j.fail(n.Exit, "exit code differs: %s", d)
		}
		if n.Removed != "" {
			j.compareRemoval()
		} else {
			j.compareStream(n.Stdout, "stdout less the banner", p1run.StripBanner(r.Stdout))
		}
		j.compareImage()
		return
	}
	if errout, failing := j.gold(n.Errout); failing {
		j.compareFailureExit()
		if d := textDifference(r.Stdout, errout); d != "" {
			j.fail(n.Errout, "stdout differs: %s", d)
		} else if e, ok := parseOpenSpinError(errout); ok {
			j.refused = &e
		}
		j.requireNoOutput(n.Errout)
		return
	}
	if _, ok := j.gold(n.Image); !ok {
		j.fail("", "the run has no golden: neither %s nor %s exists\n%s", n.Image, n.Errout, j.diagnostics())
		return
	}
	if r.ExitCode != 0 {
		j.fail(n.Image, "the compile must succeed; it exited %d\n%s", r.ExitCode, j.diagnostics())
	}
	if len(r.Stdout) > 0 {
		j.fail(n.Errout+" (absent)", "a compile that succeeds must print nothing on stdout: %s", textDifference(r.Stdout, nil))
	}
	j.compareImage()
	if eepromRun, ok := p1run.DerivedEepromRun(j.leg.run); ok && r.ExitCode == 0 {
		j.compareDerivedEeprom(eepromRun)
	}
}

// compareFailureExit holds a plain run that fails to its exit code: the one in
// its Exit golden when it has one, else 1.
func (j *p1Judgement) compareFailureExit() {
	n, r := j.names, j.result
	exit, ok := j.gold(n.Exit)
	if !ok {
		if r.ExitCode != 1 {
			j.fail(n.Errout, "the compile must fail with exit 1; it exited %d\n%s", r.ExitCode, j.diagnostics())
		}
		return
	}
	if d := textDifference([]byte(strconv.Itoa(r.ExitCode)+"\n"), exit); d != "" {
		j.fail(n.Exit, "exit code differs: %s\n%s", d, j.diagnostics())
	}
}

// compareOutcome holds the run to its goldens in the outcome-and-binary
// mode: a run with an Errout golden must fail, and one with an Image golden
// must succeed and write that image. No text is compared.
func (j *p1Judgement) compareOutcome() {
	n, r := j.names, j.result
	if _, failing := j.gold(n.Errout); failing {
		if r.ExitCode == 0 {
			j.fail(n.Errout, "the compile must fail; it exited 0\n%s", j.diagnostics())
		}
		j.requireNoOutput(n.Errout)
		return
	}
	if _, ok := j.gold(n.Image); !ok {
		j.fail("", "the run has no golden: neither %s nor %s exists\n%s", n.Image, n.Errout, j.diagnostics())
		return
	}
	if r.ExitCode != 0 {
		j.fail(n.Image, "the compile must succeed; it exited %d\n%s", r.ExitCode, j.diagnostics())
	}
	j.compareImage()
}

// requireNoOutput records a problem, against the golden that says the run
// fails, when the run wrote its output file.
func (j *p1Judgement) requireNoOutput(golden string) {
	if out := j.names.Output; out != "" && fileExists(filepath.Join(j.work, filepath.FromSlash(out))) {
		j.fail(golden, "a failing compile must write no output, but %s exists", out)
	}
}

// compareStream compares one output stream with its golden. A golden that
// is absent means the stream must be empty.
func (j *p1Judgement) compareStream(golden, stream string, got []byte) {
	want, ok := j.gold(golden)
	if !ok {
		if len(got) > 0 {
			j.fail(golden+" (absent)", "%s must be empty: %s", stream, textDifference(got, nil))
		}
		return
	}
	if d := textDifference(got, want); d != "" {
		j.fail(golden, "%s differs: %s", stream, d)
	}
}

// compareRemoval compares the removal block of the run's stdout with the
// Removed golden; the rest of stdout is not compared. A golden that is
// absent means stdout holds no removal block.
func (j *p1Judgement) compareRemoval() {
	golden := j.names.Removed
	block, err := p1run.RemovalBlock(j.result.Stdout)
	want, ok := j.gold(golden)
	switch {
	case !ok && errors.Is(err, p1run.ErrNoRemovalBlock):
		// no block, as the absent golden says
	case !ok:
		j.fail(golden+" (absent)", "stdout must hold no removal block: %s", textDifference(j.result.Stdout, nil))
	case err != nil:
		j.fail(golden, "%v\n%s", err, j.diagnostics())
	default:
		if d := textDifference(block, want); d != "" {
			j.fail(golden, "the removal block differs: %s", d)
		}
	}
}

// compareImage compares the run's output image with its golden: whole, or,
// for an eeprom image, against the eeprom derived from the golden's program
// part. A golden that is absent means the run must write no image.
func (j *p1Judgement) compareImage() {
	n := j.names
	if n.Output == "" {
		return
	}
	out := filepath.Join(j.work, filepath.FromSlash(n.Output))
	if _, ok := j.gold(n.Image); !ok {
		if fileExists(out) {
			j.fail(n.Image+" (absent)", "the run must write no image, but %s exists", n.Output)
		}
		return
	}
	j.compared = true
	if n.Format == p1run.FormatEeprom {
		j.compareEeprom(n.Image, out, n.EepromSize)
		return
	}
	if err := CompareBinary(out, j.goldPath(n.Image)); err != nil {
		j.fail(n.Image, "%v", err)
	}
}

// compareDerivedEeprom compiles run, a default compile with eeprom added
// (p1run.DerivedEepromRun), in the same working folder, and compares the
// eeprom image it writes with the one derived from the run's binary golden at
// the run's eeprom size.
func (j *p1Judgement) compareDerivedEeprom(run p1corpus.Run) {
	label := j.names.Image + " (derived eeprom)"
	if program, ok := j.gold(j.names.Image); ok && !p1run.EepromDerivable(program) {
		return // the rule cannot judge an image of 64 KiB or more
	}
	names, err := p1run.NamesOf(run, j.leg.kind)
	if err != nil {
		j.fail(label, "%v", err)
		return
	}
	args, err := p1Argv(j.runner, run)
	if err != nil {
		j.fail(label, "%v", err)
		return
	}
	r := j.runner.Run(j.work, args)
	if err := p1run.CheckDerivedEepromCompile(j.result.Stderr, p1run.Outcome{ExitCode: r.ExitCode, Stdout: r.Stdout, Stderr: r.Stderr}); err != nil {
		j.fail(label, "%s: %v", strings.Join(args, " "), err)
		return
	}
	j.compareEeprom(label, filepath.Join(j.work, filepath.FromSlash(names.Output)), names.EepromSize)
}

// compareEeprom compares the eeprom image at out with the one derived from
// the program part in the run's Image golden at size bytes, recording a
// difference against label.
func (j *p1Judgement) compareEeprom(label, out string, size int) {
	program, ok := j.gold(j.names.Image)
	if !ok {
		j.fail(label, "missing GOLDEN output [%s]", j.names.Image)
		return
	}
	want, err := p1run.DeriveEeprom(program, size)
	if err != nil {
		j.fail(label, "no eeprom image can be derived from the golden: %v", err)
		return
	}
	got, err := os.ReadFile(out)
	if err != nil {
		j.fail(label, "missing compile output [%s]", filepath.Base(out))
		return
	}
	if d := byteDifference(got, want); d != "" {
		j.fail(label, "[%s] differs from the eeprom derived from the golden: %s", filepath.Base(out), d)
	}
}

// textDifference describes the first line at which got differs from want, or
// returns "" when they are equal byte for byte. Lines keep their line
// endings, so a missing final line feed or a carriage return shows.
func textDifference(got, want []byte) string {
	if bytes.Equal(got, want) {
		return ""
	}
	gl, wl := splitLines(got), splitLines(want)
	for i := range max(len(gl), len(wl)) {
		g, w := lineOrEOF(gl, i), lineOrEOF(wl, i)
		if g != w {
			return fmt.Sprintf("first difference at line %d:\n    got:    %s\n    golden: %s", i+1, g, w)
		}
	}
	return "the bytes differ"
}

// splitLines splits data after each line feed; data that ends in one has no
// empty last line.
func splitLines(data []byte) [][]byte {
	if len(data) == 0 {
		return nil
	}
	lines := bytes.SplitAfter(data, []byte("\n"))
	if len(lines[len(lines)-1]) == 0 {
		lines = lines[:len(lines)-1]
	}
	return lines
}

func lineOrEOF(lines [][]byte, i int) string {
	if i < len(lines) {
		return strconv.Quote(string(lines[i]))
	}
	return "<EOF>"
}
