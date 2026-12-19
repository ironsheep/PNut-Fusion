package main

import (
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
	"sort"

	"github.com/ironsheep/PNut-Fusion/internal/langform"
	"github.com/ironsheep/PNut-Fusion/internal/regress"
	"github.com/ironsheep/PNut-Fusion/internal/tools/langcov"
)

// regionReport is one compiler region of the gap report.
type regionReport struct {
	Dir        string
	Statements count
	NeedsTest  int
	Defensive  int
	HostFail   int
	NoClass    int
	Gaps       []gapRow
}

// notClassified stands for the class of a block that has no entry in the review.
const notClassified = "not classified"

type gapRow struct {
	File   string
	Line   int
	Func   string
	Class  string
	Reason string
	Text   string
}

func regionReports(ev *evaluation) []regionReport {
	byDir := map[string]*regionReport{}
	var out []*regionReport
	for _, r := range ev.regions {
		rr := &regionReport{Dir: r.dir, Statements: count{r.covered, r.stmts}}
		byDir[r.dir] = rr
		out = append(out, rr)
	}
	for _, g := range ev.gaps {
		rr := byDir[path.Dir(g.key.File)]
		row := gapRow{File: g.key.File, Line: g.line, Func: g.key.Func, Class: notClassified, Text: g.key.Text}
		if g.entry != nil {
			row.Class, row.Reason = g.entry.Class, g.entry.Reason
		}
		rr.Gaps = append(rr.Gaps, row)
		switch row.Class {
		case notClassified:
			rr.NoClass++
		case classNeedsTest:
			rr.NeedsTest++
		case classDefensive:
			rr.Defensive++
		case classHostFailure:
			rr.HostFail++
		}
	}
	// Regions with the most tests still to write come first.
	sort.SliceStable(out, func(i, j int) bool { return out[i].NeedsTest > out[j].NeedsTest })
	reports := make([]regionReport, len(out))
	for i, r := range out {
		reports[i] = *r
	}
	return reports
}

// readLanguage judges the language record of a run, beside the last release's.
func readLanguage(o options, last lastLanguage) (*language, error) {
	items, err := readRecord(o.language)
	if err != nil {
		return nil, err
	}
	notes, err := readNotes(o.notes)
	if err != nil {
		return nil, err
	}
	elements, err := langcov.Elements(o.in.root)
	if err != nil {
		return nil, notEvaluable("%v", err)
	}
	return judgeLanguage(elements, items, notes, last)
}

// figures are what one run measured: of our code, of OpenSpin and of the two
// languages.
type figures struct {
	release  release
	ev       *evaluation
	language *language
}

// readFigures reads the run and judges it, beside the last release's language.
func readFigures(o options, last lastLanguage) (figures, error) {
	ev, err := evaluate(o.in)
	if err != nil {
		return figures{}, err
	}
	openspin, err := readGcovRun(inputs{gcov: o.openspin})
	if err != nil {
		return figures{}, err
	}
	l, err := readLanguage(o, last)
	if err != nil {
		return figures{}, err
	}
	r := release{Version: o.version, Coverage: ev.coverage, NeedsTest: ev.count(classNeedsTest),
		OpenSpin: count{openspin.executed(), len(openspin.lines)}}
	for _, g := range ev.regions {
		c := count{g.covered, g.stmts}
		r.Statements = r.Statements.plus(c)
		switch chipOf(g.dir) {
		case langform.P1:
			r.P1Code = r.P1Code.plus(c)
		case langform.P2:
			r.P2Code = r.P2Code.plus(c)
		default:
			r.SharedCode = r.SharedCode.plus(c)
		}
	}
	r.P1Names, r.P1Forms = l.totals(langform.P1)
	r.P2Names, r.P2Forms = l.totals(langform.P2)
	return figures{r, ev, l}, nil
}

// releaseReport is everything the report of one release is written from.
type releaseReport struct {
	pageSet
	dir     string // the folder of every release's report
	history history
	record  []byte // the language record
}

// caseCounts are the numbers of golden cases of the corpora of both chips.
func caseCounts(root string) (p1, p2 int, err error) {
	if p1, err = regress.P1CaseCount(filepath.Join(root, filepath.FromSlash(regress.TargetP1.Root))); err != nil {
		return 0, 0, notEvaluable("%v", err)
	}
	if p2, err = regress.CaseCount(filepath.Join(root, filepath.FromSlash(regress.TargetP2.Root))); err != nil {
		return 0, 0, notEvaluable("%v", err)
	}
	return p1, p2, nil
}

// readReport reads what the report is written from. Nothing is written, so a
// run that cannot be judged leaves the report as it was.
func readReport(o options) (*releaseReport, error) {
	h, err := readHistory(filepath.Join(o.report, historyName))
	if err != nil {
		return nil, notEvaluable("%v", err)
	}
	last, err := lastRecord(o.in.root, o.report, h, o.version)
	if err != nil {
		return nil, err
	}
	f, err := readFigures(o, last)
	if err != nil {
		return nil, err
	}
	if f.release.P1Cases, f.release.P2Cases, err = caseCounts(o.in.root); err != nil {
		return nil, err
	}
	record, err := os.ReadFile(o.language)
	if err != nil {
		return nil, notEvaluable("%v", err)
	}
	funcText, err := os.ReadFile(o.in.funcFile)
	if err != nil {
		return nil, notEvaluable("%v", err)
	}
	module, err := moduleOf(o.in.root)
	if err != nil {
		return nil, notEvaluable("%v", err)
	}
	r := &releaseReport{dir: o.report, history: h, record: record, pageSet: pageSet{
		root: o.in.root, source: repositoryURL + "/blob/v" + o.version + "/",
		language: f.language, code: f.ev, now: f.release, last: h.before(o.version),
		summary: summary{Version: o.version, Compiler: compilerRows(f.ev.regions, string(funcText), module)},
	}}
	r.summary.Languages, r.summary.Holes = f.language.tables()
	return r, nil
}

// runReport writes the report for one release under o.report, records its
// figures in o.stats and prints its summary. An unexecuted block with no review
// is in the report as such, and stops nothing.
func runReport(o options, out, errw io.Writer) int {
	if !versionPattern.MatchString(o.version) {
		return fail(errw, notEvaluable("-version %q is not a release version x.y.z", o.version))
	}
	r, err := readReport(o)
	if err != nil {
		return fail(errw, err)
	}
	if err := r.writeAll(); err != nil {
		return fail(errw, notEvaluable("%v", err))
	}
	s := statsOf(r.code)
	s.names, s.forms = r.now.P1Names.plus(r.now.P2Names), r.now.P1Forms.plus(r.now.P2Forms)
	if err := writeStats(o.stats, s); err != nil {
		return fail(errw, notEvaluable("%v", err))
	}
	if err := r.summary.text(out); err != nil {
		return fail(errw, notEvaluable("%v", err))
	}
	_, _ = fmt.Fprintf(out, "\nreport for %s written under %s: coverage %s%%, %d needs-test\n", o.version, o.report, r.now.Coverage, r.now.NeedsTest)
	return exitReviewed
}

// writeAll writes the release's folder, its figures in the history and the front
// page of all releases. The folders of the other releases are left as they are.
func (r *releaseReport) writeAll() error {
	folder := filepath.Join(r.dir, r.now.Version)
	if err := os.MkdirAll(folder, 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(folder, languageRecordName), r.record, 0o644); err != nil {
		return err
	}
	if err := r.write(folder); err != nil {
		return err
	}
	r.history.record(r.now)
	if err := r.history.write(filepath.Join(r.dir, historyName)); err != nil {
		return err
	}
	hasReport := func(version string) bool {
		_, err := os.Stat(filepath.Join(r.dir, version, frontPage))
		return err == nil
	}
	return r.history.progress(hasReport).write(filepath.Join(r.dir, frontPage))
}

// runLanguage writes the language pages of a run that measured no code, the
// suites alone, and prints the summary.
func runLanguage(o options, out, errw io.Writer) int {
	h, err := readHistory(filepath.Join(o.historyDir, historyName))
	if err != nil {
		return fail(errw, notEvaluable("%v", err))
	}
	last, err := lastRecord(o.in.root, o.historyDir, h, "")
	if err != nil {
		return fail(errw, err)
	}
	l, err := readLanguage(o, last)
	if err != nil {
		return fail(errw, err)
	}
	toRoot, err := filepath.Rel(o.languageReport, o.in.root)
	if err != nil {
		return fail(errw, notEvaluable("%v", err))
	}
	s := pageSet{root: o.in.root, source: filepath.ToSlash(toRoot) + "/", language: l}
	s.summary.Languages, s.summary.Holes = l.tables()
	if err := os.MkdirAll(o.languageReport, 0o755); err != nil {
		return fail(errw, notEvaluable("%v", err))
	}
	if err := s.write(o.languageReport); err != nil {
		return fail(errw, notEvaluable("%v", err))
	}
	if err := s.summary.text(out); err != nil {
		return fail(errw, notEvaluable("%v", err))
	}
	_, _ = fmt.Fprintf(out, "pages written under %s\n", o.languageReport)
	return exitReviewed
}

// gateSteps is the number of steps of the Makefile's release-gate recipe, the
// n/N of its labels.
const gateSteps = 13

// runSummary prints the line that ends a passing release gate: the corpora's
// case counts, as the P2 and P1 golden tests count them, and the coverage
// record of the Go profile.
func runSummary(o options, out, errw io.Writer) int {
	if !versionPattern.MatchString(o.version) {
		return fail(errw, notEvaluable("-version %q is not a release version x.y.z", o.version))
	}
	s, err := readStats(o.stats)
	if err != nil {
		return fail(errw, err)
	}
	p1, p2, err := caseCounts(o.in.root)
	if err != nil {
		return fail(errw, err)
	}
	_, _ = fmt.Fprintf(out, "release-gate %s: all %d steps passed; %d P2 golden cases (%d declared in internal/regress/declared.go); %d P1 golden cases; coverage %s%%; language names %v, forms %v; unexecuted blocks: %d needs-test, %d defensive, %d host-failure, %d not classified\n",
		o.version, gateSteps, p2, len(regress.Declared), p1, s.coverage, s.names, s.forms, s.needsTest, s.defensive, s.hostFailure, s.notClassified)
	return exitReviewed
}
