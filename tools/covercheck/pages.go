package main

import (
	"fmt"
	"os"
	"path"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/ironsheep/PNut-Fusion/internal/langform"
	"github.com/ironsheep/PNut-Fusion/internal/regress"
	"github.com/ironsheep/PNut-Fusion/internal/tools/langcov"
)

// repositoryURL is where the links of a release's report lead: each to a file as
// it is at the release's tag, so that a later change does not move it.
const repositoryURL = "https://github.com/ironsheep/PNut-Fusion"

// The names of the pages. GitHub shows a folder's README.md under its list of
// files, so the front page of a folder has that name.
const (
	frontPage = "README.md"
	gapsPage  = "gaps.md"
)

// notRecorded stands for a figure a release did not record.
const notRecorded = "not recorded"

// measure is one figure of a release: its text and the number a change of it is
// counted in. It has no text when the release did not record it.
type measure struct {
	text     string
	value    float64
	decimals int
}

func numberOf(n int) measure { return measure{text: strconv.Itoa(n), value: float64(n)} }

// casesOf is a number of cases, of which a release that has the chip's compiler
// has some.
func casesOf(n int) measure {
	if n == 0 {
		return measure{}
	}
	return numberOf(n)
}

func countOf(c count) measure {
	if c.all == 0 {
		return measure{}
	}
	return measure{text: c.String(), value: float64(c.covered)}
}

// percentOf is a share written to one decimal, as "95.9".
func percentOf(s string) measure {
	value, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return measure{}
	}
	return measure{text: s + "%", value: value, decimals: 1}
}

func shareOf(c count) measure { return percentOf(strings.TrimSuffix(c.percent(), "%")) }

// since is the change of a figure from the one before, "" when there is none to
// tell of.
func (m measure) since(was measure) string {
	if m.text == "" || was.text == "" || m.value == was.value {
		return ""
	}
	return strings.Replace(fmt.Sprintf("%+.*f", m.decimals, m.value-was.value), "-", "−", 1)
}

// figure is a figure the releases are followed by.
type figure struct {
	title string
	of    func(release) measure
}

// subject is the figures of one thing the releases are followed by. A release
// that did not record the first of them did not have the thing.
type subject struct {
	title   string
	figures []figure
}

var subjects = []subject{
	{"Propeller 1", []figure{
		{"Golden cases", func(r release) measure { return casesOf(r.P1Cases) }},
		{"Language names", func(r release) measure { return countOf(r.P1Names) }},
		{"Language forms", func(r release) measure { return countOf(r.P1Forms) }},
		{"P1 compiler code", func(r release) measure { return shareOf(r.P1Code) }},
		{"OpenSpin's code", func(r release) measure { return shareOf(r.OpenSpin) }},
	}},
	{"Propeller 2", []figure{
		{"Golden cases", func(r release) measure { return casesOf(r.P2Cases) }},
		{"Language names", func(r release) measure { return countOf(r.P2Names) }},
		{"Language forms", func(r release) measure { return countOf(r.P2Forms) }},
		{"P2 compiler code", func(r release) measure { return shareOf(r.P2Code) }},
	}},
	{"Both chips", []figure{
		{"All code", func(r release) measure { return percentOf(r.Coverage) }},
		{"Shared code", func(r release) measure { return shareOf(r.SharedCode) }},
		{"Blocks with no test yet", func(r release) measure { return numberOf(r.NeedsTest) }},
	}},
}

// meanings say what the figures are of.
var meanings = []string{
	bold("Golden cases") + " are the test programs whose output, or error, must equal an expected file.",
	bold("Language names") + " are the words and symbols of the language: instructions, operators, methods, constants. One is covered when a golden case that uses it passes.",
	bold("Language forms") + " are the ways to write a name that give different code, covered in the same way.",
	bold("Code") + " is the share of the compiler's own statements that the tests run.",
	bold("OpenSpin's code") + " is the share of that reference compiler's lines that the P1 cases run.",
	bold("Blocks with no test yet") + " are pieces of the compiler's code that a test could run and none does.",
}

// progress is the front page of all releases: the figures of each, newest first,
// for each chip. hasReport says whether the report of a release is in the tree;
// that of an older one is at its tag.
func (h history) progress(hasReport func(version string) bool) *page {
	p := &page{}
	p.heading(1, "Test coverage by release")
	p.paragraph("What the tests prove of each compiler, release by release, newest first. The change from the release before is in brackets.")
	if last := h.before(""); last != nil && hasReport(last.Version) {
		newest := last.Version
		p.paragraph(link(bold("The report of "+newest), newest+"/"+frontPage) + " has every name and form, the case that covers it, and the code no test runs yet. " +
			link("Coverage.md", "../../Coverage.md") + " says how the figures are measured.")
	}
	for _, s := range subjects {
		columns := []string{"Release"}
		for _, f := range s.figures {
			columns = append(columns, ">"+f.title)
		}
		var rows [][]string
		for i := len(h.Releases) - 1; i >= 0; i-- {
			r := h.Releases[i]
			if s.figures[0].of(r).text == "" {
				continue
			}
			target := r.Version + "/" + frontPage
			if !hasReport(r.Version) {
				target = fmt.Sprintf("%s/tree/v%s/docs/coverage/%s", repositoryURL, r.Version, r.Version)
			}
			row := []string{link(r.Version, target)}
			for _, f := range s.figures {
				row = append(row, beside(f, r, h.before(r.Version)))
			}
			rows = append(rows, row)
		}
		if len(rows) > 0 {
			p.heading(2, s.title)
			p.table(columns, rows)
		}
	}
	p.heading(2, "What the figures mean")
	p.list(meanings)
	return p
}

// beside is a figure of a release with its change from the release before.
func beside(f figure, r release, last *release) string {
	now := f.of(r)
	if now.text == "" {
		return notRecorded
	}
	if last != nil {
		if change := now.since(f.of(*last)); change != "" {
			return now.text + " (" + change + ")"
		}
	}
	return now.text
}

// pageSet is what the pages of one run are written from.
type pageSet struct {
	root     string // the repository
	source   string // where the links to its files lead, up to their path in it
	summary  summary
	language *language
	code     *evaluation // nil for a run that measured no code
	now      release
	last     *release // the release before, if there is one
}

// write writes the pages to dir.
func (s *pageSet) write(dir string) error {
	pages := map[string]*page{frontPage: s.front(), chipPage(langform.P1): s.elementsOf(langform.P1)}
	for _, g := range s.language.groups {
		if g.chip == langform.P2 {
			pages[elementsPage(g.chip, g.kind)] = s.elementsOfKind(g)
		}
	}
	if s.code != nil {
		pages[gapsPage] = s.gaps()
	}
	for name, p := range pages {
		if err := p.write(filepath.Join(dir, name)); err != nil {
			return err
		}
	}
	return nil
}

// chipPage is the page of all of a chip's elements, which P1 has.
func chipPage(chip langform.Chip) string { return chip.String() + ".md" }

// elementsPage is the page with the elements of a kind. P2 has so many that each
// kind has a page of its own.
func elementsPage(chip langform.Chip, kind langform.Kind) string {
	if chip == langform.P1 {
		return chipPage(chip)
	}
	return chip.String() + "-" + anchor(kindTitles[kind]) + ".md"
}

// elementsLink is the target of a link to the elements of a kind.
func elementsLink(chip langform.Chip, kind langform.Kind) string {
	if chip == langform.P1 {
		return chipPage(chip) + "#" + anchor(kindTitles[kind])
	}
	return elementsPage(chip, kind)
}

func languageTitle(chip string) string { return "The " + chip + " language" }

// start begins a page with its title and the links to the others. current is the
// name of the one it is.
func (s *pageSet) start(title, current string) *page {
	p := &page{}
	if s.summary.Version != "" {
		title += ", " + s.summary.Version
	}
	p.heading(1, title)
	type entry struct{ title, target string }
	var entries []entry
	if s.summary.Version != "" {
		entries = append(entries, entry{"All releases", "../" + frontPage})
	}
	entries = append(entries, entry{"Summary", frontPage}, entry{"P1 language", chipPage(langform.P1)}, entry{"P2 language", frontPage + "#" + anchor(languageTitle("P2"))})
	if s.code != nil {
		entries = append(entries, entry{"Code no test runs", gapsPage})
	}
	var links []string
	for _, e := range entries {
		if e.target == current {
			links = append(links, bold(e.title))
		} else {
			links = append(links, link(e.title, e.target))
		}
	}
	p.paragraph(strings.Join(links, " · "))
	return p
}

// front is the summary.
func (s *pageSet) front() *page {
	title := "Test coverage"
	if s.code == nil {
		title = "Language coverage"
	}
	p := s.start(title, frontPage)
	if s.code != nil {
		s.changes(p)
	}
	for _, t := range s.summary.Languages {
		p.heading(2, languageTitle(t.Chip))
		var rows [][]string
		for _, r := range t.Rows {
			row := []string{r.Title, r.Names, r.NamesPercent, r.Forms, r.FormsPercent, r.Change}
			if r.Link == "" { // the total
				for i := range row {
					row[i] = bold(row[i])
				}
			} else {
				row[0] = link(r.Title, r.Link)
			}
			rows = append(rows, row)
		}
		p.table([]string{"Kind", ">Names covered", ">%", ">Forms covered", ">%", ">Change"}, rows)
	}
	if len(s.summary.Holes) > 0 {
		p.heading(2, "Where most is missing")
		var rows [][]string
		for _, h := range s.summary.Holes {
			rows = append(rows, []string{h.Chip, link(h.Title, h.Link), strconv.Itoa(h.Uncovered), h.Adds})
		}
		p.table([]string{"Chip", "Kind", ">Not covered", ">Covering all of it adds to the chip"}, rows)
	}
	if len(s.summary.Compiler) > 0 {
		p.heading(2, "The compiler's own code")
		p.paragraph("Go measures statements, not lines. " + link("The code no test runs", gapsPage) + " is listed with the reason for each piece.")
		var rows [][]string
		for _, r := range s.summary.Compiler {
			rows = append(rows, []string{r.Title, r.Statements, r.Percent, r.Reached, r.Full})
		}
		p.table([]string{"Part", ">Statements covered", ">%", ">Functions reached", ">Functions fully covered"}, rows)
	}
	s.exceptions(p)
	return p
}

// changes writes the figures of the release beside those of the one before.
func (s *pageSet) changes(p *page) {
	if s.last == nil {
		p.heading(2, "The figures")
	} else {
		p.heading(2, "What changed since "+s.last.Version)
	}
	gained, lost := 0, 0
	for _, g := range s.language.groups {
		gained, lost = gained+g.isNew, lost+g.lost
	}
	if gained > 0 {
		p.paragraph(fmt.Sprintf("Names and forms of the two languages covered now and not at %s: %s.", s.language.last, bold(strconv.Itoa(gained))))
	}
	if lost > 0 {
		p.paragraph(fmt.Sprintf("Names and forms covered at %s and not now: %s.", s.language.last, bold(strconv.Itoa(lost))))
	}
	columns := []string{"", "Figure", ">" + s.now.Version}
	if s.last != nil {
		columns = []string{"", "Figure", ">" + s.last.Version, ">" + s.now.Version, ">Change"}
	}
	var rows [][]string
	for _, subject := range subjects {
		for _, f := range subject.figures {
			now := f.of(s.now)
			if now.text == "" {
				continue
			}
			row := []string{subject.title, f.title, now.text}
			if s.last != nil {
				was := f.of(*s.last)
				before, change := was.text, now.since(was)
				if before == "" {
					before = notRecorded
				}
				if change != "" {
					change = bold(change)
				}
				row = []string{subject.title, f.title, before, now.text, change}
			}
			rows = append(rows, row)
		}
	}
	p.table(columns, rows)
}

// exceptions writes the elements the figures do not count, and those that were
// covered at the last release and are no more.
func (s *pageSet) exceptions(p *page) {
	l := s.language
	var lost []string
	for _, e := range l.changed {
		if e.lost {
			lost = append(lost, describe(e.Key))
		}
	}
	section := func(title, text string, items []string) {
		if len(items) == 0 {
			return
		}
		p.heading(2, title)
		if text != "" {
			p.paragraph(text)
		}
		p.list(items)
	}
	section("Covered at "+l.last+" and not now", "", lost)
	section("No longer in the language since "+l.last, "", describeAll(l.delisted))
	if len(l.noted) > 0 {
		p.heading(2, "What no reference compiler can judge")
		p.paragraph("These are in no figure.")
		var rows [][]string
		for _, e := range l.noted {
			rows = append(rows, []string{describe(e.Key), plain(e.note)})
		}
		p.table([]string{"Name or form", "Why"}, rows)
	}
	section("Notes that are out of date", "Each is for a name or form that is covered now, or is not in the language.", describeAll(l.staleNotes))
}

// describe is an element as the lists of a page name it.
func describe(k langform.Key) string {
	kind := chipTitle(k.Chip) + " " + kindTitles[k.Kind] + ": "
	switch {
	case k.Kind == langform.Diagnostic: // its form is the message, its name is the same for all
		return kind + plain(k.Form)
	case k.Form == "":
		return kind + plain(k.Name)
	}
	return kind + plain(k.Name) + ", " + plain(k.Form)
}

func describeAll(keys []langform.Key) []string {
	var out []string
	for _, k := range keys {
		out = append(out, describe(k))
	}
	return out
}

// elementsOf is the page of all the elements of a chip.
func (s *pageSet) elementsOf(chip langform.Chip) *page {
	p := s.start("Coverage of the "+chipTitle(chip)+" language", chipPage(chip))
	names, forms := s.language.totals(chip)
	p.paragraph(covered(names, forms) + ". " + readingElements)
	var kinds []string
	for _, g := range s.language.groups {
		if g.chip == chip {
			kinds = append(kinds, link(kindTitles[g.kind], "#"+anchor(kindTitles[g.kind])))
		}
	}
	p.paragraph(strings.Join(kinds, " · "))
	for _, g := range s.language.groups {
		if g.chip == chip {
			p.heading(2, kindTitles[g.kind])
			p.paragraph(covered(g.names, g.forms) + ".")
			s.elements(p, g)
		}
	}
	return p
}

// elementsOfKind is the page of the elements of one kind of a chip.
func (s *pageSet) elementsOfKind(g *group) *page {
	title := kindTitles[g.kind]
	p := s.start(fmt.Sprintf("Coverage of the %s language: %s", chipTitle(g.chip), title), elementsPage(g.chip, g.kind))
	p.paragraph(covered(g.names, g.forms) + ". " + readingElements)
	s.elements(p, g)
	return p
}

// readingElements says how the tables of elements are read.
const readingElements = "What is not covered comes first. A row with no form is the name itself. " + `"One case" is one of the cases that use it and pass.`

// elements writes the table of a group's elements.
func (s *pageSet) elements(p *page, g *group) {
	messages := g.kind == langform.Diagnostic // its form is the message, its name is the same for all
	columns := []string{"Name", "Form"}
	if messages {
		columns = []string{"Message"}
	}
	columns = append(columns, ">Cases", "One case")
	if g.isNew > 0 {
		columns = append(columns, "Since "+s.language.last)
	}
	var rows [][]string
	for _, e := range g.elements {
		row := []string{code(e.Key.Name), plain(e.Key.Form)}
		if messages {
			row = row[1:]
		}
		row = append(row, strconv.Itoa(e.Cases), s.proof(p, e))
		if g.isNew > 0 {
			mark := ""
			if e.isNew {
				mark = "new"
			}
			row = append(row, mark)
		}
		rows = append(rows, row)
	}
	p.table(columns, rows)
}

// proof is the case that covers an element, or what is said of one that none
// does.
func (s *pageSet) proof(p *page, e element) string {
	if e.Cases == 0 {
		text := bold("not covered")
		if e.lost {
			text += ", and was at " + s.language.last
		}
		if e.sameAs != "" {
			text += ", the same code as " + code(e.sameAs)
		}
		return text
	}
	text := plain(e.Case)
	if file := s.caseFile(e.Key.Chip, e.Case); file != "" {
		text = p.reference(text, s.source+escapePath(file))
	}
	if e.Basis == langcov.Reviewed {
		text += " (expected file corrects the reference)"
	}
	return text
}

// caseFolders are the folders of each chip's suites, by the suite's name.
var caseFolders = func() map[langform.Chip]map[string]string {
	p1, p2 := make(map[string]string), make(map[string]string)
	for _, s := range regress.P1Suites {
		p1[s.Name] = path.Join(regress.TargetP1.Root, s.Dir)
	}
	for _, s := range regress.P2Suites {
		p2[s.Name] = path.Join(regress.TargetP2.Root, s.Dir)
	}
	folders := map[langform.Chip]map[string]string{langform.P1: p1, langform.P2: p2}
	for _, s := range regress.MultiErrorSuites {
		chip := langform.P2
		if s.Target == regress.TargetP1 {
			chip = langform.P1
		}
		folders[chip][s.Name] = path.Join(s.Target.Root, s.Dir)
	}
	return folders
}()

// caseFile is the path in the repository of a case the record names by its suite
// and name: its source, or the folder that holds it. It is "" when there is
// neither.
func (s *pageSet) caseFile(chip langform.Chip, name string) string {
	suite, rest, _ := strings.Cut(name, "/")
	folder, ok := caseFolders[chip][suite]
	if !ok {
		return ""
	}
	file := path.Join(folder, rest)
	for _, candidate := range []string{file + ".spin2", file} {
		if _, err := os.Stat(filepath.Join(s.root, filepath.FromSlash(candidate))); err == nil {
			return candidate
		}
	}
	return ""
}

// gaps is the page of the code no test runs.
func (s *pageSet) gaps() *page {
	p := s.start("Code no test runs", gapsPage)
	p.paragraph(fmt.Sprintf("The tests run %s%% of the compiler's statements. This page lists every block they do not run, by package, the packages with the most tests still to write first. Each has one of these classes:", s.code.coverage))
	p.list([]string{
		code(classNeedsTest) + ": a test could run it and none does yet.",
		code(classDefensive) + ": a guard that no source, valid or invalid, can reach.",
		code(classHostFailure) + ": reached only when the operating system or a file fails.",
	})
	reports := regionReports(s.code)
	var rows [][]string
	for _, r := range reports {
		name := r.Dir
		if len(r.Gaps) > 0 {
			name = link(r.Dir, "#"+anchor(r.Dir))
		}
		rows = append(rows, []string{name, r.Statements.String(), r.Statements.percent(), strconv.Itoa(r.NeedsTest), strconv.Itoa(r.Defensive), strconv.Itoa(r.HostFail), strconv.Itoa(r.NoClass)})
	}
	p.table([]string{"Package", ">Statements run", ">%", ">" + classNeedsTest, ">" + classDefensive, ">" + classHostFailure, ">" + notClassified}, rows)
	for _, r := range reports {
		if len(r.Gaps) == 0 {
			continue
		}
		p.heading(2, r.Dir)
		rows = nil
		for _, g := range r.Gaps {
			at := link(plain(fmt.Sprintf("%s:%d", path.Base(g.File), g.Line)), fmt.Sprintf("%s%s#L%d", s.source, escapePath(g.File), g.Line))
			rows = append(rows, []string{at, code(g.Func), g.Class, plain(g.Reason), code(g.Text)})
		}
		p.table([]string{"Where", "Function", "Class", "Reason", "Block"}, rows)
	}
	return p
}
