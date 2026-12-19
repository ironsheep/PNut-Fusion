package main

import (
	"bytes"
	"cmp"
	"fmt"
	"html/template"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"text/tabwriter"

	"github.com/ironsheep/PNut-Fusion/internal/langform"
	"github.com/ironsheep/PNut-Fusion/internal/tools/langcov"
)

// kindTitles are the kinds' names as the reports' rows.
var kindTitles = map[langform.Kind]string{
	langform.Instruction:  "Instructions",
	langform.Condition:    "Conditions",
	langform.Operator:     "Operators",
	langform.Constant:     "Constants",
	langform.Variable:     "Variables",
	langform.Effect:       "Flag effects",
	langform.Directive:    "Assembly directives",
	langform.Register:     "Registers",
	langform.Method:       "Methods",
	langform.Keyword:      "Keywords",
	langform.DebugCommand: "DEBUG commands",
	langform.Separator:    "Separators",
	langform.Operand:      "Assembly operands",
	langform.Literal:      "Numbers and strings",
	langform.Declaration:  "Declarations",
	langform.Version:      "Language versions",
	langform.Diagnostic:   "Error messages",
}

// maxHoles is how many of the groups with the most left to cover the summary
// shows.
const maxHoles = 10

// summary is the one page of figures.
type summary struct {
	Version   string // "" for a run that is of no release
	Last      string // the release Change is since, or ""
	Languages []languageTable
	Holes     []hole
	Compiler  []compilerRow // none in a run that measured no code
}

type languageTable struct {
	Chip string
	Page string // the detail page
	Rows []languageRow
}

type languageRow struct {
	Title        string
	ID           string // the group's place in the detail page, "" for the total
	Names        string
	NamesPercent string
	Forms        string
	FormsPercent string
	Change       string
}

type hole struct {
	Chip, Title, Page, ID string
	Uncovered             int
	Adds                  string
}

// compilerRow is the code of one part of the compiler.
type compilerRow struct {
	Title      string
	Statements string
	Percent    string
	Reached    string // functions some test ran
	Full       string // functions all of whose statements ran
	Change     string
}

// detailPage is the name of the page of a chip's elements.
func detailPage(chip langform.Chip) string { return "language-" + chip.String() + ".html" }

func chipTitle(chip langform.Chip) string { return strings.ToUpper(chip.String()) }

// change is the count of elements gained and lost since the last release.
func (l *language) change(isNew, lost int) string {
	switch {
	case l.last == "":
		return "first figures"
	case isNew == 0 && lost == 0:
		return "none"
	case lost == 0:
		return fmt.Sprintf("+%d", isNew)
	case isNew == 0:
		return fmt.Sprintf("−%d", lost)
	}
	return fmt.Sprintf("+%d −%d", isNew, lost)
}

func (l *language) row(title, id string, names, forms count, isNew, lost int) languageRow {
	r := languageRow{Title: title, ID: id, Names: "–", NamesPercent: names.percent(), Forms: "–", FormsPercent: forms.percent(), Change: l.change(isNew, lost)}
	if names.all > 0 {
		r.Names = names.String()
	}
	if forms.all > 0 {
		r.Forms = forms.String()
	}
	return r
}

// tables are the rows of each chip, its total last, and the largest holes of
// both.
func (l *language) tables() ([]languageTable, []hole) {
	var tables []languageTable
	var holes []hole
	for _, chip := range []langform.Chip{langform.P1, langform.P2} {
		t := languageTable{Chip: chipTitle(chip), Page: detailPage(chip)}
		names, forms := l.totals(chip)
		isNew, lost := 0, 0
		for _, g := range l.groups {
			if g.chip != chip {
				continue
			}
			isNew, lost = isNew+g.isNew, lost+g.lost
			title, id := kindTitles[g.kind], g.kind.String()
			t.Rows = append(t.Rows, l.row(title, id, g.names, g.forms, g.isNew, g.lost))
			if n := g.uncovered(); n > 0 {
				holes = append(holes, hole{Chip: t.Chip, Title: title, Page: t.Page, ID: id, Uncovered: n,
					Adds: fmt.Sprintf("%.1f points", 100*float64(n)/float64(names.all+forms.all))})
			}
		}
		t.Rows = append(t.Rows, l.row("Total", "", names, forms, isNew, lost))
		tables = append(tables, t)
	}
	slices.SortStableFunc(holes, func(a, b hole) int { return cmp.Compare(b.Uncovered, a.Uncovered) })
	return tables, holes[:min(len(holes), maxHoles)]
}

// funcLine is one function of the go tool cover -func output: its file and the
// share of its statements that ran.
var funcLine = regexp.MustCompile(`(?m)^(\S+?):\d+:\s+\S+\s+(\d+\.\d)%$`)

// compilerRows are the code of each compiler, of what they share and of all of
// it. funcText is the go tool cover -func output of the run, and change is the
// total's.
func compilerRows(regions []region, funcText, module, change string) []compilerRow {
	type part struct {
		title                 string
		statements            count
		functions, full, seen int
	}
	parts := []*part{{title: "P1 compiler"}, {title: "P2 compiler"}, {title: "Shared code"}, {title: "Total"}}
	of := func(path string) []*part {
		switch {
		case strings.HasPrefix(path, "internal/p1/"):
			return []*part{parts[0], parts[3]}
		case strings.HasPrefix(path, "internal/p2/"):
			return []*part{parts[1], parts[3]}
		}
		return []*part{parts[2], parts[3]}
	}
	for _, r := range regions {
		for _, p := range of(r.dir + "/") {
			p.statements = p.statements.plus(count{r.covered, r.stmts})
		}
	}
	for _, m := range funcLine.FindAllStringSubmatch(funcText, -1) {
		for _, p := range of(strings.TrimPrefix(m[1], module+"/")) {
			p.functions++
			if m[2] != "0.0" {
				p.seen++
			}
			if m[2] == "100.0" {
				p.full++
			}
		}
	}
	rows := make([]compilerRow, 0, len(parts))
	for _, p := range parts {
		rows = append(rows, compilerRow{Title: p.title, Statements: p.statements.String(), Percent: p.statements.percent(),
			Reached: count{p.seen, p.functions}.String(), Full: count{p.full, p.functions}.String(), Change: "–"})
	}
	rows[len(rows)-1].Change = change
	return rows
}

// text writes the summary as a page of plain text.
func (s summary) text(w io.Writer) error {
	tw := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
	for _, t := range s.Languages {
		_, _ = fmt.Fprintf(tw, "%s language\tnames\t\tforms\t\tchange\n", t.Chip)
		for _, r := range t.Rows {
			_, _ = fmt.Fprintf(tw, "  %s\t%s\t%s\t%s\t%s\t%s\n", r.Title, r.Names, r.NamesPercent, r.Forms, r.FormsPercent, r.Change)
		}
		_, _ = fmt.Fprintln(tw)
	}
	if len(s.Holes) > 0 {
		_, _ = fmt.Fprintln(tw, "Largest holes\tuncovered\tclosing it adds")
		for _, h := range s.Holes {
			_, _ = fmt.Fprintf(tw, "  %s %s\t%d\t%s\n", h.Chip, h.Title, h.Uncovered, h.Adds)
		}
		_, _ = fmt.Fprintln(tw)
	}
	if len(s.Compiler) > 0 {
		_, _ = fmt.Fprintln(tw, "The compiler itself\tstatements\t\tfunctions reached\tfunctions fully covered\tchange")
		for _, r := range s.Compiler {
			_, _ = fmt.Fprintf(tw, "  %s\t%s\t%s\t%s\t%s\t%s\n", r.Title, r.Statements, r.Percent, r.Reached, r.Full, r.Change)
		}
	}
	return tw.Flush()
}

// pageStyle is the style of the report's pages.
const pageStyle = `<style>
body { font-family: sans-serif; margin: 2em; }
table { border-collapse: collapse; margin-bottom: 1.5em; }
th, td { border: 1px solid #999; padding: 0.2em 0.6em; text-align: left; vertical-align: top; }
td.n, th.n { text-align: right; }
tr.total { font-weight: bold; }
tr.gap { background: #fdd; }
tr.single { background: #ffd; }
</style>
`

var summaryTemplate = template.Must(template.New("summary").Parse(`<!DOCTYPE html>
<html lang="en">
<head>
<meta charset="utf-8">
<title>PNut-Fusion {{.Version}} coverage summary</title>
` + pageStyle + `</head>
<body>
<h1>PNut-Fusion {{.Version}} coverage summary</h1>
<p>A name or form of a language is covered when a regression case that uses it compiles to output equal to its expected file. A form is one way a name can be written that gives different code.{{if .Last}} Changes are since {{.Last}}.{{end}}</p>
{{range .Languages}}{{$page := .Page}}<h2>{{.Chip}} language</h2>
<table>
<tr><th>Kind</th><th class="n">Names covered</th><th class="n">%</th><th class="n">Forms covered</th><th class="n">%</th><th class="n">Change</th></tr>
{{range .Rows}}<tr{{if not .ID}} class="total"{{end}}><td>{{if .ID}}<a href="{{$page}}#{{.ID}}">{{.Title}}</a>{{else}}<a href="{{$page}}">{{.Title}}</a>{{end}}</td><td class="n">{{.Names}}</td><td class="n">{{.NamesPercent}}</td><td class="n">{{.Forms}}</td><td class="n">{{.FormsPercent}}</td><td class="n">{{.Change}}</td></tr>
{{end}}</table>
{{end}}{{if .Holes}}<h2>Largest holes</h2>
<table>
<tr><th>Chip</th><th>Kind</th><th class="n">Not covered</th><th class="n">Covering all of it adds to the chip</th></tr>
{{range .Holes}}<tr><td>{{.Chip}}</td><td><a href="{{.Page}}#{{.ID}}">{{.Title}}</a></td><td class="n">{{.Uncovered}}</td><td class="n">{{.Adds}}</td></tr>
{{end}}</table>
{{end}}{{if .Compiler}}<h2>The compiler itself</h2>
<p>Go measures statements, not lines. <a href="gaps.html">What is not covered</a>. <a href="coverage.html">Annotated source</a>.</p>
<table>
<tr><th>Part</th><th class="n">Statements covered</th><th class="n">%</th><th class="n">Functions reached</th><th class="n">Functions fully covered</th><th class="n">Change</th></tr>
{{range .Compiler}}<tr{{if eq .Title "Total"}} class="total"{{end}}><td>{{.Title}}</td><td class="n">{{.Statements}}</td><td class="n">{{.Percent}}</td><td class="n">{{.Reached}}</td><td class="n">{{.Full}}</td><td class="n">{{.Change}}</td></tr>
{{end}}</table>
<p><a href="../index.html">History</a>.</p>
{{end}}</body>
</html>
`))

// detail is the page of one chip's elements.
type detail struct {
	Version, Chip, Last string
	Summary             string
	New, Lost, Delisted []string
	Noted               []notedRow
	StaleNotes          []string
	Groups              []detailGroup
}

type notedRow struct{ Element, Reason string }

type detailGroup struct {
	ID, Title, Summary string
	Rows               []detailRow
}

type detailRow struct {
	Name, Form string
	Cases      int
	Case       string
	Reviewed   bool
	SameAs     string
	Class      string
}

// describe is an element as the lists of a page name it.
func describe(k langform.Key) string {
	s := kindTitles[k.Kind] + ": " + k.Name
	if k.Form != "" {
		s += ", " + k.Form
	}
	return s
}

func describeAll(chip langform.Chip, keys []langform.Key) []string {
	var out []string
	for _, k := range keys {
		if k.Chip == chip {
			out = append(out, describe(k))
		}
	}
	return out
}

func (l *language) detail(version string, chip langform.Chip) detail {
	names, forms := l.totals(chip)
	d := detail{Version: version, Chip: chipTitle(chip), Last: l.last, Summary: covered(names, forms),
		Delisted: describeAll(chip, l.delisted), StaleNotes: describeAll(chip, l.staleNotes)}
	for _, e := range l.changed {
		switch {
		case e.Key.Chip != chip:
		case e.isNew:
			d.New = append(d.New, describe(e.Key))
		default:
			d.Lost = append(d.Lost, describe(e.Key))
		}
	}
	for _, e := range l.noted {
		if e.Key.Chip == chip {
			d.Noted = append(d.Noted, notedRow{describe(e.Key), e.note})
		}
	}
	for _, g := range l.groups {
		if g.chip != chip {
			continue
		}
		dg := detailGroup{ID: g.kind.String(), Title: kindTitles[g.kind], Summary: covered(g.names, g.forms)}
		for _, e := range g.elements {
			r := detailRow{Name: e.Key.Name, Form: e.Key.Form, Cases: e.Cases, Case: e.Case, Reviewed: e.Basis == langcov.Reviewed, SameAs: e.sameAs}
			switch e.Cases {
			case 0:
				r.Class = "gap"
			case 1:
				r.Class = "single"
			}
			dg.Rows = append(dg.Rows, r)
		}
		d.Groups = append(d.Groups, dg)
	}
	return d
}

// covered is the figures of some names and forms in words.
func covered(names, forms count) string {
	var parts []string
	if names.all > 0 {
		parts = append(parts, fmt.Sprintf("%v names covered (%s)", names, names.percent()))
	}
	if forms.all > 0 {
		parts = append(parts, fmt.Sprintf("%v forms covered (%s)", forms, forms.percent()))
	}
	return strings.Join(parts, ", ")
}

var detailTemplate = template.Must(template.New("detail").Parse(`<!DOCTYPE html>
<html lang="en">
<head>
<meta charset="utf-8">
<title>PNut-Fusion {{.Version}} {{.Chip}} language coverage</title>
` + pageStyle + `</head>
<body>
<h1>PNut-Fusion {{.Version}} {{.Chip}} language coverage</h1>
<p>{{.Summary}}. In each table the uncovered ones come first (red); one that a single case proves is yellow. <a href="summary.html">Summary</a>.</p>
{{define "list"}}<ul>
{{range .}}<li>{{.}}</li>
{{end}}</ul>
{{end}}{{if .Lost}}<h2>Covered at {{.Last}} and not now</h2>
{{template "list" .Lost}}{{end}}{{if .New}}<h2>Newly covered since {{.Last}}</h2>
{{template "list" .New}}{{end}}{{if .Delisted}}<h2>Taken off the list since {{.Last}}</h2>
{{template "list" .Delisted}}{{end}}{{if .Noted}}<h2>No reference compiler can judge these</h2>
<p>They are in no figure on this page.</p>
<table>
<tr><th>Element</th><th>Reason</th></tr>
{{range .Noted}}<tr><td>{{.Element}}</td><td>{{.Reason}}</td></tr>
{{end}}</table>
{{end}}{{if .StaleNotes}}<h2>Notes that are out of date</h2>
<p>Each is for an element that is covered now, or is not on the list.</p>
{{template "list" .StaleNotes}}{{end}}{{range .Groups}}<h2 id="{{.ID}}">{{.Title}}</h2>
<p>{{.Summary}}.</p>
<table>
<tr><th>Name</th><th>Form</th><th class="n">Cases</th><th>First case</th></tr>
{{range .Rows}}<tr{{if .Class}} class="{{.Class}}"{{end}}><td><code>{{.Name}}</code></td><td>{{.Form}}</td><td class="n">{{.Cases}}</td><td>{{.Case}}{{if .Reviewed}} (expected file corrects the reference){{end}}{{if .SameAs}}same code as <code>{{.SameAs}}</code>{{end}}</td></tr>
{{end}}</table>
{{end}}</body>
</html>
`))

// writeLanguage writes the summary and the two pages of elements to dir.
func writeLanguage(dir string, s summary, l *language) error {
	if err := writePage(filepath.Join(dir, "summary.html"), summaryTemplate, s); err != nil {
		return err
	}
	for _, chip := range []langform.Chip{langform.P1, langform.P2} {
		if err := writePage(filepath.Join(dir, detailPage(chip)), detailTemplate, l.detail(s.Version, chip)); err != nil {
			return err
		}
	}
	return nil
}

func writePage(file string, page *template.Template, data any) error {
	var b bytes.Buffer
	if err := page.Execute(&b, data); err != nil {
		return err
	}
	return os.WriteFile(file, b.Bytes(), 0o644)
}
