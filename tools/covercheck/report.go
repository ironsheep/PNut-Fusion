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

	"github.com/ironsheep/PNut-Fusion/internal/regress"
)

// tagURL is where the detail of a release lives once it is no longer the
// current one: at the release's tag.
const tagURL = "https://github.com/ironsheep/PNut-Fusion/tree/v%s/docs/coverage/%s"

var versionPattern = regexp.MustCompile(`^(\d+)\.(\d+)\.(\d+)(-[0-9A-Za-z.-]+)?$`)

// release is one row of the history.
type release struct {
	Version   string `json:"version"`
	Coverage  string `json:"coverage"`
	NeedsTest int    `json:"needsTest"`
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
	var h history
	if err := json.Unmarshal(data, &h); err != nil {
		return history{}, fmt.Errorf("%s: %w", file, err)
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
	Current      bool
	DetailURL    string
}

func (h history) rows(current string) []historyRow {
	rows := make([]historyRow, 0, len(h.Releases))
	for i, r := range h.Releases {
		row := historyRow{Version: r.Version, Coverage: r.Coverage, NeedsTest: r.NeedsTest, PrevCoverage: noPrevious, PrevNeeds: noPrevious, Current: r.Version == current}
		if i > 0 {
			row.PrevCoverage = "was " + h.Releases[i-1].Coverage + "%"
			row.PrevNeeds = "was " + strconv.Itoa(h.Releases[i-1].NeedsTest)
		}
		if row.Current {
			row.DetailURL = r.Version + "/gaps.html"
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
	Gaps      []gapRow
}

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
		rr.Gaps = append(rr.Gaps, gapRow{At: g.at(), Func: g.key.Func, Class: g.entry.Class, Reason: g.entry.Reason, Text: g.key.Text, Blocks: g.blocks})
		switch g.entry.Class {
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
<p>Coverage is the <code>go tool cover -func</code> total over every package the release binary links, measured over the unit tests and every regression suite together. The needs-test count is the number of unexecuted blocks the review classes as reachable by a test that does not exist yet. Each figure is shown beside the previous release's.</p>
<p>Current release {{.Current}}: <a href="{{.Current}}/coverage.html">annotated source</a>, <a href="{{.Current}}/gaps.html">gap report by compiler region</a>. Detail for older releases is at their tags.</p>
<table>
<tr><th>Version</th><th>Coverage</th><th>Needs-test</th><th>Detail</th></tr>
{{range .Rows}}<tr><td>{{.Version}}</td><td>{{.Coverage}}% ({{.PrevCoverage}})</td><td>{{.NeedsTest}} ({{.PrevNeeds}})</td><td><a href="{{.DetailURL}}">{{if .Current}}current{{else}}tag{{end}}</a></td></tr>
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
<p>Coverage {{.Coverage}}%. Unexecuted blocks by compiler region (package), regions with the most needs-test blocks first. <a href="coverage.html">Annotated source</a>. <a href="../index.html">History</a>.</p>
<table>
<tr><th>Region</th><th>Statements</th><th>Coverage</th><th>needs-test</th><th>defensive</th><th>host-failure</th></tr>
{{range .Regions}}<tr><td><a href="#{{.Dir}}">{{.Dir}}</a></td><td>{{.Statement}}</td><td>{{.Percent}}%</td><td>{{.NeedsTest}}</td><td>{{.Defensive}}</td><td>{{.HostFail}}</td></tr>
{{end}}</table>
{{range .Regions}}{{if .Gaps}}<h2 id="{{.Dir}}">{{.Dir}}</h2>
<table>
<tr><th>Where</th><th>Function</th><th>Class</th><th>Reason</th><th>Block</th></tr>
{{range .Gaps}}<tr class="{{.Class}}"><td>{{.At}}</td><td>{{.Func}}</td><td>{{.Class}}</td><td>{{.Reason}}</td><td><code>{{.Text}}</code></td></tr>
{{end}}</table>
{{end}}{{end}}</body>
</html>
`))

// runReport writes the report for one release under o.report: the gap
// report, the history file and the index. It judges the run first, exactly as
// the check does, and refuses a run the check would not pass or a check
// record that is not this run's.
func runReport(o options, out, errw io.Writer) int {
	if !versionPattern.MatchString(o.version) {
		return fail(errw, notEvaluable("-version %q is not a release version x.y.z", o.version))
	}
	recorded, err := readStats(o.stats)
	if err != nil {
		return fail(errw, err)
	}
	ev, err := evaluate(o.in)
	if err != nil {
		return fail(errw, err)
	}
	if n := len(ev.unreviewed()); n > 0 {
		return fail(errw, &exitError{code: exitUnreviewed, msg: fmt.Sprintf("%d unexecuted blocks are not reviewed; run make coverage-check", n)})
	}
	if statsOf(ev) != recorded {
		return fail(errw, notEvaluable("%s is not this run's record; run make coverage-check again", o.stats))
	}
	// The annotated source comes first: a profile go tool cover cannot read
	// leaves the report directory as it was.
	source, err := coverHTML(o.in.root, o.in.profile)
	if err != nil {
		return fail(errw, notEvaluable("%v", err))
	}
	if err := writeReport(o.report, o.version, ev, source); err != nil {
		return fail(errw, notEvaluable("%v", err))
	}
	_, _ = fmt.Fprintf(out, "report for %s written under %s: coverage %s%%, %d needs-test\n", o.version, o.report, ev.coverage, ev.count(classNeedsTest))
	return exitReviewed
}

func writeReport(dir, version string, ev *evaluation, source []byte) error {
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
	if err := os.WriteFile(filepath.Join(detail, "coverage.html"), source, 0o644); err != nil {
		return err
	}
	var gaps bytes.Buffer
	err = gapsTemplate.Execute(&gaps, map[string]any{"Version": version, "Coverage": ev.coverage, "Regions": regionReports(ev)})
	if err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(detail, "gaps.html"), gaps.Bytes(), 0o644); err != nil {
		return err
	}
	histFile := filepath.Join(dir, "history.json")
	h, err := readHistory(histFile)
	if err != nil {
		return err
	}
	h.record(release{Version: version, Coverage: ev.coverage, NeedsTest: ev.count(classNeedsTest)})
	if err := h.write(histFile); err != nil {
		return err
	}
	var index bytes.Buffer
	if err := indexTemplate.Execute(&index, map[string]any{"Current": version, "Rows": h.rows(version)}); err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(dir, "index.html"), index.Bytes(), 0o644)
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
	_, _ = fmt.Fprintf(out, "release-gate %s: all %d steps passed; %d P2 golden cases (%d declared in internal/regress/declared.go); %d P1 golden cases; coverage %s%%; unexecuted blocks reviewed: %d needs-test, %d defensive, %d host-failure\n",
		o.version, gateSteps, p2, len(regress.Declared), p1, s.coverage, s.needsTest, s.defensive, s.hostFailure)
	return exitReviewed
}
