package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"html/template"
	"io"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"

	"github.com/ironsheep/PNut-Fusion/internal/langform"
	"github.com/ironsheep/PNut-Fusion/internal/regress"
	"github.com/ironsheep/PNut-Fusion/internal/tools/langcov"
)

// tagURL is where the detail of a release lives once it is no longer the
// current one: at the release's tag.
const tagURL = "https://github.com/ironsheep/PNut-Fusion/tree/v%s/docs/coverage/%s"

var versionPattern = regexp.MustCompile(`^(\d+)\.(\d+)\.(\d+)(-[0-9A-Za-z.-]+)?$`)

// release is one row of the history. The releases before 0.4.1 recorded the
// first three figures only.
type release struct {
	Version    string `json:"version"`
	Coverage   string `json:"coverage"`
	NeedsTest  int    `json:"needsTest"`
	Statements count  `json:"statements,omitzero"`
	OpenSpin   count  `json:"openspin,omitzero"` // the lines the P1 corpus executes
	P1Names    count  `json:"p1Names,omitzero"`
	P1Forms    count  `json:"p1Forms,omitzero"`
	P2Names    count  `json:"p2Names,omitzero"`
	P2Forms    count  `json:"p2Forms,omitzero"`
}

type history struct {
	Releases []release `json:"releases"`
}

// versionLess orders x.y.z versions numerically, a pre-release before its
// release.
func versionLess(a, b string) bool {
	am, bm := versionPattern.FindStringSubmatch(a), versionPattern.FindStringSubmatch(b)
	if am == nil || bm == nil {
		return a < b
	}
	for i := 1; i <= 3; i++ {
		x, _ := strconv.Atoi(am[i])
		y, _ := strconv.Atoi(bm[i])
		if x != y {
			return x < y
		}
	}
	switch {
	case am[4] == bm[4]:
		return false
	case am[4] == "":
		return false
	case bm[4] == "":
		return true
	}
	return am[4] < bm[4]
}

func readHistory(file string) (history, error) {
	data, err := os.ReadFile(file)
	if os.IsNotExist(err) {
		return history{}, nil
	}
	if err != nil {
		return history{}, err
	}
	return parseHistory(file, data)
}

// parseHistory reads the text of a history file. Its errors call the file name.
func parseHistory(name string, data []byte) (history, error) {
	var h history
	if err := json.Unmarshal(data, &h); err != nil {
		return history{}, fmt.Errorf("%s: %w", name, err)
	}
	return h, nil
}

// record sets the row for r.Version, keeping the history in version order.
func (h *history) record(r release) {
	replaced := false
	for i := range h.Releases {
		if h.Releases[i].Version == r.Version {
			h.Releases[i] = r
			replaced = true
		}
	}
	if !replaced {
		h.Releases = append(h.Releases, r)
	}
	sort.SliceStable(h.Releases, func(i, j int) bool { return versionLess(h.Releases[i].Version, h.Releases[j].Version) })
}

// before is the last release before version, nil when there is none. The last of
// all comes before "", the version of a tree that is not being released.
func (h history) before(version string) *release {
	for i := len(h.Releases) - 1; i >= 0; i-- {
		if version == "" || versionLess(h.Releases[i].Version, version) {
			return &h.Releases[i]
		}
	}
	return nil
}

func (h history) write(file string) error {
	var buf bytes.Buffer
	buf.WriteString("{\n \"releases\": [\n")
	for i, r := range h.Releases {
		line, err := json.Marshal(r)
		if err != nil {
			return err
		}
		buf.WriteString("  ")
		buf.Write(line)
		if i < len(h.Releases)-1 {
			buf.WriteByte(',')
		}
		buf.WriteByte('\n')
	}
	buf.WriteString(" ]\n}\n")
	return os.WriteFile(file, buf.Bytes(), 0o644)
}

// noPrevious is what a figure of the first release is shown beside.
const noPrevious = "no previous release"

// historyRow is one row of the index table, newest first. PrevCoverage and
// PrevNeeds are the words shown in parentheses beside each figure.
type historyRow struct {
	Version      string
	Coverage     string
	PrevCoverage string
	NeedsTest    int
	PrevNeeds    string
	// Counts are the figures the first releases did not record, in the order of
	// the index's columns.
	Counts    []string
	Current   bool
	DetailURL string
}

func (h history) rows(current string) []historyRow {
	rows := make([]historyRow, 0, len(h.Releases))
	for i, r := range h.Releases {
		row := historyRow{Version: r.Version, Coverage: r.Coverage, NeedsTest: r.NeedsTest, PrevCoverage: noPrevious, PrevNeeds: noPrevious, Current: r.Version == current}
		if i > 0 {
			row.PrevCoverage = "was " + h.Releases[i-1].Coverage + "%"
			row.PrevNeeds = "was " + strconv.Itoa(h.Releases[i-1].NeedsTest)
		}
		for _, c := range []count{r.Statements, r.P1Names, r.P1Forms, r.P2Names, r.P2Forms, r.OpenSpin} {
			text := "–"
			if c.all > 0 {
				text = fmt.Sprintf("%v (%s)", c, c.percent())
			}
			row.Counts = append(row.Counts, text)
		}
		if row.Current {
			row.DetailURL = r.Version + "/summary.html"
		} else {
			row.DetailURL = fmt.Sprintf(tagURL, r.Version, r.Version)
		}
		rows = append(rows, row)
	}
	for i, j := 0, len(rows)-1; i < j; i, j = i+1, j-1 {
		rows[i], rows[j] = rows[j], rows[i]
	}
	return rows
}

// regionReport is one compiler region of the gap report.
type regionReport struct {
	Dir       string
	Statement string // "covered/total"
	Percent   string
	NeedsTest int
	Defensive int
	HostFail  int
	NoClass   int
	Gaps      []gapRow
}

// notClassified stands for the class of a block that has no entry in the review.
const notClassified = "not classified"

type gapRow struct {
	At     string
	Func   string
	Class  string
	Reason string
	Text   string
	Blocks int
}

func regionReports(ev *evaluation) []regionReport {
	byDir := map[string]*regionReport{}
	var out []*regionReport
	for _, r := range ev.regions {
		rr := &regionReport{Dir: r.dir, Statement: fmt.Sprintf("%d/%d", r.covered, r.stmts), Percent: fmt.Sprintf("%.1f", r.percent())}
		byDir[r.dir] = rr
		out = append(out, rr)
	}
	for _, g := range ev.gaps {
		rr := byDir[path.Dir(g.key.File)]
		row := gapRow{At: g.at(), Func: g.key.Func, Class: notClassified, Text: g.key.Text, Blocks: g.blocks}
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

var indexTemplate = template.Must(template.New("index").Parse(`<!DOCTYPE html>
<html lang="en">
<head>
<meta charset="utf-8">
<title>PNut-Fusion coverage by release</title>
<style>
body { font-family: sans-serif; margin: 2em; }
table { border-collapse: collapse; }
th, td { border: 1px solid #999; padding: 0.3em 0.8em; text-align: right; }
th:first-child, td:first-child, td:last-child { text-align: left; }
</style>
</head>
<body>
<h1>PNut-Fusion coverage by release</h1>
<p>Coverage is the <code>go tool cover -func</code> total over every package the release binary links, measured over the unit tests and every regression suite together. The needs-test count is the number of unexecuted blocks the review classes as reachable by a test that does not exist yet. Each of these two is shown beside the previous release's. A name or form of a language is covered when a regression case that uses it compiles to output equal to its expected file. The OpenSpin figure is the lines of that reference compiler the P1 corpus executes. A dash is a figure the release did not record.</p>
<p>Current release {{.Current}}: <a href="{{.Current}}/summary.html">summary</a>, <a href="{{.Current}}/language-p1.html">P1 language</a>, <a href="{{.Current}}/language-p2.html">P2 language</a>, <a href="{{.Current}}/gaps.html">gap report by compiler region</a>, <a href="{{.Current}}/coverage.html">annotated source</a>. Detail for older releases is at their tags.</p>
<table>
<tr><th>Version</th><th>Coverage</th><th>Needs-test</th><th>Statements</th><th>P1 names</th><th>P1 forms</th><th>P2 names</th><th>P2 forms</th><th>OpenSpin lines</th><th>Detail</th></tr>
{{range .Rows}}<tr><td>{{.Version}}</td><td>{{.Coverage}}% ({{.PrevCoverage}})</td><td>{{.NeedsTest}} ({{.PrevNeeds}})</td>{{range .Counts}}<td>{{.}}</td>{{end}}<td><a href="{{.DetailURL}}">{{if .Current}}current{{else}}tag{{end}}</a></td></tr>
{{end}}</table>
</body>
</html>
`))

var gapsTemplate = template.Must(template.New("gaps").Parse(`<!DOCTYPE html>
<html lang="en">
<head>
<meta charset="utf-8">
<title>PNut-Fusion {{.Version}} coverage gaps</title>
<style>
body { font-family: sans-serif; margin: 2em; }
table { border-collapse: collapse; margin-bottom: 1.5em; }
th, td { border: 1px solid #999; padding: 0.2em 0.6em; text-align: left; vertical-align: top; }
code { font-size: 90%; }
.needs-test { background: #fdd; }
</style>
</head>
<body>
<h1>PNut-Fusion {{.Version}} coverage gaps</h1>
<p>Coverage {{.Coverage}}%. Unexecuted blocks by compiler region (package), regions with the most needs-test blocks first. <a href="summary.html">Summary</a>. <a href="coverage.html">Annotated source</a>. <a href="../index.html">History</a>.</p>
<table>
<tr><th>Region</th><th>Statements</th><th>Coverage</th><th>needs-test</th><th>defensive</th><th>host-failure</th><th>not classified</th></tr>
{{range .Regions}}<tr><td><a href="#{{.Dir}}">{{.Dir}}</a></td><td>{{.Statement}}</td><td>{{.Percent}}%</td><td>{{.NeedsTest}}</td><td>{{.Defensive}}</td><td>{{.HostFail}}</td><td>{{.NoClass}}</td></tr>
{{end}}</table>
{{range .Regions}}{{if .Gaps}}<h2 id="{{.Dir}}">{{.Dir}}</h2>
<table>
<tr><th>Where</th><th>Function</th><th>Class</th><th>Reason</th><th>Block</th></tr>
{{range .Gaps}}<tr class="{{.Class}}"><td>{{.At}}</td><td>{{.Func}}</td><td>{{.Class}}</td><td>{{.Reason}}</td><td><code>{{.Text}}</code></td></tr>
{{end}}</table>
{{end}}{{end}}</body>
</html>
`))

// releaseReport is everything the report of one release is written from.
type releaseReport struct {
	figures
	dir     string // the folder of every release's report
	history history
	source  []byte // the annotated source
	record  []byte // the language record
	summary summary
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
		r.Statements = r.Statements.plus(count{g.covered, g.stmts})
	}
	r.P1Names, r.P1Forms = l.totals(langform.P1)
	r.P2Names, r.P2Forms = l.totals(langform.P2)
	return figures{r, ev, l}, nil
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
	r := &releaseReport{dir: o.report, history: h}
	if r.figures, err = readFigures(o, last); err != nil {
		return nil, err
	}
	if r.record, err = os.ReadFile(o.language); err != nil {
		return nil, notEvaluable("%v", err)
	}
	if r.source, err = coverHTML(o.in.root, o.in.profile); err != nil {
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
	change := noPrevious
	if last := r.history.before(o.version); last != nil {
		change = "was " + last.Coverage + "%"
	}
	r.summary = summary{Version: o.version, Last: r.language.last, Compiler: compilerRows(r.ev.regions, string(funcText), module, change)}
	r.summary.Languages, r.summary.Holes = r.language.tables()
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
	if err := r.write(); err != nil {
		return fail(errw, notEvaluable("%v", err))
	}
	s := statsOf(r.ev)
	s.names, s.forms = r.release.P1Names.plus(r.release.P2Names), r.release.P1Forms.plus(r.release.P2Forms)
	if err := writeStats(o.stats, s); err != nil {
		return fail(errw, notEvaluable("%v", err))
	}
	if err := r.summary.text(out); err != nil {
		return fail(errw, notEvaluable("%v", err))
	}
	_, _ = fmt.Fprintf(out, "\nreport for %s written under %s: coverage %s%%, %d needs-test\n", o.version, o.report, r.ev.coverage, r.release.NeedsTest)
	return exitReviewed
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
	s := summary{Last: l.last}
	s.Languages, s.Holes = l.tables()
	if err := os.MkdirAll(o.languageReport, 0o755); err != nil {
		return fail(errw, notEvaluable("%v", err))
	}
	if err := writeLanguage(o.languageReport, s, l); err != nil {
		return fail(errw, notEvaluable("%v", err))
	}
	if err := s.text(out); err != nil {
		return fail(errw, notEvaluable("%v", err))
	}
	_, _ = fmt.Fprintf(out, "pages written under %s\n", o.languageReport)
	return exitReviewed
}

// historyName is the history's name in the folder of every release's report.
const historyName = "history.json"

func (r *releaseReport) write() error {
	dir, version := r.dir, r.release.Version
	detail := filepath.Join(dir, version)
	if err := os.MkdirAll(detail, 0o755); err != nil {
		return err
	}
	// Older releases' detail is kept at their tags, not in the tree.
	entries, err := os.ReadDir(dir)
	if err != nil {
		return err
	}
	for _, e := range entries {
		if e.IsDir() && e.Name() != version {
			if err := os.RemoveAll(filepath.Join(dir, e.Name())); err != nil {
				return err
			}
		}
	}
	if err := os.WriteFile(filepath.Join(detail, "coverage.html"), r.source, 0o644); err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(detail, languageRecordName), r.record, 0o644); err != nil {
		return err
	}
	if err := writeLanguage(detail, r.summary, r.language); err != nil {
		return err
	}
	gaps := map[string]any{"Version": version, "Coverage": r.ev.coverage, "Regions": regionReports(r.ev)}
	if err := writePage(filepath.Join(detail, "gaps.html"), gapsTemplate, gaps); err != nil {
		return err
	}
	r.history.record(r.release)
	if err := r.history.write(filepath.Join(dir, historyName)); err != nil {
		return err
	}
	return writePage(filepath.Join(dir, "index.html"), indexTemplate, map[string]any{"Current": version, "Rows": r.history.rows(version)})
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
	p2, err := regress.CaseCount(filepath.Join(o.in.root, filepath.FromSlash(regress.TargetP2.Root)))
	if err != nil {
		return fail(errw, notEvaluable("%v", err))
	}
	p1, err := regress.P1CaseCount(filepath.Join(o.in.root, filepath.FromSlash(regress.TargetP1.Root)))
	if err != nil {
		return fail(errw, notEvaluable("%v", err))
	}
	_, _ = fmt.Fprintf(out, "release-gate %s: all %d steps passed; %d P2 golden cases (%d declared in internal/regress/declared.go); %d P1 golden cases; coverage %s%%; language names %v, forms %v; unexecuted blocks: %d needs-test, %d defensive, %d host-failure, %d not classified\n",
		o.version, gateSteps, p2, len(regress.Declared), p1, s.coverage, s.names, s.forms, s.needsTest, s.defensive, s.hostFailure, s.notClassified)
	return exitReviewed
}
