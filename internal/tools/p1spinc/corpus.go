package main

import (
	"fmt"
	"os"
	"path"
	"path/filepath"
	"strings"

	"github.com/ironsheep/PNut-Fusion/internal/p1corpus"
	"github.com/ironsheep/PNut-Fusion/internal/regress/p1run"
)

// programsArea is the area directory the research's cases are in.
const programsArea = "PROGRAMS"

// committed is the committed P1 program corpus, with the documents that say
// where each top of the source went.
type committed struct {
	m        *p1corpus.Manifest
	caseOf   map[string]string // folder in All/ -> case folder
	dups     map[string]string // duplicate top -> the top it is folded into
	notKept  map[string]string // top of a case folder the corpus does not keep -> that case folder
	excluded map[string]string // top -> licence class
	refused  map[string]bool
	register map[string]string // top -> category
}

// loadCommitted reads the PROGRAMS manifest of the corpus folder, and
// SOURCES.md and NONCOMPILING.md beside it.
func loadCommitted(corpus string) (*committed, error) {
	m, err := p1corpus.Load(filepath.Join(corpus, programsArea))
	if err != nil {
		return nil, err
	}
	c := &committed{m: m, caseOf: map[string]string{}, dups: map[string]string{}, notKept: map[string]string{},
		excluded: map[string]string{}, refused: map[string]bool{}, register: map[string]string{}}
	sourcesFile := filepath.Join(corpus, "SOURCES.md")
	sourcesBytes, err := os.ReadFile(sourcesFile)
	if err != nil {
		return nil, err
	}
	sources := string(sourcesBytes)
	for _, row := range tableRows(sources, "## Case folders") {
		c.caseOf[codeText(row[1])] = codeText(row[0])
	}
	for _, row := range tableRows(sources, "## Duplicate tops") {
		c.dups[codeText(row[0])] = codeText(row[1])
	}
	for _, row := range tableRows(sources, "## Tops not kept") {
		c.notKept[codeText(row[0])] = codeText(row[1])
	}
	for _, row := range tableRows(sources, "### Tops left out by the licence rule") {
		c.excluded[codeText(row[0])] = strings.TrimSpace(row[1])
	}
	if _, rest, ok := strings.Cut(sources, "## Tops the command line refuses"); ok {
		for _, line := range strings.Split(rest, "\n") {
			if strings.HasPrefix(line, "## ") {
				break
			}
			if strings.HasPrefix(line, "- `") {
				c.refused[codeText(line[2:])] = true
			}
		}
	}
	registerBytes, err := os.ReadFile(filepath.Join(corpus, "NONCOMPILING.md"))
	if err != nil {
		return nil, err
	}
	for _, row := range tableRows(string(registerBytes), "| Top |") {
		c.register[codeText(row[0])] = strings.TrimSpace(row[1])
	}
	if len(c.caseOf) == 0 || len(c.dups) == 0 || len(c.notKept) == 0 || len(c.excluded) == 0 || len(c.refused) == 0 || len(c.register) == 0 {
		return nil, fmt.Errorf("%s or NONCOMPILING.md lacks a table the generation reads: %d case folders, %d duplicates, %d not kept, %d exclusions, %d refused, %d register rows",
			sourcesFile, len(c.caseOf), len(c.dups), len(c.notKept), len(c.excluded), len(c.refused), len(c.register))
	}
	return c, nil
}

// topRuns are the two legs of a committed top.
type topRuns struct {
	caseName    string
	def, unused p1corpus.Run
}

// find returns the committed top for rep, a path under All/: its case folder
// and its default and unused compiles. ok is false for a top the corpus does
// not hold, and err for one it holds without a leg.
func (c *committed) find(rep string) (tr topRuns, ok bool, err error) {
	caseName, ok := c.caseOf[path.Dir(rep)]
	if !ok {
		return topRuns{}, false, nil
	}
	mc, ok := c.m.Case(caseName)
	if !ok {
		return topRuns{}, false, fmt.Errorf("SOURCES.md names the case folder %s, which the manifest lacks", caseName)
	}
	top := path.Base(rep)
	tr = topRuns{caseName: caseName}
	var haveDef, haveUnused bool
	for _, run := range mc.Runs {
		if run.Top != top || run.Dir != "" || !p1run.DefaultCompile(run, p1corpus.Unused) {
			continue
		}
		if run.Has(p1corpus.Unused) {
			tr.unused, haveUnused = run, true
		} else {
			tr.def, haveDef = run, true
		}
	}
	switch {
	case !haveDef && !haveUnused:
		return topRuns{}, false, nil
	case !haveDef || !haveUnused:
		return topRuns{}, false, fmt.Errorf("%s/%s has only one of its default and unused compiles", caseName, top)
	}
	return tr, true, nil
}

// whyGone says why the research's top rep is no case of the corpus.
func (c *committed) whyGone(rep string) string {
	switch into, dup := c.dups[rep]; {
	case dup:
		return "a duplicate top, folded into " + into
	case c.notKept[rep] != "":
		return "not kept: a top of the case folder " + c.notKept[rep] + ", which the corpus does not keep"
	case c.excluded[rep] != "":
		return "left out by the licence rule (" + c.excluded[rep] + ")"
	case c.refused[rep]:
		return "refused by the command line: its extension is not .spin in lower case"
	case c.register[rep] != "":
		return "in the register of tops that do not compile (" + c.register[rep] + ")"
	}
	return "not a top of the PROGRAMS manifest, and in none of SOURCES.md's lists"
}

// tableRows returns the cells of the Markdown table that follows the line
// starting with heading, less its header and rule rows.
func tableRows(doc, heading string) [][]string {
	i := strings.Index(doc, "\n"+heading)
	if i < 0 {
		return nil
	}
	var rows [][]string
	started := false
	for _, line := range strings.Split(doc[i+1:], "\n")[1:] {
		if !strings.HasPrefix(line, "|") {
			if started {
				break
			}
			continue
		}
		started = true
		cells := splitCells(line)
		if len(cells) == 0 || strings.HasPrefix(cells[0], "---") || (len(rows) == 0 && !strings.Contains(cells[0], "`")) {
			continue
		}
		rows = append(rows, cells)
	}
	return rows
}

// splitCells splits a table row on the bars that are not escaped.
func splitCells(line string) []string {
	line = strings.TrimSuffix(strings.TrimPrefix(strings.TrimSpace(line), "|"), "|")
	var cells []string
	var cur strings.Builder
	for i := 0; i < len(line); i++ {
		switch {
		case line[i] == '\\' && i+1 < len(line) && line[i+1] == '|':
			cur.WriteByte('|')
			i++
		case line[i] == '|':
			cells = append(cells, strings.TrimSpace(cur.String()))
			cur.Reset()
		default:
			cur.WriteByte(line[i])
		}
	}
	return append(cells, strings.TrimSpace(cur.String()))
}

// codeText returns the text of the first code span in s, or s.
func codeText(s string) string {
	s = strings.TrimSpace(s)
	if strings.HasPrefix(s, "``") {
		if end := strings.Index(s[2:], "``"); end >= 0 {
			return s[2 : 2+end]
		}
	}
	if strings.HasPrefix(s, "`") {
		if end := strings.Index(s[1:], "`"); end >= 0 {
			return s[1 : 1+end]
		}
	}
	return s
}
