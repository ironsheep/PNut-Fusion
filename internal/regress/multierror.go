package regress

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/ironsheep/PNut-Fusion/internal/p1corpus"
	"github.com/ironsheep/PNut-Fusion/internal/regress/p1run"
)

// A multi-error area holds programs with several independent errors. Each case
// is certified by a chain on the reference compiler, which never sees
// --max-errors: the reference reports the program's first error, the case's
// step for it rewrites the source the way PNut-Fusion's compiler recovers from
// that error, and the reference compiles the rewritten source again, until it
// compiles clean or reports the case's stop. The errors the steps met, in
// order, are the case's list: <top>.errlist.GOLD, written only from the
// reference's chain. PNut-Fusion's compiler, given --max-errors, must report
// that list from the source as written.

// MultiErrorSuite is one multi-error area. Its cases are the entries of the
// MANIFEST the directory holds (package p1corpus), whose steps the chain
// carries out. The areas are not suites of TestP2 or TestP1, so the corpus
// counts of the references' goldens are unchanged by them.
type MultiErrorSuite struct {
	Target Target
	Name   string // subtest name
	Dir    string // area directory under Target.Root
}

// MultiErrorSuites are the multi-error areas, one per target.
var MultiErrorSuites = []MultiErrorSuite{
	{Target: TargetP2, Name: "MULTI-ERROR", Dir: "MULTI-ERROR-tests"},
	{Target: TargetP1, Name: "MULTI-ERROR", Dir: "MULTI-ERROR-tests"},
}

// MultiErrorCaseCount returns how many cases the multi-error area of target
// has under corpusRoot (the target's testdata directory): the cases of its
// MANIFEST, each of which TestMultiError runs as one subtest.
func MultiErrorCaseCount(corpusRoot string, target Target) (int, error) {
	for _, suite := range MultiErrorSuites {
		if suite.Target != target {
			continue
		}
		area, err := loadMultiErrorArea(suite, filepath.Join(corpusRoot, suite.Dir))
		if err != nil {
			return 0, err
		}
		if len(area.m.Cases) == 0 {
			return 0, fmt.Errorf("the %s multi-error area has no case", target.Name)
		}
		return len(area.m.Cases), nil
	}
	return 0, fmt.Errorf("no multi-error area for %s", target.Name)
}

// ErrListSuffix ends the name of a case's list: the top's name less its
// extension, then this suffix.
const ErrListSuffix = ".errlist.GOLD"

// ErrListName returns the list of run, a slash path relative to its case
// folder: beside the top.
func ErrListName(run p1corpus.Run) string {
	top := path.Join(run.Dir, run.Top)
	return strings.TrimSuffix(top, path.Ext(top)) + ErrListSuffix
}

// listError is one error of a list: the base name of its file, its line, 0
// for an error with no place, and its message as the compiler prints it.
type listError struct {
	File string
	Line int
	Text string
}

// String returns the error as a list holds it: file:line:error:text, or
// file:error:text for an error with no place.
func (e listError) String() string {
	if e.Line == 0 {
		return e.File + ":error:" + e.Text
	}
	return e.File + ":" + strconv.Itoa(e.Line) + ":error:" + e.Text
}

// message is the error's message less a trailing message code " (mNNN)".
func (e listError) message() string {
	return strings.TrimSpace(errorCodeSuffix.ReplaceAllString(e.Text, ""))
}

// at reports whether the error is at the place p: the same file, by base
// name, and the same line, 0 for none.
func (e listError) at(p p1corpus.Place) bool {
	return e.File == path.Base(p.File) && e.Line == p.Line
}

// diagnosticLine matches an error line in the form PNut-Fusion's compiler and
// pnut-ts print it, and a list holds it: file:line:error:text, or
// file:error:text.
var diagnosticLine = regexp.MustCompile(`^(.*?):(?:(\d+):)?error:(.*)$`)

// baseName is the last element of a path written with either separator.
func baseName(p string) string {
	if i := strings.LastIndexAny(p, `/\`); i >= 0 {
		return p[i+1:]
	}
	return p
}

// preprocessorError matches an error line in the preprocessor's form,
// file:line: error: text, which a list holds in the form of diagnosticLine.
var preprocessorError = regexp.MustCompile(`^(.*?):(\d+): error: (.*)$`)

// warningLine matches a warning line of either form: file:line:warning:text,
// or the preprocessor's file:line: warning: text.
var warningLine = regexp.MustCompile(`^.*?:(?:\d+:)? ?warning:`)

// isWarning reports whether line is a warning line.
func isWarning(line string) bool { return warningLine.MatchString(line) }

// withoutWarnings returns lines less its warning lines.
func withoutWarnings(lines []string) []string {
	return slices.DeleteFunc(slices.Clone(lines), isWarning)
}

// warningsOf returns the warning lines of lines.
func warningsOf(lines []string) []string {
	return slices.DeleteFunc(slices.Clone(lines), func(l string) bool { return !isWarning(l) })
}

// parseDiagnostic reads one error line, its file reduced to its base name.
func parseDiagnostic(line string) (listError, bool) {
	line = strings.TrimRight(line, " \t\r")
	m := diagnosticLine.FindStringSubmatch(line)
	if m == nil {
		m = preprocessorError.FindStringSubmatch(line)
	}
	if m == nil {
		return listError{}, false
	}
	n := 0
	if m[2] != "" {
		var err error
		if n, err = strconv.Atoi(m[2]); err != nil {
			return listError{}, false
		}
	}
	return listError{File: baseName(m[1]), Line: n, Text: m[3]}, true
}

// openSpinPlace is the place OpenSpin writes after the file of an error.
var openSpinPlace = regexp.MustCompile(`\(\d+:\d+\)$`)

// parseOpenSpinError reads the first error line of OpenSpin's output in the
// unified form: its line and message as openSpinError reads them, and its
// file, the text before the place.
func parseOpenSpinError(out []byte) (listError, bool) {
	m := openSpinError.FindSubmatch(out)
	if m == nil {
		return listError{}, false
	}
	whole := string(m[0])
	file, _, _ := strings.Cut(whole, " : error : ")
	file = openSpinPlace.ReplaceAllString(file, "")
	n := 0
	if len(m[1]) > 0 {
		var err error
		if n, err = strconv.Atoi(string(m[1])); err != nil {
			return listError{}, false
		}
	}
	return listError{File: baseName(file), Line: n, Text: strings.TrimRight(string(m[2]), " \t\r")}, true
}

// outputLines splits a stream into its lines, less their line ends and the
// empty lines after the last.
func outputLines(data []byte) []string {
	lines := strings.Split(strings.ReplaceAll(string(data), "\r\n", "\n"), "\n")
	for len(lines) > 0 && strings.TrimSpace(lines[len(lines)-1]) == "" {
		lines = lines[:len(lines)-1]
	}
	return lines
}

// debugBanner is the line a P2 compile given -d prints on stdout first, by the
// compiler's name: pnut-ts's, which prints it under -q too, or PNut-Fusion's,
// which prints it only without -q.
var debugBanner = regexp.MustCompile(`^(?:pnut-ts|pnuts|pnut-fusion): Compiling with DEBUG\r?\n`)

// lessDebugBanner returns r with the DEBUG banner removed from the start of
// its stdout when run names debug, so that a run under -d is held, as any
// other, to nothing more on stdout.
func lessDebugBanner(run p1corpus.Run, r Result) Result {
	if run.Has(p1corpus.Debug) {
		if m := debugBanner.FindIndex(r.Stdout); m != nil {
			r.Stdout = r.Stdout[m[1]:]
		}
	}
	return r
}

// multiErrorChip is how the multi-error flow drives one target's compilers.
type multiErrorChip struct {
	target Target
	// terms are the neutral terms a multi-error run may name.
	terms []p1corpus.Term
	// refArgs is the reference's command line for run; ownArgs is
	// PNut-Fusion's, with its own switches extra.
	refArgs func(run p1corpus.Run) ([]string, error)
	ownArgs func(run p1corpus.Run, extra ...string) ([]string, error)
	// refError reads a reference run that must report one error, warning
	// lines aside. A barrier's run may report more than that one: its first
	// error is the barrier's, and the reference's other lines are ignored.
	refError func(r Result, barrier bool) (listError, error)
	// ownErrors are the lines of PNut-Fusion's stderr that open its errors:
	// every line for P2, and for P1 those that are not the indented detail
	// below an error.
	ownErrors func(stderr []byte) []string
	// images are the extensions of the files a compile of the top writes.
	images []string
}

// p2Switches spells the terms a P2 multi-error run may name, for pnut-ts and
// PNut-Fusion alike.
var p2Switches = map[p1corpus.Term]string{
	p1corpus.Quiet: "-q", p1corpus.Debug: "-d", p1corpus.Include: "-I", p1corpus.Define: "-D",
}

// p2MultiErrorArgs is a P2 run's command line: its options, then extra, then
// -- and the top.
func p2MultiErrorArgs(run p1corpus.Run, extra ...string) ([]string, error) {
	var args []string
	for _, o := range run.Options {
		sw, ok := p2Switches[o.Term]
		if !ok {
			return nil, fmt.Errorf("term %q has no P2 switch", o.Term)
		}
		args = append(args, sw)
		if o.Value != "" {
			args = append(args, o.Value)
		}
	}
	return append(append(args, extra...), "--", run.Top), nil
}

var multiErrorP2 = multiErrorChip{
	target:  TargetP2,
	terms:   []p1corpus.Term{p1corpus.Quiet, p1corpus.Debug, p1corpus.Include, p1corpus.Define},
	refArgs: func(run p1corpus.Run) ([]string, error) { return p2MultiErrorArgs(run) },
	ownArgs: p2MultiErrorArgs,
	refError: func(r Result, barrier bool) (listError, error) {
		lines := withoutWarnings(outputLines(r.Stderr))
		switch {
		case r.ExitCode != 1:
			return listError{}, fmt.Errorf("exit %d, not 1", r.ExitCode)
		case len(r.Stdout) > 0:
			return listError{}, fmt.Errorf("stdout is not empty: %q", r.Stdout)
		case len(lines) == 0 || len(lines) != 1 && !barrier:
			return listError{}, fmt.Errorf("stderr holds %d lines, not one error: %q", len(lines), r.Stderr)
		}
		e, ok := parseDiagnostic(lines[0])
		if !ok {
			return listError{}, fmt.Errorf("stderr is not an error line: %q", lines[0])
		}
		return e, nil
	},
	ownErrors: outputLines,
	images:    []string{".bin", ".obj"},
}

var multiErrorP1 = multiErrorChip{
	target:  TargetP1,
	terms:   []p1corpus.Term{p1corpus.Quiet, p1corpus.Include, p1corpus.Define},
	refArgs: p1run.OpenSpinArgs,
	ownArgs: func(run p1corpus.Run, extra ...string) ([]string, error) {
		args, err := p1run.UnifiedArgs(run)
		if err != nil {
			return nil, err
		}
		return append(args, extra...), nil
	},
	refError: func(r Result, barrier bool) (listError, error) {
		// The preprocessor's messages are on stderr, before the compiler's
		// errors on stdout: its errors are a barrier's, and its warnings are
		// not the chain's.
		pre := withoutWarnings(outputLines(r.Stderr))
		if barrier && len(pre) > 0 {
			if e, ok := parseDiagnostic(pre[0]); ok && r.ExitCode == 1 {
				return e, nil
			}
		}
		switch {
		case r.ExitCode != 1:
			return listError{}, fmt.Errorf("exit %d, not 1", r.ExitCode)
		case len(pre) > 0:
			return listError{}, fmt.Errorf("stderr is not empty: %q", r.Stderr)
		case bytes.Count(r.Stdout, []byte(" : error : ")) != 1 && !barrier:
			return listError{}, fmt.Errorf("stdout is not one error: %q", r.Stdout)
		}
		first, _, _ := strings.Cut(string(r.Stdout), "\n")
		e, ok := parseOpenSpinError([]byte(first))
		if !ok || e.Text == "" {
			return listError{}, fmt.Errorf("stdout opens with no error line: %q", r.Stdout)
		}
		return e, nil
	},
	ownErrors: func(stderr []byte) []string {
		var heads []string
		for _, line := range outputLines(stderr) {
			if !strings.HasPrefix(line, " ") && !strings.HasPrefix(line, "\t") {
				heads = append(heads, line)
			}
		}
		return heads
	},
	images: []string{".binary", ".eeprom"},
}

// multiErrorChipOf returns the chip of target.
func multiErrorChipOf(target Target) multiErrorChip {
	if target == TargetP1 {
		return multiErrorP1
	}
	return multiErrorP2
}

// multiErrorArea is a loaded multi-error area.
type multiErrorArea struct {
	suite MultiErrorSuite
	chip  multiErrorChip
	dir   string // the area directory
	m     *p1corpus.Manifest
}

// loadMultiErrorArea reads the area directory dir of suite and holds each
// case to the shape the flow needs: one run, not raw, naming quiet and only
// the chip's terms, and at least one step or a stop. A run names no ledger
// entry, but a P1 run may carry corrects=39 alone (correctsD9), and then has
// an .errlist.EXPECT beside its gold; no other run has one.
func loadMultiErrorArea(suite MultiErrorSuite, dir string) (*multiErrorArea, error) {
	m, err := p1corpus.Load(dir)
	if err != nil {
		return nil, err
	}
	chip := multiErrorChipOf(suite.Target)
	var errs []error
	for _, c := range m.Cases {
		fail := func(format string, args ...any) {
			errs = append(errs, fmt.Errorf("%s:%d: case %s: %s", m.Name, c.Line, c.Name, fmt.Sprintf(format, args...)))
		}
		if len(c.Runs) != 1 {
			fail("a multi-error case has one run, not %d", len(c.Runs))
			continue
		}
		run := c.Runs[0]
		switch {
		case run.Raw:
			fail("a multi-error run is not raw")
		case !run.Has(p1corpus.Quiet):
			fail("a multi-error run names quiet: both compilers print nothing but errors")
		case run.NoGolden != 0:
			fail("a multi-error run names no ledger entry")
		case run.Corrected() && (suite.Target != TargetP1 || !correctsD9(run)):
			fail("a multi-error run names no ledger entry but corrects=%d, on P1, alone", d9Entry)
		case !c.MultiError():
			fail("a multi-error case has a step or a stop")
		case correctsD9(run) && !fileExists(expectPath(filepath.Join(dir, filepath.FromSlash(c.Name), filepath.FromSlash(ErrListName(run))))):
			fail("a run that carries corrects=%d is held to the %s file beside its gold, which is missing", d9Entry, p1corpus.ExpectSuffix)
		}
		for _, o := range run.Options {
			if !slices.Contains(chip.terms, o.Term) {
				fail("%s runs name only %v; -u and --max-errors are the harness's", suite.Target.Name, chip.terms)
				break
			}
		}
	}
	errs = append(errs, m.VerifyExpected(dir, func(run p1corpus.Run) (p1corpus.GoldenNames, error) {
		name := ErrListName(run)
		return p1corpus.GoldenNames{All: []string{name}, Outcome: []string{name}}, nil
	}))
	if err := errors.Join(errs...); err != nil {
		return nil, err
	}
	return &multiErrorArea{suite: suite, chip: chip, dir: dir, m: m}, nil
}

// stage copies case c's inputs into a folder of dst and returns its run's
// working folder there.
func (a *multiErrorArea) stage(c p1corpus.Case, dst string) (string, error) {
	return p1run.Stage(a.dir, a.m, c, c.Runs[0], dst)
}

// rewritten records what a case's steps have rewritten, by file base name:
// lines, or whole files a step added.
type rewritten struct {
	lines map[string]map[int]bool
	files map[string]bool
}

func (w *rewritten) addLines(file string, lines []int) {
	if w.lines == nil {
		w.lines = map[string]map[int]bool{}
	}
	if w.lines[file] == nil {
		w.lines[file] = map[int]bool{}
	}
	for _, n := range lines {
		w.lines[file][n] = true
	}
}

func (w *rewritten) addFile(file string) {
	if w.files == nil {
		w.files = map[string]bool{}
	}
	w.files[file] = true
}

// holds reports whether e lies on what a step rewrote.
func (w *rewritten) holds(e listError) bool {
	return w.files[e.File] || w.lines[e.File][e.Line]
}

// chainError is why a chain stopped: the step, by its manifest line, and the
// reason.
type chainError struct {
	manifest string
	line     int
	reason   string
}

func (e *chainError) Error() string {
	return fmt.Sprintf("%s:%d: %s", e.manifest, e.line, e.reason)
}

// chain certifies case c with the reference ref in a staged copy under
// scratch, and returns the list its steps met. It fails closed: a reference
// run that does not report exactly one error where the step names it, an
// error on a line an earlier step rewrote, a rewrite that breaks the rules
// (applyRewrite), a stop whose text the reference does not report, or a last
// source that does not compile clean (exit 0, nothing on stderr; stdout may
// name the file written), each stops the chain with its reason.
//
// Each error is judged at its place in the source: for a run that corrects
// D9, the place the D9 map gives the place OpenSpin printed (d9Placer), which
// must be found; for any other run, the place printed. The list keeps each
// error as the reference printed it.
func (a *multiErrorArea) chain(ref Runner, c p1corpus.Case, scratch string) ([]listError, error) {
	run := c.Runs[0]
	work, err := a.stage(c, scratch)
	if err != nil {
		return nil, err
	}
	args, err := a.chip.refArgs(run)
	if err != nil {
		return nil, err
	}
	caseDir := filepath.Join(a.dir, filepath.FromSlash(c.Name))
	place := d9Placer(run, work)
	var list []listError
	var done rewritten
	// next returns the reference's next error as printed, and its place in
	// the source.
	next := func(line int, what string, barrier bool) (printed, at listError, err error) {
		r := lessDebugBanner(run, ref.Run(work, args))
		e, err := a.chip.refError(r, barrier)
		if err != nil {
			return listError{}, listError{}, &chainError{a.m.Name, line, fmt.Sprintf("%s: the reference's run is not one error: %v", what, err)}
		}
		t, err := place(e)
		if err != nil {
			return listError{}, listError{}, &chainError{a.m.Name, line, fmt.Sprintf("%s: the reference reports %s: %v", what, e, err)}
		}
		if done.holds(t) {
			return listError{}, listError{}, &chainError{a.m.Name, line, fmt.Sprintf("%s: the reference reports %s, on what an earlier step rewrote: that rewrite is not neutral", what, sourcePlace(e, t))}
		}
		return e, t, nil
	}
	for i, s := range c.Steps {
		what := fmt.Sprintf("step %d", i+1)
		e, t, err := next(s.Line, what, false)
		if err != nil {
			return nil, err
		}
		if !t.at(s.At) {
			return nil, &chainError{a.m.Name, s.Line, fmt.Sprintf("%s expects the reference's error at %s; it reports %s", what, s.At, sourcePlace(e, t))}
		}
		list = append(list, e)
		if err := applyRewrite(work, caseDir, a.suite.Target, s, &done); err != nil {
			return nil, &chainError{a.m.Name, s.Line, fmt.Sprintf("%s: %v", what, err)}
		}
	}
	if stop := c.Stop; stop != nil {
		barrier := stop.Class == p1corpus.StopBarrier
		e, t, err := next(stop.Line, "the stop", barrier)
		if err != nil {
			return nil, err
		}
		if !t.at(stop.At) || e.message() != stop.Text {
			return nil, &chainError{a.m.Name, stop.Line, fmt.Sprintf("the stop expects %q at %s; the reference reports %s", stop.Text, stop.At, sourcePlace(e, t))}
		}
		if barrier {
			// The barrier's error is in the list, and ends it.
			list = append(list, e)
		}
		return list, nil
	}
	end := c.Line
	if n := len(c.Steps); n > 0 {
		end = c.Steps[n-1].Line
	}
	if r := ref.Run(work, args); r.ExitCode != 0 || len(withoutWarnings(outputLines(r.Stderr))) > 0 {
		return nil, &chainError{a.m.Name, end, fmt.Sprintf("after the last step the source must compile clean, exit 0 with nothing on stderr; the reference exits %d\n--- stdout ---\n%s--- stderr ---\n%s",
			r.ExitCode, r.Stdout, r.Stderr)}
	}
	return list, nil
}

// sourcePlace describes the error e as the reference printed it and, when it
// lies elsewhere in the source, the place t it lies at.
func sourcePlace(e, t listError) string {
	if e == t {
		return e.String()
	}
	return fmt.Sprintf("%s (at %s in the source)", e, p1corpus.Place{File: t.File, Line: t.Line})
}

// applySteps applies case c's rewrites in order to a staged copy under
// scratch, with no compiler: the rules of every step are checked on the
// source its earlier steps leave.
func (a *multiErrorArea) applySteps(c p1corpus.Case, scratch string) error {
	work, err := a.stage(c, scratch)
	if err != nil {
		return err
	}
	caseDir := filepath.Join(a.dir, filepath.FromSlash(c.Name))
	var done rewritten
	for i, s := range c.Steps {
		if err := applyRewrite(work, caseDir, a.suite.Target, s, &done); err != nil {
			return &chainError{a.m.Name, s.Line, fmt.Sprintf("step %d: %v", i+1, err)}
		}
	}
	return nil
}

// goldPath is where case c's list lies in the area.
func (a *multiErrorArea) goldPath(c p1corpus.Case) string {
	return filepath.Join(a.dir, filepath.FromSlash(c.Name), filepath.FromSlash(ErrListName(c.Runs[0])))
}

// flowMultiError judges case c against runner and returns its differences
// from its list, each a line of text. A reference (reference true) carries
// out the case's chain, in a folder scratch gives it, and its list must equal
// the golden; with update it writes the golden instead. PNut-Fusion's compiler
// compiles the source as written twice, with --max-errors and the run's limit,
// and again with -u added: each must report the case's list and write no
// image. The list is the golden, or for a run that corrects D9 its expected
// list, which is held to the golden first (checkExpect); that check, which
// needs no compiler, is made against a reference too, unless it writes. For P1
// each error of the list is the one ownP1Error makes of it.
func (a *multiErrorArea) flowMultiError(runner Runner, c p1corpus.Case, reference, update bool, scratch func() string) []string {
	gold := a.goldPath(c)
	run := c.Runs[0]
	if reference {
		list, err := a.chain(runner, c, scratch())
		if err != nil {
			return []string{err.Error()}
		}
		if update {
			if err := os.WriteFile(gold, formatErrList(list), 0o644); err != nil {
				return []string{err.Error()}
			}
			return nil
		}
		want, err := readErrList(gold)
		if err != nil {
			return []string{err.Error()}
		}
		var problems []string
		if d := listDifference(list, want); d != "" {
			problems = append(problems, fmt.Sprintf("the reference's chain differs from %s: %s", filepath.Base(gold), d))
		}
		if correctsD9(run) {
			_, expectErrs := a.checkExpect(c, want, scratch())
			problems = append(problems, expectErrs...)
		}
		return problems
	}
	want, err := readErrList(gold)
	if err != nil {
		return []string{err.Error()}
	}
	var problems []string
	if correctsD9(run) {
		expect, expectErrs := a.checkExpect(c, want, scratch())
		if expect == nil {
			return expectErrs
		}
		want, problems = expect, expectErrs
	}
	if a.suite.Target == TargetP1 {
		for i, e := range want {
			want[i], _ = ownP1Error(a.dir, c.Name, e)
		}
	}
	for _, extra := range [][]string{nil, {"-u"}} {
		args, err := a.chip.ownArgs(run, append([]string{"--max-errors", strconv.Itoa(run.MaxErrors)}, extra...)...)
		if err != nil {
			return append(problems, err.Error())
		}
		work, err := a.stage(c, scratch())
		if err != nil {
			return append(problems, err.Error())
		}
		r := lessDebugBanner(run, runner.Run(work, args))
		label, before := strings.Join(args, " "), len(problems)
		// The warnings are not the list's: they are those of the same
		// source without --max-errors, which the option does not change.
		plain, err := a.chip.ownArgs(run, extra...)
		if err != nil {
			return append(problems, err.Error())
		}
		bare, err := a.stage(c, scratch())
		if err != nil {
			return append(problems, err.Error())
		}
		base := lessDebugBanner(run, runner.Run(bare, plain))
		if got, def := warningsOf(outputLines(r.Stderr)), warningsOf(outputLines(base.Stderr)); !slices.Equal(got, def) {
			problems = append(problems, fmt.Sprintf("%s: the warnings are\n    %q\n  those of a run without --max-errors are\n    %q", label, got, def))
		}
		r.Stderr = []byte(strings.Join(withoutWarnings(outputLines(r.Stderr)), "\n") + "\n")
		for _, p := range a.chip.ownListProblems(r, want, run.MaxErrors) {
			problems = append(problems, fmt.Sprintf("%s: %s", label, p))
		}
		stem := strings.TrimSuffix(run.Top, path.Ext(run.Top))
		for _, ext := range a.chip.images {
			if fileExists(filepath.Join(work, filepath.FromSlash(stem+ext))) {
				problems = append(problems, fmt.Sprintf("%s: a failed compile must write no image, but %s exists", label, stem+ext))
			}
		}
		if len(problems) > before {
			problems = append(problems, fmt.Sprintf("%s: stderr\n%s", label, r.Stderr))
		}
	}
	return problems
}

// readErrList reads a list file: one error per line.
func readErrList(name string) ([]listError, error) {
	data, err := os.ReadFile(name)
	if err != nil {
		return nil, err
	}
	var list []listError
	for i, line := range outputLines(data) {
		e, ok := parseDiagnostic(line)
		if !ok || e.String() != line {
			return nil, fmt.Errorf("%s:%d: not an error line: %q", name, i+1, line)
		}
		list = append(list, e)
	}
	if len(list) == 0 {
		return nil, fmt.Errorf("%s: the list is empty", name)
	}
	return list, nil
}

// formatErrList is the text of a list file.
func formatErrList(list []listError) []byte {
	var b strings.Builder
	for _, e := range list {
		b.WriteString(e.String())
		b.WriteByte('\n')
	}
	return []byte(b.String())
}

// listDifference describes the first error at which got differs from want, or
// returns "" when they are equal.
func listDifference(got, want []listError) string {
	for i := range max(len(got), len(want)) {
		g, w := "<end>", "<end>"
		if i < len(got) {
			g = got[i].String()
		}
		if i < len(want) {
			w = want[i].String()
		}
		if g != w {
			return fmt.Sprintf("%d errors against %d, first difference at error %d:\n    got:    %s\n    golden: %s", len(got), len(want), i+1, g, w)
		}
	}
	return ""
}

// limitLine is the text of the line PNut-Fusion's compiler adds when it stops
// at a limit of n errors, after its program name and ": ".
func limitLine(n int) string {
	return "Stopped after " + strconv.Itoa(n) + " errors; use --max-errors 0 to report them all"
}

// expectedOwnLines is what PNut-Fusion's compiler must report for the list
// gold with the limit n (0: every error): the list, or its first n errors
// and the limit line when the list holds more.
func expectedOwnLines(gold []listError, n int) (errs []listError, limit string) {
	if n == 0 || len(gold) <= n {
		return gold, ""
	}
	return gold[:n], limitLine(n)
}

// ownListProblems holds a run of PNut-Fusion's compiler to the list gold with
// the limit n: exit 1, stdout empty, and stderr the expected errors in order,
// then the limit line when the limit cuts the list. A golden error with no
// place is compared on its message, the line PNut-Fusion gives it aside.
func (ch multiErrorChip) ownListProblems(r Result, gold []listError, n int) []string {
	var problems []string
	if r.ExitCode != 1 {
		problems = append(problems, fmt.Sprintf("exit %d, not 1", r.ExitCode))
	}
	if len(r.Stdout) > 0 {
		problems = append(problems, fmt.Sprintf("stdout must be empty: %q", r.Stdout))
	}
	want, limit := expectedOwnLines(gold, n)
	got := ch.ownErrors(r.Stderr)
	if limit != "" {
		last := ""
		if len(got) > 0 {
			last, got = got[len(got)-1], got[:len(got)-1]
		}
		if !slices.ContainsFunc(ownPrograms, func(p string) bool { return last == strings.TrimSuffix(p, " v")+": "+limit }) {
			problems = append(problems, fmt.Sprintf("the last line must be the limit line %q; it is %q", limit, last))
		}
	}
	for i := range max(len(got), len(want)) {
		switch {
		case i >= len(got):
			problems = append(problems, fmt.Sprintf("error %d of %d is missing: %s", i+1, len(want), want[i]))
		case i >= len(want):
			problems = append(problems, fmt.Sprintf("error %d is not in the list: %s", i+1, got[i]))
		default:
			e, ok := parseDiagnostic(got[i])
			switch {
			case !ok:
				problems = append(problems, fmt.Sprintf("line %d is not an error: %q; want %s", i+1, got[i], want[i]))
			case want[i].Line == 0 && e.Text == want[i].Text:
			case e != want[i]:
				problems = append(problems, fmt.Sprintf("error %d:\n    got:    %s\n    golden: %s", i+1, e, want[i]))
			}
		}
	}
	return problems
}
