package main

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/ironsheep/PNut-Fusion/internal/p1corpus"
	"github.com/ironsheep/PNut-Fusion/internal/regress/p1run"
)

// errRegression is what check returns when a run with no ledger marker no
// longer gives its goldens.
var errRegression = errors.New("a run with no ledger marker changed")

// runVerdict is what checking one run found.
type runVerdict int

const (
	// asGolden: every golden the run's outcome makes equals the stored one.
	asGolden runVerdict = iota
	// asExpected: a run that carries corrects= gives its expected files,
	// PNut-Fusion's correction, and not its goldens.
	asExpected
	// changed: a run with goldens gives neither them nor, where it has them,
	// its expected files.
	changed
	// notAsExpected: a leg with no golden does not give its expected files,
	// or gives an outcome the capture rules cannot hold, as a crash: the
	// issue it rests on is still shown.
	notAsExpected
	// unjudged: a leg with no golden and no expected file ran within the
	// capture rules; only the sanitizer build can judge it.
	unjudged
)

// showsIssue reports whether the run still shows the issues it is marked
// with: it gives its goldens, or, as a leg with no golden, it misses its
// expected files or its sanitizer report holds a host-varying finding.
func (rc runCheck) showsIssue() bool {
	return rc.verdict == asGolden || rc.verdict == notAsExpected || rc.varying()
}

// corrected reports whether the run gives what a corrected compiler gives:
// its expected files, and, as a leg with no golden, a clean sanitizer report
// too, or that report alone where it has nothing to compare. A leg with no
// golden rests on undefined behaviour, which can give the expected files on
// one host by chance; and a clean report alone proves nothing where the run
// can be compared, for some issues are invisible to the sanitizer.
func (rc runCheck) corrected() bool {
	if rc.run.NoGolden == 0 {
		return rc.verdict == asExpected
	}
	return rc.scan == "clean" && (rc.verdict == asExpected || rc.verdict == unjudged)
}

// judged reports whether the run says anything about its issues: a leg with
// no golden that neither misses its expected files nor was scanned does not.
func (rc runCheck) judged() bool {
	return rc.run.NoGolden == 0 || rc.scan != "" || rc.verdict == notAsExpected
}

// varying reports whether the sanitizer build found host-varying behaviour.
func (rc runCheck) varying() bool { return rc.scan != "" && rc.scan != "clean" }

// runCheck is the check of one run of a case.
type runCheck struct {
	label   string // area/case [run]
	run     p1corpus.Run
	verdict runVerdict
	detail  string // where a changed run first differs, or the rule it breaks
	scan    string // a no-golden leg's sanitizer result: "", "clean" or the host-varying sites
}

// check runs every selected run of the corpus with the candidate OpenSpin r
// and compares what each makes, by the capture rules, with the stored
// goldens and, for a run that carries corrects=, with its expected files. No
// file of the corpus is written. A leg with no golden is run too, and judged
// on its expected files where it has them, and, when cfg.san is set, on what
// the sanitizer build reports. It writes one line for each run that changed,
// then one line for each ledger entry the corpus marks, and returns
// errRegression when a run with no marker changed.
func check(cfg config, r runner, out io.Writer) error {
	if err := checkStagingRoot(cfg.work); err != nil {
		return err
	}
	tasks, err := selectTasks(cfg)
	if err != nil {
		return err
	}
	_, _ = fmt.Fprintf(out, "candidate: %s\n", candidateLevel(cfg.work, r))
	if cfg.san == nil {
		_, _ = fmt.Fprintln(out, "sanitizer: none; the legs with no golden are judged on their expected files only")
	}
	results := make([][]runCheck, len(tasks))
	errs := make([]error, len(tasks))
	p := &capturer{runner: r, san: cfg.san, work: cfg.work}
	forEach(tasks, cfg.jobs, func(i int, t task) {
		results[i], errs[i] = p.checkCase(*t.a, t.c)
	})
	if err := errors.Join(errs...); err != nil {
		return err
	}
	var all []runCheck
	for _, rs := range results {
		all = append(all, rs...)
	}
	return report(all, out)
}

// candidateLevel is the version the candidate's banner reports, for the
// record; a candidate of any level is checked.
func candidateLevel(work string, r runner) string {
	dir, err := os.MkdirTemp(work, "level-")
	if err != nil {
		return err.Error()
	}
	defer func() { _ = os.RemoveAll(dir) }()
	if err := os.WriteFile(filepath.Join(dir, p1run.LevelTop), []byte(p1run.LevelProgram), 0o644); err != nil {
		return err.Error()
	}
	res := r.run(dir, []string{p1run.LevelTop})
	if v, ok := p1run.BannerVersion(res.stdout); ok {
		return "OpenSpin " + v
	}
	return fmt.Sprintf("no OpenSpin version in its banner (exit %d)", res.exit)
}

// checkCase checks every run of c. An error is one of the corpus or the host,
// never of the candidate: whatever the candidate does is a verdict.
func (p *capturer) checkCase(a area, c p1corpus.Case) ([]runCheck, error) {
	caseDir := filepath.Join(a.dir, c.Name)
	var checks []runCheck
	for _, run := range c.Runs {
		names, err := p1run.NamesOf(run, a.kind)
		if err != nil {
			return nil, fmt.Errorf("%s/%s [%s]: %w", a.name, c.Name, run.ID(), err)
		}
		rc := runCheck{label: fmt.Sprintf("%s/%s [%s]", a.name, c.Name, run.ID()), run: run}
		noGolden := run.NoGolden != 0
		l, broken := p.runLeg(a, c, run)
		switch {
		case broken != nil && noGolden:
			// An outcome the capture rules cannot hold, as a crash, is never
			// the corrected one: the leg still shows its issue.
			rc.verdict, rc.detail = notAsExpected, oneLine(broken.Error())
		case broken != nil:
			rc.verdict, rc.detail = changed, oneLine(broken.Error())
		default:
			rc.verdict, rc.detail, err = judge(caseDir, names.All(), l.golds, run.Corrected() || noGolden, noGolden)
			if err != nil {
				return nil, fmt.Errorf("%s: %w", rc.label, err)
			}
		}
		if noGolden && p.san != nil {
			s, _, _, err := p.scanLeg(a, c, run)
			switch {
			case err != nil:
				rc.scan = oneLine(err.Error())
			case s.varying:
				var locs []string
				for _, f := range s.hostVarying {
					locs = append(locs, f.location())
				}
				rc.scan = strings.Join(locs, "; ")
			default:
				rc.scan = "clean"
			}
		}
		checks = append(checks, rc)
	}
	return checks, nil
}

// judge compares got, the goldens a run's outcome makes, by name, with what
// is stored beside the case for each of names. With expected, a name that has
// an expected file (or an EXPECT-ABSENT one) is held to it; with noGolden the
// run has no goldens, so a name with neither is not judged. A run that gives
// its goldens is asGolden; one that gives its expected files where they
// differ is asExpected.
func judge(caseDir string, names []string, got map[string][]byte, expected, noGolden bool) (runVerdict, string, error) {
	var goldDiff, expectDiff string
	judged := false
	for _, name := range names {
		have, ok := got[name]
		if !noGolden && goldDiff == "" {
			want, present, err := readOptional(caseDir, name)
			if err != nil {
				return 0, "", err
			}
			goldDiff = difference(name, have, ok, want, present)
		}
		if !expected {
			continue
		}
		want, present, known, err := expectedOf(caseDir, name, noGolden)
		if err != nil {
			return 0, "", err
		}
		if !known {
			continue
		}
		judged = true
		if expectDiff == "" {
			expectDiff = difference(p1run.ExpectName(name), have, ok, want, present)
		}
	}
	switch {
	case !noGolden && goldDiff == "":
		return asGolden, "", nil
	case expected && judged && expectDiff == "":
		return asExpected, "", nil
	case noGolden && !judged:
		return unjudged, "", nil
	case noGolden:
		return notAsExpected, expectDiff, nil
	case expected && judged:
		return changed, goldDiff + "; " + expectDiff, nil
	default:
		return changed, goldDiff, nil
	}
}

// expectedOf is what a corrected run must make for the golden name: its
// expected file, nothing where an EXPECT-ABSENT file says so, else the golden
// itself. For a leg with no golden only the expected files are known.
func expectedOf(caseDir, name string, noGolden bool) (want []byte, present, known bool, err error) {
	if want, present, err = readOptional(caseDir, p1run.ExpectName(name)); err != nil || present {
		return want, present, true, err
	}
	if _, absent, err := readOptional(caseDir, p1run.AbsentName(name)); err != nil || absent {
		return nil, false, true, err
	}
	if noGolden {
		return nil, false, false, nil
	}
	want, present, err = readOptional(caseDir, name)
	return want, present, true, err
}

// readOptional reads the file of slash path name under dir; a file that is
// not there is not an error.
func readOptional(dir, name string) ([]byte, bool, error) {
	data, err := os.ReadFile(filepath.Join(dir, filepath.FromSlash(name)))
	if errors.Is(err, fs.ErrNotExist) {
		return nil, false, nil
	}
	return data, err == nil, err
}

// difference describes how the made file (have, ok) differs from the stored
// one (want, present), named name; "" when they agree.
func difference(name string, have []byte, ok bool, want []byte, present bool) string {
	switch {
	case ok && present && bytes.Equal(have, want):
		return ""
	case !ok && !present:
		return ""
	case !ok:
		return name + " is not made"
	case !present:
		return name + " is made, and is not expected: " + preview(have)
	case isText(have) && isText(want):
		return name + " differs: " + textDifference(have, want)
	default:
		return name + " differs: " + firstDifference(have, want)
	}
}

// textDifference names the first line where two texts differ.
func textDifference(got, want []byte) string {
	g, w := strings.Split(string(got), "\n"), strings.Split(string(want), "\n")
	for i := range max(len(g), len(w)) {
		gl, wl := lineAt(g, i), lineAt(w, i)
		if gl != wl {
			return fmt.Sprintf("line %d is %q, the stored line %q", i+1, gl, wl)
		}
	}
	return "the line ends differ"
}

func lineAt(lines []string, i int) string {
	if i < len(lines) {
		return lines[i]
	}
	return "(end of file)"
}

// isText reports whether b reads as text: it holds no NUL.
func isText(b []byte) bool { return !bytes.ContainsRune(b, 0) }

// preview is the start of b, for a message.
func preview(b []byte) string {
	if !isText(b) {
		return fmt.Sprintf("%d bytes", len(b))
	}
	s := strings.SplitN(string(b), "\n", 2)[0]
	if len(s) > 100 {
		s = s[:100] + "..."
	}
	return fmt.Sprintf("%q", s)
}

// oneLine is the first line of s.
func oneLine(s string) string { return strings.SplitN(s, "\n", 2)[0] }

// entryTally is what the runs of one ledger entry came to: how many still
// show the issue, how many are corrected, and how many could not be judged.
type entryTally struct {
	runs, shows, corrected, unjudged int
}

// report writes the changed runs and the entries, and returns errRegression
// when a run with no marker changed.
func report(all []runCheck, out io.Writer) error {
	entries := map[int]*entryTally{}
	tally := func(n int) *entryTally {
		if entries[n] == nil {
			entries[n] = &entryTally{}
		}
		return entries[n]
	}
	regressions, same := 0, 0
	for _, rc := range all {
		marked := slices.Clone(rc.run.Corrects)
		if rc.run.NoGolden != 0 && !slices.Contains(marked, rc.run.NoGolden) {
			marked = append(marked, rc.run.NoGolden)
		}
		if len(marked) == 0 {
			if rc.verdict == asGolden {
				same++
				continue
			}
			regressions++
			_, _ = fmt.Fprintf(out, "REGRESSION %s: %s\n", rc.label, rc.detail)
			continue
		}
		for _, n := range marked {
			e := tally(n)
			e.runs++
			switch {
			case !rc.judged():
				e.unjudged++
			case rc.showsIssue():
				e.shows++
			case rc.corrected():
				e.corrected++
			}
		}
		switch rc.verdict {
		case changed:
			_, _ = fmt.Fprintf(out, "CHANGED entry %s %s: %s\n", entryList(marked), rc.label, rc.detail)
		case notAsExpected:
			_, _ = fmt.Fprintf(out, "NOT AS EXPECTED entry %s %s: %s\n", entryList(marked), rc.label, rc.detail)
		}
		if rc.varying() {
			_, _ = fmt.Fprintf(out, "SANITIZER entry %s %s: %s\n", entryList(marked), rc.label, rc.scan)
		}
	}
	numbers := make([]int, 0, len(entries))
	for n := range entries {
		numbers = append(numbers, n)
	}
	slices.Sort(numbers)
	for _, n := range numbers {
		e := entries[n]
		_, _ = fmt.Fprintf(out, "entry %2d: %s\n", n, e.summary())
	}
	_, _ = fmt.Fprintf(out, "%d runs with no ledger marker: %d give their goldens, %d changed\n", same+regressions, same, regressions)
	if regressions > 0 {
		return fmt.Errorf("%w: %d runs", errRegression, regressions)
	}
	return nil
}

// summary says what the entry's runs came to: not judged where no run could
// be judged, still shown where every run that could shows the issue,
// corrected where every one is corrected, else changed, to be judged by the
// entry's acceptance.
func (e entryTally) summary() string {
	judged := e.runs - e.unjudged
	counts := fmt.Sprintf("%d runs: %d show it, %d corrected, %d changed otherwise", e.runs, e.shows, e.corrected, judged-e.shows-e.corrected)
	if e.unjudged > 0 {
		counts += fmt.Sprintf(", %d with nothing to judge", e.unjudged)
	}
	switch {
	case judged == 0:
		return "NOT JUDGED, its legs need the sanitizer build (" + counts + ")"
	case e.shows == judged:
		return "STILL SHOWN (" + counts + ")"
	case e.corrected == judged:
		return "CORRECTED (" + counts + ")"
	default:
		return "CHANGED, judge by its acceptance (" + counts + ")"
	}
}

// entryList writes entry numbers as the manifest does, comma separated.
func entryList(ns []int) string {
	s := make([]string, len(ns))
	for i, n := range ns {
		s[i] = fmt.Sprint(n)
	}
	return strings.Join(s, ",")
}
