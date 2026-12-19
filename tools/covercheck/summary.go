package main

import (
	"cmp"
	"fmt"
	"io"
	"regexp"
	"slices"
	"strings"
	"text/tabwriter"

	"github.com/ironsheep/PNut-Fusion/internal/langform"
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

// summary is the figures of a run in short.
type summary struct {
	Version   string // "" for a run that is of no release
	Languages []languageTable
	Holes     []hole
	Compiler  []compilerRow // none in a run that measured no code
}

type languageTable struct {
	Chip string
	Rows []languageRow
}

type languageRow struct {
	Title        string
	Link         string // where the elements are listed, "" for the total
	Names        string
	NamesPercent string
	Forms        string
	FormsPercent string
	Change       string
}

type hole struct {
	Chip, Title, Link string
	Uncovered         int
	Adds              string
}

// compilerRow is the code of one part of the compiler.
type compilerRow struct {
	Title      string
	Statements string
	Percent    string
	Reached    string // functions some test ran
	Full       string // functions all of whose statements ran
}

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

func (l *language) row(title, link string, names, forms count, isNew, lost int) languageRow {
	r := languageRow{Title: title, Link: link, Names: "–", NamesPercent: names.percent(), Forms: "–", FormsPercent: forms.percent(), Change: l.change(isNew, lost)}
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
		t := languageTable{Chip: chipTitle(chip)}
		names, forms := l.totals(chip)
		isNew, lost := 0, 0
		for _, g := range l.groups {
			if g.chip != chip {
				continue
			}
			isNew, lost = isNew+g.isNew, lost+g.lost
			title, target := kindTitles[g.kind], elementsLink(chip, g.kind)
			t.Rows = append(t.Rows, l.row(title, target, g.names, g.forms, g.isNew, g.lost))
			if n := g.uncovered(); n > 0 {
				holes = append(holes, hole{Chip: t.Chip, Title: title, Link: target, Uncovered: n,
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

// chipOf is the chip whose compiler a file or folder of the repository is part
// of, and 0 for what the two compilers share.
func chipOf(path string) langform.Chip {
	path += "/"
	switch {
	case strings.HasPrefix(path, "internal/p1/"):
		return langform.P1
	case strings.HasPrefix(path, "internal/p2/"):
		return langform.P2
	}
	return 0
}

// compilerRows are the code of each compiler, of what they share and of all of
// it. funcText is the go tool cover -func output of the run.
func compilerRows(regions []region, funcText, module string) []compilerRow {
	type part struct {
		title                 string
		statements            count
		functions, full, seen int
	}
	p1, p2, shared, total := &part{title: "P1 compiler"}, &part{title: "P2 compiler"}, &part{title: "Shared code"}, &part{title: "Total"}
	of := func(path string) []*part {
		switch chipOf(path) {
		case langform.P1:
			return []*part{p1, total}
		case langform.P2:
			return []*part{p2, total}
		}
		return []*part{shared, total}
	}
	for _, r := range regions {
		for _, p := range of(r.dir) {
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
	var rows []compilerRow
	for _, p := range []*part{p1, p2, shared, total} {
		rows = append(rows, compilerRow{Title: p.title, Statements: p.statements.String(), Percent: p.statements.percent(),
			Reached: count{p.seen, p.functions}.String(), Full: count{p.full, p.functions}.String()})
	}
	return rows
}

// text writes the summary as plain text.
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
		_, _ = fmt.Fprintln(tw, "The compiler itself\tstatements\t\tfunctions reached\tfunctions fully covered")
		for _, r := range s.Compiler {
			_, _ = fmt.Fprintf(tw, "  %s\t%s\t%s\t%s\t%s\n", r.Title, r.Statements, r.Percent, r.Reached, r.Full)
		}
	}
	return tw.Flush()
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
