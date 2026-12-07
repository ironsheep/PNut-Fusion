package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/ironsheep/PNut-Fusion/internal/p1corpus"
	"github.com/ironsheep/PNut-Fusion/internal/regress/p1run"
)

// reviewTSVHeader is the first line of a review TSV: one row per line of
// OpenSpin, with the class and reason it was reviewed under and, for a line a
// case reaches, the case, as the research named it (R<n>/<AREA>/<case>).
const reviewTSVHeader = "file\tline\tfunction\tclass\treason\tcase"

// reviewRow is one row of a review TSV.
type reviewRow struct {
	at     string // the TSV and its line, for messages
	file   string
	line   int
	class  string
	reason string
	cas    string
}

// readReviewTSV reads the rows of one review TSV. The header line may be left
// out, and so may the case column of a row that names no case.
func readReviewTSV(name string) ([]reviewRow, error) {
	f, err := os.Open(name)
	if err != nil {
		return nil, err
	}
	defer func() { _ = f.Close() }()
	return parseReviewTSV(name, f)
}

func parseReviewTSV(name string, r io.Reader) ([]reviewRow, error) {
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 1<<20), 1<<20)
	var rows []reviewRow
	for n := 1; sc.Scan(); n++ {
		text := strings.TrimSuffix(sc.Text(), "\r")
		if n == 1 && text == reviewTSVHeader || text == "" {
			continue
		}
		f := strings.Split(text, "\t")
		if len(f) == 5 {
			f = append(f, "")
		}
		if len(f) != 6 {
			return nil, fmt.Errorf("%s:%d has %d columns, not 5 or 6", name, n, len(f))
		}
		line, err := strconv.Atoi(f[1])
		if err != nil || line < 1 {
			return nil, fmt.Errorf("%s:%d: %q is not a line number", name, n, f[1])
		}
		rows = append(rows, reviewRow{at: fmt.Sprintf("%s:%d", filepath.Base(name), n), file: f[0], line: line, class: f[3], reason: f[4], cas: f[5]})
	}
	return rows, sc.Err()
}

// generated is what the generator made of the rows.
type generated struct {
	entries  []entry
	rows     []reviewRow // the row of each entry, in the same order
	executed int         // rows left out because their line is executed
	problems []string    // rows that stop the generation
}

// generateReview keeps the rows whose line the report shows unexecuted or
// partial, each as an entry with the line's key and the row's class and
// reason, copied unchanged. A row whose line the report does not hold maps to
// no key, and two rows that map to one key are a conflict; either stops the
// generation. (A row cannot map to several keys: the report gives each line
// once.)
func generateReview(run *gcovRun, rows []reviewRow) generated {
	type place struct {
		file string
		line int
	}
	byPlace := make(map[place]gcovLine, len(run.lines))
	for _, l := range run.lines {
		byPlace[place{l.file, l.line}] = l
	}
	var g generated
	seen := map[key]string{}
	for _, r := range rows {
		l, ok := byPlace[place{r.file, r.line}]
		if !ok {
			g.problems = append(g.problems, fmt.Sprintf("%s: %s:%d maps to no key: the report has no such line", r.at, r.file, r.line))
			continue
		}
		k := l.key()
		if other, dup := seen[k]; dup {
			g.problems = append(g.problems, fmt.Sprintf("%s: %s:%d maps to the key of %s (%s %q)", r.at, r.file, r.line, other, k.Func, k.Text))
			continue
		}
		seen[k] = r.at
		if l.state == lineExecuted {
			g.executed++
			continue
		}
		g.entries = append(g.entries, entry{key: k, Class: r.class, Reason: r.reason})
		g.rows = append(g.rows, r)
	}
	return g
}

// committedCase returns the corpus folder of a case the research named
// R<n>/<AREA>/<case>: <area directory>/<case>, or, where two regions' cases
// shared a name, <area directory>/r<n>_<case>. ok is false when the corpus has
// neither.
func committedCase(corpus string, manifests map[string]*p1corpus.Manifest, name string) (string, bool) {
	parts := strings.Split(name, "/")
	if len(parts) != 3 {
		return "", false
	}
	region, areaName, c := parts[0], parts[1], parts[2]
	for _, a := range p1run.Areas {
		if a.Name != areaName {
			continue
		}
		m, ok := manifests[a.Dir]
		if !ok {
			var err error
			if m, err = p1corpus.ReadFile(filepath.Join(corpus, a.Dir, p1corpus.ManifestName)); err != nil {
				m = nil
			}
			manifests[a.Dir] = m
		}
		if m == nil {
			return "", false
		}
		for _, candidate := range []string{c, strings.ToLower(region) + "_" + c} {
			if _, ok := m.Case(candidate); ok {
				return path.Join(a.Dir, candidate), true
			}
		}
	}
	return "", false
}

// runGenerate is -generate-review: it writes the review of the report's
// unexecuted and partial lines from the review TSVs, or nothing when a row
// stops it.
func runGenerate(o options, out, errw io.Writer) int {
	if o.in.gcov == "" {
		return fail(errw, notEvaluable("-generate-review reads a make p1-refcover report: give its folder with -gcov"))
	}
	if len(o.tsvs) == 0 {
		return fail(errw, notEvaluable("-generate-review needs the review TSVs as arguments"))
	}
	run, err := readGcovRun(o.in)
	if err != nil {
		return fail(errw, err)
	}
	var rows []reviewRow
	for _, t := range o.tsvs {
		r, err := readReviewTSV(t)
		if err != nil {
			return fail(errw, notEvaluable("%v", err))
		}
		rows = append(rows, r...)
	}
	g := generateReview(run, rows)
	if len(g.problems) > 0 {
		_, _ = fmt.Fprintf(errw, "covercheck: %s is not written: %d of %d rows do not map to one key each:\n  %s\n", o.generateReview, len(g.problems), len(rows), strings.Join(g.problems, "\n  "))
		return exitNotEvaluable
	}
	rf := reviewFile{Entries: g.entries}
	if problems := rf.problems(); len(problems) > 0 {
		_, _ = fmt.Fprintf(errw, "covercheck: %s is not written: %d rows are not properly reviewed:\n  %s\n", o.generateReview, len(problems), strings.Join(problems, "\n  "))
		return exitEntryNoReason
	}
	if err := writeReview(o.generateReview, rf); err != nil {
		return fail(errw, notEvaluable("%v", err))
	}
	counts := map[string]int{}
	for _, e := range g.entries {
		counts[e.Class]++
	}
	_, _ = fmt.Fprintf(out, "generated %s from %d rows of %d TSVs: %d entries (%d needs-test, %d defensive, %d host-failure); %d rows left out, their lines executed\n",
		o.generateReview, len(rows), len(o.tsvs), len(g.entries), counts[classNeedsTest], counts[classDefensive], counts[classHostFailure], g.executed)
	manifests := map[string]*p1corpus.Manifest{}
	for i, e := range g.entries {
		if e.Class != classNeedsTest {
			continue
		}
		r := g.rows[i]
		where := "no case named"
		if r.cas != "" {
			where = "case " + r.cas + ", not in the corpus"
			if c, ok := committedCase(o.corpus, manifests, r.cas); ok {
				where = "case " + c
			}
		}
		_, _ = fmt.Fprintf(out, "  open needs-test %s:%d %s (%s)\n", r.file, r.line, e.Func, where)
	}
	return exitReviewed
}
